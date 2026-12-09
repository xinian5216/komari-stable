const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const os = require('node:os');
const { spawnSync } = require('node:child_process');
const assert = require('node:assert/strict');

const catalog = JSON.parse(fs.readFileSync(path.join(__dirname, 'v1.json'), 'utf8'));
const expected = new Map([
  ['next', 'komari-next-stable'],
  ['Lumina', 'komari-theme-lumina-stable'],
]);

assert.equal(catalog.schema, 1, 'Unexpected catalog schema');
assert(Array.isArray(catalog.themes), 'themes must be an array');
assert.equal(catalog.themes.length, expected.size, 'Unexpected theme count');

const seen = new Set();

function isLocalizedText(value) {
  if (typeof value === 'string') return value.trim().length > 0;
  if (!value || typeof value !== 'object' || Array.isArray(value)) return false;
  return Object.values(value).some((item) => typeof item === 'string' && item.trim().length > 0);
}

async function checkPreview(previewUrl) {
  let response = await fetch(previewUrl, { method: 'HEAD', signal: AbortSignal.timeout(30000) });
  if (response.status === 405) {
    response = await fetch(previewUrl, { method: 'GET', signal: AbortSignal.timeout(30000) });
  }
  assert(response.ok, `Preview request failed (${response.status}): ${previewUrl}`);
  const contentType = response.headers.get('content-type') || '';
  assert(contentType.toLowerCase().startsWith('image/'), `Preview content-type must be image/*, got ${contentType}`);
}

async function verify(entry) {
  assert(expected.has(entry.short), `Unexpected theme: ${entry.short}`);
  assert(!seen.has(entry.short), `Duplicate theme: ${entry.short}`);
  seen.add(entry.short);

  assert.match(entry.short, /^[A-Za-z0-9_-]+$/, 'Invalid short format');
  assert.notEqual(entry.short, 'default', 'short cannot be default');

  const repoName = expected.get(entry.short);
  const repository = 'https://github.com/xinian5216/' + repoName;
  assert.equal(entry.url, repository, 'Unexpected repository URL');
  assert.match(entry.version, /^\d+\.\d+\.\d+-stable\.\d+$/, 'Version must use -stable.N format');
  assert.match(entry.sha256, /^[a-f0-9]{64}$/, 'Invalid sha256');
  assert.equal(entry.download, `${repository}/releases/download/v${entry.version}/dist-release.zip`);
  assert(
    typeof entry.preview === 'string' &&
      entry.preview.startsWith(`https://raw.githubusercontent.com/xinian5216/${repoName}/v${entry.version}/`),
    'Preview URL must be pinned to the immutable release tag',
  );
  assert(isLocalizedText(entry.name), 'Required metadata name missing');
  assert(isLocalizedText(entry.description), 'Required metadata description missing');
  assert(isLocalizedText(entry.author), 'Required metadata author missing');

  if (!process.argv.includes('--remote')) return;

  await checkPreview(entry.preview);

  const response = await fetch(entry.download, { signal: AbortSignal.timeout(30000) });
  assert(response.ok, `Asset download failed (${response.status}): ${entry.download}`);
  const chunks = [];
  let size = 0;
  const maxBytes = 100 * 1024 * 1024;
  for await (const chunk of response.body) {
    size += chunk.length;
    assert(size <= maxBytes, 'Theme package exceeds 100 MiB');
    chunks.push(chunk);
  }
  const zip = Buffer.concat(chunks);
  assert.equal(crypto.createHash('sha256').update(zip).digest('hex'), entry.sha256, 'Asset checksum mismatch');

  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'komari-theme-catalog-'));
  const file = path.join(dir, 'theme.zip');
  try {
    fs.writeFileSync(file, zip);

    const manifestResult = spawnSync('unzip', ['-p', file, 'komari-theme.json'], {
      encoding: 'utf8',
      maxBuffer: 2 * 1024 * 1024,
    });
    if (manifestResult.error) throw manifestResult.error;
    assert.equal(manifestResult.status, 0, 'Cannot read root komari-theme.json');
    const manifest = JSON.parse(manifestResult.stdout);
    assert.equal(manifest.short, entry.short, 'Manifest short mismatch');
    assert.equal(manifest.version, entry.version, 'Manifest version mismatch');
    assert.equal(manifest.url, entry.url, 'Manifest url mismatch');

    const listResult = spawnSync('unzip', ['-Z1', file], {
      encoding: 'utf8',
      maxBuffer: 8 * 1024 * 1024,
    });
    if (listResult.error) throw listResult.error;
    assert.equal(listResult.status, 0, 'Cannot list zip entries');
    const entries = listResult.stdout
      .split(/\r?\n/)
      .map((line) => line.trim())
      .filter(Boolean);
    assert(entries.includes('dist/index.html'), 'Theme package missing dist/index.html');
    for (const item of entries) {
      assert(!item.startsWith('/'), `Unsafe absolute path in zip: ${item}`);
      assert(!item.split('/').includes('..'), `Unsafe path traversal in zip: ${item}`);
    }
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
  console.log(`Verified ${entry.short} ${entry.version}: ${size} bytes`);
}

(async () => {
  for (const entry of catalog.themes) {
    await verify(entry);
  }
  console.log('Stable theme catalog is valid.');
})().catch((error) => {
  console.error(error.message);
  process.exitCode = 1;
});
