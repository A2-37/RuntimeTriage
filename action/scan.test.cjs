'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {asset, checkedPath, options, counts, blocks, verify, run, version, tagCommit} = require('./scan.cjs');

test('beta 2 is the default and each CLI pin has its own digest', () => {
  assert.equal(version, '0.1.0-beta.2');
  assert.equal(options({}).version,version);
  assert.equal(options({RT_VERSION:'v0.1.0-beta.1'}).version,'0.1.0-beta.1');
  for (const os of ['win32','linux','darwin']) for (const arch of ['X64','ARM64']) {
    const current = asset(os,arch);
    const previous = asset(os,arch,'0.1.0-beta.1');
    assert.notEqual(current.hash,previous.hash);
    assert.ok(current.name.includes(version));
    assert.ok(previous.name.includes('0.1.0-beta.1'));
  }
});

test('resolve only an exact public tag, preferring the peeled commit', () => {
  const ref = 'refs/tags/v0.1.0-beta.2';
  const sha = 'a'.repeat(40), tag = 'b'.repeat(40);
  assert.equal(tagCommit(sha+'\t'+ref+'\n',ref),sha);
  assert.equal(tagCommit(tag+'\t'+ref+'\n'+sha+'\t'+ref+'^{}\n',ref),sha);
  for (const data of ['', 'bad\t'+ref, sha+'\t'+ref+'0', tag+'\t'+ref+'\n'+sha+'\t'+ref]) {
    assert.throws(()=>tagCommit(data,ref));
  }
});

function temp(t) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'rt-test-'));
  t.after(() => fs.rmSync(root, {recursive: true, force: true}));
  return root;
}

test('selects all six signed targets and rejects others', () => {
  const names = new Set();
  for (const os of ['win32', 'darwin', 'linux']) {
    for (const arch of ['X64', 'ARM64']) {
      const item = asset(os, arch);
      names.add(item.name);
      assert.match(item.hash, /^[a-f0-9]{64}$/);
      assert.equal(item.name.endsWith('.exe'), os === 'win32');
      assert.ok(item.name.includes(arch === 'X64' ? '_amd64' : '_arm64'));
    }
  }
  assert.equal(names.size, 6);
  assert.throws(() => asset('aix', 'X64'));
  assert.throws(() => asset('linux', 'X86'));
});

test('whitelists all controls and pins the CLI independently of the Action', () => {
  assert.equal(options({}).mode, 'enforce');
  assert.equal(options({}).threshold, 'error');
  assert.equal(options({}).upload, false);
  for (const env of [{RT_MODE:'silent'}, {RT_FAIL_ON:'ERROR'}, {RT_UPLOAD:'yes'},
    {RT_VERSION:'main'}, {RT_VERSION:'v0.1.0-beta.3'}, {RT_MODE:'enforce\nx=1'},
    {RT_FAIL_ON:'$(echo error)'}, {RT_VERSION:'${{ secrets.GITHUB_TOKEN }}'}]) {
    assert.throws(() => options(env));
  }
});

test('real directories must stay inside the workspace, including linked ancestors', t => {
  const root = temp(t), workspace = path.join(root, 'workspace');
  const dir = path.join(workspace, '项目 with space');
  fs.mkdirSync(dir, {recursive:true});
  fs.symlinkSync(root, path.join(workspace, 'linked'), 'junction');
  assert.equal(checkedPath(workspace, '项目 with space'), fs.realpathSync(dir));
  assert.equal(checkedPath(workspace, '.'), fs.realpathSync(workspace));
  for (const name of ['..', '../workspace', '/tmp', 'linked', 'linked/workspace',
    'a\nb=1', './missing', 'C:\\Users', '\\\\server\\share', 'x/../.', '']) {
    assert.throws(() => checkedPath(workspace, name), name);
  }
});

test('all failure thresholds, report mode, skips and missing configuration', () => {
  for (const [state, expected] of [
    ['ERROR',[true,true,true,false]], ['WARNING',[false,true,true,false]],
    ['UNKNOWN',[false,false,true,false]], ['SKIPPED',[false,false,false,false]],
    ['PASS',[false,false,false,false]]
  ]) {
    const tally = counts({version,projects:0,findings:[{state, id:'SCAN001'}]});
    for (const [i,threshold] of ['error','warning','unknown','never'].entries()) {
      assert.equal(blocks(tally, {threshold, mode:'enforce'}), expected[i]);
      assert.equal(blocks(tally, {threshold, mode:'report'}), false);
    }
  }
  for (const bad of [{}, {version, projects:0, findings:[]},
    {version, projects:1, findings:[{id:'JS003',state:'MAYBE'}]},
    {version, projects:1, findings:[{id:'bad\n::error::',state:'PASS'}]}]) {
    assert.throws(() => counts(bad));
  }
});

test('checksum mismatch stops before provenance or execution', t => {
  const file = path.join(temp(t), 'tampered');
  fs.writeFileSync(file,'invalid content');
  assert.throws(() => verify(file, asset('linux','X64')), /checksum/i);
});

test('network redirects and oversized bodies fail closed', async t => {
  const {download} = require('./scan.cjs');
  for (const response of [Response.redirect('https://example.org/other'),
    new Response('bad',{status:404}), new Response('oversize',{headers:{'content-length':'50000000'}})]) {
    await assert.rejects(download(asset('linux','X64'), path.join(temp(t),'target'), async () => response));
  }
});

test('real signed CLI, reports, injection safety and failure policy', {
  skip: !process.env.RT_TEST_BINARY && !process.env.RT_TEST_LIVE
}, async t => {
  const root = temp(t), workspace = path.join(root,'project');
  const project = path.join(workspace,'test Ω $() & echo PRIVATE_MARKER');
  fs.mkdirSync(project, {recursive:true});
  const env = {GITHUB_WORKSPACE:workspace, RUNNER_TEMP:root, RT_PATH:path.basename(project),
    RT_VERSION:process.env.RT_TEST_VERSION || 'v0.1.0-beta.1',
    GITHUB_OUTPUT:path.join(root,'outputs'), GITHUB_STEP_SUMMARY:path.join(root,'summary'),
    RUNNER_ARCH:process.arch === 'x64' ? 'X64' : 'ARM64'};
  const cli = process.env.RT_TEST_BINARY;
  const cached = new Map();
  const get = async (item, target) => {
    if (cli && item.hash) return fs.copyFileSync(cli, target);
    if (!cached.has(item.name)) {
      const local = path.join(root,item.name);
      await require('./scan.cjs').download(item, local);
      cached.set(item.name,local);
    }
    fs.copyFileSync(cached.get(item.name),target);
  };
  const check = async extra => {
    fs.writeFileSync(env.GITHUB_OUTPUT,'');
    await run({...env,...extra},get);
    const out = Object.fromEntries(fs.readFileSync(env.GITHUB_OUTPUT,'utf8').trim().split('\n')
      .map(line => [line.split('=')[0],line.slice(line.indexOf('=')+1)]));
    const json = fs.readFileSync(out['json-path'],'utf8');
    const md = fs.readFileSync(out['markdown-path'],'utf8');
    assert.doesNotMatch(json+md+fs.readFileSync(env.GITHUB_STEP_SUMMARY,'utf8'), /PRIVATE_MARKER|dont_print_secret|::error::/);
    const report = JSON.parse(json);
    assert.equal(String(report.projects),out.projects);
    assert.equal(String(report.findings.filter(x=>x.state==='ERROR').length),out.errors);
    assert.match(md,/RuntimeTriage/);
    return {out,findings:report.findings};
  };
  assert.equal((await check()).out.projects,'0');
  const pkg = path.join(project,'package.json');
  fs.writeFileSync(pkg,'{');
  assert.ok((await check()).findings.some(f=>f.id==='CFG001' && f.state==='UNKNOWN'));
  fs.writeFileSync(pkg,JSON.stringify({engines:{node:'>=20 <23'},scripts:{preinstall:'echo PRIVATE_MARKER'},test:'::error::'}));
  fs.writeFileSync(path.join(project,'.env'),'TOKEN=dont_print_secret');
  const pin = path.join(project,'.nvmrc');
  fs.writeFileSync(pin,'18');
  const conflict = await check();
  assert.ok(conflict.findings.some(f=>f.id==='JS003' && f.state==='ERROR'));
  assert.equal(conflict.out.blocked,'true');
  assert.equal((await check({RT_MODE:'report'})).out.blocked,'false');
  const major = process.versions.node.split('.')[0];
  fs.writeFileSync(pkg,JSON.stringify({engines:{node:'>=' + major}}));
  fs.writeFileSync(pin,major);
  const healthy = await check();
  assert.ok(healthy.findings.some(f=>f.id==='JS003' && f.state==='PASS'));
  assert.equal(healthy.out.errors,'0');
  assert.equal(healthy.out.blocked,'false');
  const swapped = path.join(root,'moved');
  await assert.rejects(run(env,async (item,f) => {
    await get(item,f);
    // Swap once during the binary download. Beta 2 also fetches an attestation.
    if (!item.hash) return;
    fs.renameSync(project,swapped);
    fs.symlinkSync(swapped,project,'junction');
  }), /workspace-relative/);
  fs.unlinkSync(project);
  fs.renameSync(swapped,project);
  await assert.rejects(run(env,async (_,f)=>fs.writeFileSync(f,'invalid')), /checksum/i);
  const item = asset(process.platform,env.RUNNER_ARCH,env.RT_VERSION.slice(1));
  assert.throws(()=>verify(cli || cached.get(item.name),item,
    path.join(root,'missing.jsonl'),'0'.repeat(40)),/attestation/i);
});
