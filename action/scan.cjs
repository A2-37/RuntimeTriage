'use strict';

// The digest set is part of the reviewed Action. Never trust a hash from the download server.
const fs = require('node:fs');
const path = require('node:path');
const {createHash} = require('node:crypto');
const {execFileSync, spawnSync} = require('node:child_process');
const {Readable, Transform} = require('node:stream');
const {pipeline} = require('node:stream/promises');

const repo = 'CristianFPS101/RuntimeTriage';
const version = '0.1.0-beta.2';
const previous = '0.1.0-beta.1';
const previousSource = 'cbd01b2bd6ef3da08796e57e460fd0bf2dc13759';
const currentHashes = new Map([
  ['darwin_amd64', '4397f0f709147add84eb1e60d52d3b11cd3dce21f9e6184d684e185ce87dfd0d'],
  ['darwin_arm64', '514d2c6e7afddcb259e670aa0013ab004083edd87d7c5daddaa5566c66f8ddf8'],
  ['linux_amd64', '9df5129e2da1ab67feab1c7f1164f78ac5f4cf1be305fbbd9a1ea629a6c292a6'],
  ['linux_arm64', '96688412f43d8c49e664652945bc15f81c89afc39a599ad0f8e7f403196a5b15'],
  ['windows_amd64', '30eb6f6e55fa49ce259984ff8e4573341b5f343ff03dd90a41e84f6344070508'],
  ['windows_arm64', '36c31d43cc94923ab30386b58937de44c11c7292b1bc5b1f9f97a01ad6f3ac80'],
]);
const previousHashes = new Map([
  ['darwin_amd64', 'b542297745b6f672255908a44d1f02c40f55e3b4d977203542454e4725650a8a'],
  ['darwin_arm64', 'b8d269ba0a6a271a2bcb2a4e8f96cd34145e0b664881d6a691f2226f3f121b6d'],
  ['linux_amd64', '33bb6ef790f2771c4c37c98d4f6ba8dd9ecf2274203f54e4d11f521ad626d8e9'],
  ['linux_arm64', 'a24d53257753b76e10649871f7f29a759409a7322e4f1f9b5f1d3ea07a480871'],
  ['windows_amd64', '89992a2f4c53df1576f81bd9cf7f4795754aa445590ce543df520d5b12e144ca'],
  ['windows_arm64', '6ff8a5248f530a9f07ef7f6ae78f4b35896fa57220c2ec434e24be36dac80475'],
]);

class ActionError extends Error {}

function asset(platform, arch, pin = version) {
  if (![version,previous].includes(pin)) throw new ActionError('Unsupported CLI release.');
  const hashes = pin === version ? currentHashes : previousHashes;
  const os = platform === 'win32' ? 'windows' : platform;
  const cpu = arch === 'X64' ? 'amd64' : arch === 'ARM64' ? 'arm64' : '';
  const target = os + '_' + cpu;
  if (!hashes.has(target)) throw new ActionError('Unsupported runner OS or architecture.');
  const name = 'runtimetriage_' + pin + '_' + target + (os === 'windows' ? '.exe' : '');
  return {name, hash:hashes.get(target), version:pin};
}

function options(env) {
  function pick(key, allowed) {
    const value = env[key] ?? allowed[0];
    if (!allowed.includes(value)) throw new ActionError('Invalid ' + key + '. Allowed values are ' + allowed.join(', ') + '.');
    return value;
  }
  return {
    version: pick('RT_VERSION', ['v' + version, 'v' + previous]).slice(1),
    mode: pick('RT_MODE', ['enforce','report']),
    threshold: pick('RT_FAIL_ON', ['error','warning','unknown','never']),
    upload: pick('RT_UPLOAD', ['false','true']) === 'true',
  };
}

function checkedPath(workspace, input) {
  const invalid = new ActionError('Use an existing workspace-relative directory without traversal or links.');
  if (!input || /[\x00-\x1f\x7f:]/.test(input) || path.win32.isAbsolute(input)) throw invalid;
  let dir = fs.realpathSync(workspace);
  for (const part of input.split(/[\\/]/)) {
    if (!part || part === '.') continue;
    if (part === '..') throw invalid;
    dir = path.join(dir, part);
    if (!fs.lstatSync(dir,{throwIfNoEntry:false})?.isDirectory()) throw invalid;
  }
  const real = fs.realpathSync(dir);
  const rel = path.relative(fs.realpathSync(workspace), real);
  if (path.isAbsolute(rel) || rel.split(path.sep)[0] === '..') throw invalid;
  return real;
}

async function download(item, file, request = fetch) {
  const limit = item.name === 'attestation.jsonl' ? 256 * 1024 : 32 * 1024 * 1024;
  let url = 'https://github.com/' + repo + '/releases/download/v' + item.version + '/' + item.name;
  const policy = {redirect:'manual', signal:AbortSignal.timeout(90000)};
  try {
    let response = await request(url, policy);
    if ([301,302,303,307,308].includes(response.status)) {
      url = new URL(response.headers.get('location'));
      if (url.origin !== 'https://release-assets.githubusercontent.com' || url.username || url.password) {
        throw new Error();
      }
      response = await request(url, policy);
    }
    if (response.status !== 200 || !response.body || Number(response.headers.get('content-length')) > limit) {
      throw new Error();
    }
    let size = 0;
    const bound = new Transform({
      transform(chunk, _, done) {
        size += chunk.length;
        done(size > limit ? new Error() : null, chunk);
      },
    });
    await pipeline(Readable.fromWeb(response.body), bound, fs.createWriteStream(file, {flags:'wx',mode:0o600}));
  } catch {
    throw new ActionError('Cannot download the pinned release. Check GitHub release asset access.');
  }
}

function tagCommit(output, ref) {
  const refs = new Map();
  for (const line of output.trim().split(/\r?\n/)) {
    const [sha,name,...rest] = line.split('\t');
    if (rest.length || !/^[a-f0-9]{40}$/.test(sha) || ![ref,ref+'^{}'].includes(name) || refs.has(name)) {
      throw new ActionError('Invalid release tag response.');
    }
    refs.set(name,sha);
  }
  if (!refs.has(ref)) throw new ActionError('Release tag missing.');
  return refs.get(ref+'^{}') || refs.get(ref);
}

// A commit cannot contain its own SHA. Resolve the public release tag independently
// and require both the attested source and signer to match it, in addition to pinned bytes.
function releaseCommit(dir, pin = version) {
  const ref = 'refs/tags/v' + pin;
  try {
    const stdout = execFileSync('git', ['-c','credential.helper=','ls-remote','--exit-code',
      'https://github.com/'+repo+'.git', ref, ref+'^{}'], {
      cwd:dir, encoding:'utf8', timeout:30000, maxBuffer:8192, windowsHide:true,
      stdio:['ignore','pipe','pipe'], env:{...process.env, GIT_TERMINAL_PROMPT:'0',
        GIT_CONFIG_NOSYSTEM:'1', GIT_CONFIG_GLOBAL:process.platform === 'win32' ? 'NUL' : '/dev/null',
        GIT_CONFIG_COUNT:'0', GIT_DIR:undefined, GIT_WORK_TREE:undefined, GIT_ASKPASS:''},
    });
    return tagCommit(stdout,ref);
  } catch {
    throw new ActionError('Cannot verify the public RuntimeTriage release tag with Git.');
  }
}

function checkHash(file, item) {
  if (createHash('sha256').update(fs.readFileSync(file)).digest('hex') !== item.hash) {
    throw new ActionError('RuntimeTriage checksum mismatch. Refusing to run.');
  }
}

function verify(file, item, bundle, source) {
  checkHash(file,item);
  try {
    // Only a signed statement for this workflow, commit and exact binary is accepted.
    execFileSync('gh', ['attestation','verify',file,'--bundle',bundle,'--repo',repo,
      '--signer-workflow',repo+'/.github/workflows/release.yml','--source-digest',source,
      '--signer-digest',source,'--source-ref','refs/heads/main','--deny-self-hosted-runners'],
      {cwd:path.dirname(file), timeout:60000, stdio:'ignore', windowsHide:true,
        env:{...process.env, GH_TOKEN:'', GITHUB_TOKEN:'', GH_PROMPT_DISABLED:'1'}});
  } catch {
    throw new ActionError('GitHub attestation verification failed. Check gh CLI support and trust root access.');
  }
}

const states = ['ERROR','WARNING','UNKNOWN','PASS','SKIPPED'];
function counts(report, pin = version) {
  if (report.version !== pin || !Number.isSafeInteger(report.projects) || report.projects < 0 ||
      !Array.isArray(report.findings) || !report.findings.length) throw new ActionError('Invalid report.');
  const totals = {ERROR:0, WARNING:0, UNKNOWN:0, PASS:0, SKIPPED:0};
  for (const {state,id} of report.findings) {
    if (!states.includes(state) || typeof id !== 'string' || !/^[A-Z]+\d{3}$/.test(id)) {
      throw new ActionError('Unexpected diagnostic state or rule ID.');
    }
    totals[state]++;
  }
  return totals;
}

function blocks(totals, {mode, threshold}) {
  if (mode === 'report' || threshold === 'never') return false;
  if (totals.ERROR) return true;
  if (threshold !== 'error' && totals.WARNING) return true;
  return threshold === 'unknown' && totals.UNKNOWN > 0;
}

function render(report, totals, blocked) {
  const header = [
    '## RuntimeTriage ' + report.version,
    '',
    'Projects detected: ' + report.projects + '. Policy result: ' + (blocked ? 'blocked' : 'allowed') + '.',
    '',
    '| Errors | Warnings | Unknown | Passed | Skipped |',
    '| ---: | ---: | ---: | ---: | ---: |',
    '| ' + states.map(s => totals[s]).join(' | ') + ' |',
    '',
  ];
  if (!report.projects) header.push('No supported project detected. Check the scan path.', '');
  if (totals.UNKNOWN) header.push('UNKNOWN means insufficient evidence. Review these checks separately.', '');
  const focus = report.findings.filter(f => ['ERROR','WARNING','UNKNOWN'].includes(f.state));
  // Summary contains only validated rule IDs and states, never project-provided strings.
  for (const finding of focus.slice(0,20)) header.push('- ' + finding.state + ' ' + finding.id);
  if (focus.length > 20) header.push('- Additional findings: ' + (focus.length-20));
  const summary = header.join('\n') + '\n';
  const details = report.findings.map(f => {
    const body = [f.title, f.source, f.evidence, f.expected, f.remediation].join('\n');
    return '### ' + f.id + ' ' + f.state + '\n\n' + body.replace(/^/gm,'    ') + '\n';
  });
  return {summary, markdown:summary + '\n' + details.join('\n')};
}

function scan(file, project, pin) {
  const r = spawnSync(file, ['scan','--json','--path',project], {
    cwd:path.dirname(file), encoding:'utf8', maxBuffer:32*1024*1024,
    windowsHide:true, timeout:120000, stdio:['ignore','pipe','pipe'],
  });
  if (r.error || ![0,1].includes(r.status)) throw new ActionError('Scan failed. Check directory access and scan limits.');
  let report;
  try { report = JSON.parse(r.stdout); } catch { throw new ActionError('Malformed CLI report.'); }
  const totals = counts(report,pin);
  if ((r.status === 1) !== (totals.ERROR > 0)) throw new ActionError('CLI result disagrees with error count.');
  return {report,totals};
}

async function run(env, get = download) {
  const opts = options(env);
  const project = checkedPath(env.GITHUB_WORKSPACE, env.RT_PATH ?? '.');
  const item = asset(process.platform, env.RUNNER_ARCH, opts.version);
  const dir = fs.mkdtempSync(path.join(env.RUNNER_TEMP,'runtimetriage-'));
  if (/[\r\n*?[\]{}]/.test(dir)) throw new ActionError('Unsafe runner temporary directory.');
  const file = path.join(dir,item.name);
  let result;
  try {
    await get(item,file);
    if (item.version === previous) {
      verify(file,item,path.join(__dirname,'beta1.jsonl'),previousSource);
    } else {
      checkHash(file,item);
      const bundle = path.join(dir,'attestation.jsonl');
      try {
        await get({version, name:'attestation.jsonl'},bundle);
        verify(file,item,bundle,releaseCommit(dir));
      } finally {
        fs.rmSync(bundle,{force:true});
      }
    }
    fs.chmodSync(file,0o700);
    // The download and verification can take minutes. Check again before scanning.
    if (checkedPath(env.GITHUB_WORKSPACE, env.RT_PATH ?? '.') !== project) {
      throw new ActionError('Project directory changed during setup.');
    }
    result = scan(file,project,item.version);
  } finally {
    fs.rmSync(file,{force:true});
  }
  const {report,totals} = result;
  const blocked = blocks(totals,opts);
  const {summary,markdown} = render(report,totals,blocked);
  const json = path.join(dir,'report.json'), md = path.join(dir,'report.md');
  fs.writeFileSync(json,JSON.stringify(report,null,2)+'\n',{flag:'wx',mode:0o600});
  fs.writeFileSync(md,markdown,{flag:'wx',mode:0o600});
  fs.appendFileSync(env.GITHUB_STEP_SUMMARY,summary);
  const outputs = {projects:report.projects, errors:totals.ERROR, warnings:totals.WARNING,
    unknown:totals.UNKNOWN, passed:totals.PASS, skipped:totals.SKIPPED, blocked,
    'json-path':json, 'markdown-path':md, 'artifact-name':path.basename(dir), upload:opts.upload};
  fs.appendFileSync(env.GITHUB_OUTPUT,Object.entries(outputs).map(([k,v]) => k+'='+v+'\n').join(''));
  console.log('RuntimeTriage checked %d projects. Errors %d, warnings %d, unknown %d.',
    report.projects, totals.ERROR, totals.WARNING, totals.UNKNOWN);
}

async function main() {
  try { await run(process.env); }
  catch (err) {
    // Do not surface command output, local paths or signed download URLs in runner logs.
    console.error('::error::' + (err instanceof ActionError ? err.message : 'RuntimeTriage setup or report write failed.'));
    process.exitCode = 1;
  }
}

module.exports = {main, run, options, asset, download, verify, checkedPath, counts, blocks, version, tagCommit, releaseCommit};
