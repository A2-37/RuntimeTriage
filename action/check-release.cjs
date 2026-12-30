'use strict';

// Release builders and the published Action must agree on every executable.
const {createHash} = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');
const {asset, version, verify} = require('./scan.cjs');
const [directory, bundle, source] = process.argv.slice(2);
assert.ok(directory, 'Supply a release directory');
assert.ok((!bundle && !source) || (bundle && /^[a-f0-9]{40}$/.test(source)), 'Supply a bundle and commit together');
const manifest = fs.readFileSync(path.join(directory, 'SHA256SUMS'), 'utf8').trim().split(/\r?\n/);
assert.equal(manifest.length, 7);
for (const platform of ['linux','darwin','win32']) {
  for (const arch of ['X64','ARM64']) {
    const item = asset(platform, arch);
    const file = path.resolve(directory, item.name);
    assert.ok(manifest.includes(item.hash + '  ' + item.name), 'Unexpected manifest entry for ' + item.name);
    assert.equal(createHash('sha256').update(fs.readFileSync(file)).digest('hex'), item.hash, item.name);
    if (bundle) verify(file, item, path.resolve(bundle), source);
    console.log('Verified ' + item.name);
  }
}
assert.equal(JSON.parse(fs.readFileSync(path.join(directory, 'PROVENANCE.json'), 'utf8')).version, version);
