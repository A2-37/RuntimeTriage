'use strict';

const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const path = require('node:path');

const binary = process.env.RT_TEST_BINARY;
assert.ok(binary && path.isAbsolute(binary), 'Set RT_TEST_BINARY to an absolute path to the RuntimeTriage executable');

const fixtures = [
  { directory: 'python', type: 'Python', rules: { PY006: ['PASS'], CI001: ['PASS'] } },
  { directory: 'javascript', type: 'JavaScript', rules: { JS003: ['ERROR'], CI001: ['ERROR', 'PASS'] } },
  { directory: 'typescript', type: 'TypeScript', rules: { CI001: ['UNKNOWN'] } },
];

for (const { directory, type, rules } of fixtures) {
  if (process.env.FIXTURE === directory) {
    assert.equal(process.env.PROJECTS, '1');
    assert.equal(process.env.BLOCKED, 'false');
    const live = JSON.parse(require('node:fs').readFileSync(process.env.REPORT, 'utf8'));
    assert.equal('v' + live.version, process.env.EXPECTED_CLI);
    check(live, directory, type, rules);
  }
  const fixture = path.join(__dirname, directory);
  const scan = spawnSync(binary, ['scan', '--json', '--path', fixture], {
    encoding: 'utf8',
    timeout: 30000,
    windowsHide: true,
  });
  if (scan.error) throw scan.error;
  assert.ok([0, 1].includes(scan.status), `${directory}: unexpected scan exit ${scan.status}`);

  const report = JSON.parse(scan.stdout);
  check(report, directory, type, rules);
  // Host findings can change the CLI exit even when the fixture's declarations agree.
  assert.equal(scan.status, Number(report.findings.some(finding => finding.state === 'ERROR')));
  console.log(`${directory}: ${type} detected, expected declaration findings verified`);
}

function check(report, directory, type, rules) {
  assert.equal(report.projects, 1, `${directory}: project count`);
  assert.deepEqual(report.scopes[0].types, [type], `${directory}: project type`);
  for (const [id, states] of Object.entries(rules)) {
    const observed = report.findings.filter(finding => finding.id === id).map(finding => finding.state);
    assert.deepEqual(observed.sort(), states, `${directory}: ${id}`);
  }
}
