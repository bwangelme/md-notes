import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'

// Check what Windows Installer will read after wixl preprocessing and scheduling.
const table = execFileSync('msiinfo', ['export', process.argv[2], 'InstallExecuteSequence'], { encoding: 'utf8' })
const actions = new Map()
for (const row of table.trimEnd().split(/\r?\n/).slice(3)) {
  const [name, condition, sequence] = row.split('\t')
  actions.set(name, { condition, sequence: Number(sequence) })
}

function before(first, second) {
  assert.ok(actions.get(first)?.sequence < actions.get(second)?.sequence,
    `MSI must schedule ${first} before ${second}`)
}

before('InstallInitialize', 'RemoveExistingProducts')
before('RemoveExistingProducts', 'ProcessComponents')
before('InstallFiles', 'InstallWebView2')
before('InstallWebView2', 'InitUserData')
before('InitUserData', 'InstallFinalize')
assert.match(actions.get('InstallWebView2').condition, /\$WebViewSetup\s*=\s*3\b/)
assert.match(actions.get('InitUserData').condition, /\$Application\s*=\s*3\b/)
