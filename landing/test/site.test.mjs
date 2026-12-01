import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { links, repo } from '../src/lib/site.ts';
import worker from '../worker/index.js';
import zh from '../src/i18n/zh.ts';
import en from '../src/i18n/en.ts';
import pt from '../src/i18n/pt.ts';
import id from '../src/i18n/id.ts';
import it from '../src/i18n/it.ts';
import tr from '../src/i18n/tr.ts';
import vi from '../src/i18n/vi.ts';
import th from '../src/i18n/th.ts';
import pl from '../src/i18n/pl.ts';
import nl from '../src/i18n/nl.ts';

test('plugin guide links match the landing page language', () => {
  assert.equal(links.plugins.en, `${repo}/blob/main/docs/plugins.md`);
  assert.equal(links.plugins.zh, `${repo}/blob/main/docs/plugins.zh-CN.md`);
});

test('the /download/ endpoint redirects to the real asset of the latest release', async () => {
  const assets = ['macos.dmg', 'macos-x64.dmg', 'windows-x64-setup.exe', 'windows-x64-portable.zip', 'linux-x64.tar.gz', 'linux-arm64.tar.gz']
    .map((suffix) => ({ name: `YesPlayMusic-3.2.1-${suffix}` }));
  const originalFetch = globalThis.fetch;
  globalThis.fetch = async () => Response.json({ tag_name: 'v3.2.1', assets });
  try {
    for (const suffix of ['macos.dmg', 'macos-x64.dmg', 'windows-x64-setup.exe', 'windows-x64-portable.zip', 'linux-x64.tar.gz', 'linux-arm64.tar.gz']) {
      const res = await worker.fetch(
        new Request(`https://yesplaymusic.0xtangerine.com/download/${suffix}`),
        { ASSETS: { fetch: () => new Response('asset') } },
      );
      assert.equal(res.status, 302, suffix);
      assert.equal(
        res.headers.get('Location'),
        `https://github.com/qier222/YesPlayMusic/releases/download/v3.2.1/YesPlayMusic-3.2.1-${suffix}`,
        suffix,
      );
    }
  } finally {
    globalThis.fetch = originalFetch;
  }
});

test('the /download/ endpoint falls back to the releases page when the API fails or the asset is missing', async () => {
  const originalFetch = globalThis.fetch;
  globalThis.fetch = async () => new Response(null, { status: 403 });
  try {
    const res = await worker.fetch(
      new Request('https://yesplaymusic.0xtangerine.com/download/macos.dmg'),
      { ASSETS: { fetch: () => new Response('asset') } },
    );
    assert.equal(res.status, 302);
    assert.equal(res.headers.get('Location'), 'https://github.com/qier222/YesPlayMusic/releases/latest');
  } finally {
    globalThis.fetch = originalFetch;
  }
});

test('unknown /download/ paths are served as static assets, not redirected', async () => {
  const res = await worker.fetch(
    new Request('https://yesplaymusic.0xtangerine.com/download/evil.exe'),
    { ASSETS: { fetch: () => new Response('static-asset') } },
  );
  assert.equal(await res.text(), 'static-asset');
});

function collectStrings(value, prefix = '') {
  if (typeof value === 'string') return [[prefix, value]];
  if (Array.isArray(value)) return value.flatMap((v, i) => collectStrings(v, `${prefix}[${i}]`));
  if (value && typeof value === 'object') {
    return Object.entries(value).flatMap(([k, v]) => collectStrings(v, prefix ? `${prefix}.${k}` : k));
  }
  return [];
}

test('all 10 landing page dictionaries have full key parity and clean punctuation', () => {
  const dicts = { zh, en, pt, id, it, tr, vi, th, pl, nl };
  const zhKeys = collectStrings(zh).map(([k]) => k);
  const cjkPunct = /[，。：；（）！？]/;

  for (const [lang, dict] of Object.entries(dicts)) {
    const entries = collectStrings(dict);
    assert.deepEqual(
      entries.map(([k]) => k),
      zhKeys,
      `${lang} dictionary keys must match zh`,
    );
    for (const [key, val] of entries) {
      if (key !== 'hero.titlePunct') {
        assert.ok(val.trim().length > 0, `${lang}.${key} must be non-empty`);
      }
      if (lang !== 'zh') {
        assert.equal(cjkPunct.test(val), false, `${lang}.${key} must not contain Chinese full-width punctuation: ${val}`);
      }
    }
  }
});

test('worker redirects / to all supported languages including pt-BR and pt-PT', async () => {
  const cases = [
    ['pt-BR,pt;q=0.9,en;q=0.8', '/pt/'],
    ['pt-PT,pt;q=0.9', '/pt/'],
    ['id-ID,id;q=0.9', '/id/'],
    ['it-IT,it;q=0.9', '/it/'],
    ['tr-TR,tr;q=0.9', '/tr/'],
    ['vi-VN,vi;q=0.9', '/vi/'],
    ['th-TH,th;q=0.9', '/th/'],
    ['pl-PL,pl;q=0.9', '/pl/'],
    ['nl-NL,nl;q=0.9', '/nl/'],
    ['sv-SE,sv;q=0.9', '/en/'],
  ];
  for (const [acceptLanguage, expectedPath] of cases) {
    const res = await worker.fetch(
      new Request('https://yesplaymusic.0xtangerine.com/', { headers: { 'Accept-Language': acceptLanguage } }),
      { ASSETS: { fetch: () => new Response('asset') } },
    );
    assert.equal(res.status, 302);
    assert.equal(new URL(res.headers.get('Location')).pathname, expectedPath);
  }
});

test('non-Chinese typography defaults to English font stacks and Archivo headings', () => {
  const css = readFileSync(new URL('../src/styles/global.css', import.meta.url), 'utf8');
  assert.equal(/:lang\(en\)/.test(css), false, 'global.css must not gate English typography behind :lang(en)');
  assert.match(css, /:root\s*\{[^}]*--en:\s*'Inter Variable',\s*'Inter',\s*system-ui,\s*sans-serif;/);
  assert.match(css, /:root\s*\{[^}]*--wide:\s*'Archivo Expanded',\s*system-ui,\s*sans-serif;/);
  assert.match(css, /:root:lang\(zh\)\s*\{[^}]*--en:\s*'Inter Variable',\s*'Inter',\s*var\(--zh\);/);
  assert.match(css, /:root:lang\(zh\)\s*\{[^}]*--wide:\s*'Archivo Expanded',\s*var\(--zh\);/);
  assert.match(css, /\.hero h1\s*\{[^}]*font-family:\s*var\(--wide\);/);
  assert.match(css, /:where\(:lang\(zh\)\)\s+\.hero h1\s*\{[^}]*font-family:\s*var\(--en\);/);
});
