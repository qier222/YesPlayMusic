import assert from 'node:assert/strict';
import { readFileSync, existsSync } from 'node:fs';
import { test } from 'node:test';
import { links, repo } from '../src/lib/site.ts';
import worker from '../worker/index.js';
import zh from '../src/i18n/zh.ts';
import zhHant from '../src/i18n/zh-hant.ts';
import en from '../src/i18n/en.ts';
import ja from '../src/i18n/ja.ts';
import ko from '../src/i18n/ko.ts';
import fr from '../src/i18n/fr.ts';
import de from '../src/i18n/de.ts';
import es from '../src/i18n/es.ts';
import ru from '../src/i18n/ru.ts';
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

const dicts = { zh, 'zh-hant': zhHant, en, ja, ko, fr, de, es, ru, pt, id, it, tr, vi, th, pl, nl };
const langCodes = Object.keys(dicts);

test('the site supports exactly the same 17 languages as the app', () => {
  assert.equal(langCodes.length, 17);
  assert.deepEqual(langCodes, ['zh', 'zh-hant', 'en', 'ja', 'ko', 'fr', 'de', 'es', 'ru', 'pt', 'id', 'it', 'tr', 'vi', 'th', 'pl', 'nl']);
});

test('all 17 landing page dictionaries have full key parity and clean punctuation', () => {
  const zhKeys = collectStrings(zh).map(([k]) => k);
  const cjkPunct = /[，。：；（）！？]/;
  // Chinese and Japanese use CJK punctuation natively; every other language must not
  const cjkPunctLangs = new Set(['zh', 'zh-hant', 'ja']);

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
      if (!cjkPunctLangs.has(lang)) {
        assert.equal(cjkPunct.test(val), false, `${lang}.${key} must not contain Chinese full-width punctuation: ${val}`);
      }
    }
  }
});

test('zh-hant dictionary uses Traditional Chinese wording, not character-converted Simplified', () => {
  assert.equal(zhHant.htmlLang, 'zh-Hant');
  const all = collectStrings(zhHant).map(([, v]) => v).join('\n');
  // Common mechanical conversions that differ from natural Traditional Chinese usage
  for (const bad of ['设置', '插件', '视频', '默认', '网络', '软件', '内存', '硬盘']) {
    assert.equal(all.includes(bad), false, `zh-hant must not contain Simplified or unnatural wording: ${bad}`);
  }
  assert.ok(all.includes('設定'), 'zh-hant should use 設定 for Settings');
  assert.ok(all.includes('外掛'), 'zh-hant should use 外掛 for plugins');
  assert.ok(all.includes('佇列'), 'zh-hant should use 佇列 for queue');
});

test('no dictionary mentions the discontinued online service', () => {
  const banned = /netease|网易云|網易雲/i;
  for (const [lang, dict] of Object.entries(dicts)) {
    for (const [key, val] of collectStrings(dict)) {
      assert.equal(banned.test(val), false, `${lang}.${key} must not mention the online service: ${val}`);
    }
  }
});

async function fetchRoot(headers) {
  return worker.fetch(
    new Request('https://yesplaymusic.0xtangerine.com/', { headers }),
    { ASSETS: { fetch: () => new Response('asset') } },
  );
}

test('worker redirects / to all supported languages including pt-BR and pt-PT', async () => {
  const cases = [
    ['zh-CN,zh;q=0.9', '/zh/'],
    ['zh-Hans-CN,zh;q=0.9', '/zh/'],
    ['zh-SG,zh;q=0.9', '/zh/'],
    ['zh-Hant,zh;q=0.9', '/zh-hant/'],
    ['zh-TW,zh;q=0.9', '/zh-hant/'],
    ['zh-HK,zh;q=0.9', '/zh-hant/'],
    ['zh-MO,zh;q=0.9', '/zh-hant/'],
    ['zh-Hant-TW,zh;q=0.9', '/zh-hant/'],
    ['ja-JP,ja;q=0.9', '/ja/'],
    ['ko-KR,ko;q=0.9', '/ko/'],
    ['fr-FR,fr;q=0.9', '/fr/'],
    ['fr-CA,fr;q=0.8', '/fr/'],
    ['de-DE,de;q=0.9', '/de/'],
    ['es-ES,es;q=0.9', '/es/'],
    ['es-MX,es;q=0.9', '/es/'],
    ['ru-RU,ru;q=0.9', '/ru/'],
    ['en-US,en;q=0.9', '/en/'],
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
    const res = await fetchRoot({ 'Accept-Language': acceptLanguage });
    assert.equal(res.status, 302);
    assert.equal(new URL(res.headers.get('Location')).pathname, expectedPath, `Accept-Language: ${acceptLanguage}`);
  }
});

test('worker honors q-values and skips unsupported languages in order', async () => {
  const res = await fetchRoot({ 'Accept-Language': 'sv;q=0.9,zh-HK;q=0.7,fr;q=0.8' });
  assert.equal(new URL(res.headers.get('Location')).pathname, '/fr/');
  const res2 = await fetchRoot({ 'Accept-Language': 'sv;q=0.9,zh-HK;q=0.7' });
  assert.equal(new URL(res2.headers.get('Location')).pathname, '/zh-hant/');
});

test('worker honors the lang cookie, including hyphenated zh-hant', async () => {
  const cases = [
    ['lang=zh-hant', '/zh-hant/'],
    ['lang=ja', '/ja/'],
    ['lang=ko', '/ko/'],
    ['lang=fr', '/fr/'],
    ['lang=de', '/de/'],
    ['lang=es', '/es/'],
    ['lang=ru', '/ru/'],
    ['lang=zh', '/zh/'],
    ['theme=dark; lang=zh-hant', '/zh-hant/'],
    ['lang=xx-invalid', '/ja/'], // invalid cookie falls through to Accept-Language
  ];
  for (const [cookie, expectedPath] of cases) {
    const res = await fetchRoot({ Cookie: cookie, 'Accept-Language': 'ja-JP,ja;q=0.9' });
    assert.equal(new URL(res.headers.get('Location')).pathname, expectedPath, `Cookie: ${cookie}`);
  }
  // Cookie wins over Accept-Language
  const res = await fetchRoot({ Cookie: 'lang=ru', 'Accept-Language': 'zh-TW' });
  assert.equal(new URL(res.headers.get('Location')).pathname, '/ru/');
});

test('root fallback page supports all languages and mirrors the worker rules', () => {
  const html = readFileSync(new URL('../src/pages/index.astro', import.meta.url), 'utf8');
  const m = html.match(/var supported = \[([^\]]+)\]/);
  assert.ok(m, 'index.astro must define the supported list');
  const supported = m[1].split(',').map((s) => s.trim().replace(/^'|'$/g, ''));
  assert.deepEqual(supported, langCodes, 'index.astro supported list must match the dictionaries');
  assert.ok(html.includes('lang=([a-z-]+)'), 'index.astro cookie regex must allow hyphenated language codes');
  assert.ok(html.includes("'hant', 'tw', 'hk', 'mo'"), 'index.astro must route Traditional Chinese to zh-hant');
  assert.ok(html.includes("href=\"/zh-hant/\""), 'noscript must link the zh-hant page');
});

test('astro config lists every locale', () => {
  const config = readFileSync(new URL('../astro.config.mjs', import.meta.url), 'utf8');
  const m = config.match(/locales:\s*\[([^\]]+)\]/);
  assert.ok(m, 'astro.config.mjs must define i18n locales');
  const locales = m[1].split(',').map((s) => s.trim().replace(/^'|'$/g, ''));
  assert.deepEqual(locales, langCodes, 'astro locales must match the dictionaries');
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

test('Traditional Chinese typography falls back to Traditional Chinese system fonts', () => {
  const css = readFileSync(new URL('../src/styles/global.css', import.meta.url), 'utf8');
  assert.match(css, /--zh-hant:\s*'PingFang TC',\s*'Microsoft JhengHei',\s*'Noto Sans TC'/);
  assert.match(css, /:root:lang\(zh-hant\)\s*\{[^}]*--en:\s*'Inter Variable',\s*'Inter',\s*var\(--zh-hant\);/);
  assert.match(css, /:root:lang\(zh-hant\)\s*\{[^}]*--wide:\s*'Archivo Expanded',\s*var\(--zh-hant\);/);
});

test('the language menu stays scrollable when all 17 languages fit in view', () => {
  const css = readFileSync(new URL('../src/styles/global.css', import.meta.url), 'utf8');
  assert.match(css, /\.lang-menu\s*\{[^}]*max-height:\s*min\(440px,\s*70vh\)/);
  assert.match(css, /\.lang-menu\s*\{[^}]*overflow-y:\s*auto/);
});

// The remaining tests inspect the production build; run `npm run build` first.
const dist = new URL('../dist/', import.meta.url);
const distExists = existsSync(dist);
const htmlLangOf = { zh: 'zh-CN', 'zh-hant': 'zh-Hant', en: 'en', ja: 'ja', ko: 'ko', fr: 'fr', de: 'de', es: 'es', ru: 'ru', pt: 'pt-BR', id: 'id', it: 'it', tr: 'tr', vi: 'vi', th: 'th', pl: 'pl', nl: 'nl' };

test('the build emits a page for every language with the right html lang and hreflang set', { skip: !distExists }, () => {
  for (const lang of langCodes) {
    const file = new URL(`${lang}/index.html`, dist);
    assert.ok(existsSync(file), `dist/${lang}/index.html must exist`);
    const html = readFileSync(file, 'utf8');
    assert.ok(html.includes(`<html lang="${htmlLangOf[lang]}">`), `${lang} must set <html lang="${htmlLangOf[lang]}">`);
    for (const other of langCodes) {
      assert.ok(html.includes(`hreflang="${htmlLangOf[other]}"`), `${lang} must link hreflang ${htmlLangOf[other]}`);
    }
    assert.ok(html.includes('hreflang="x-default"'), `${lang} must link x-default`);
    assert.ok(html.includes(`rel="canonical" href="https://yesplaymusic.0xtangerine.com/${lang}/"`), `${lang} canonical must point at its own page`);
  }
});

test('the build emits sitemap.xml and llms.txt covering every language', { skip: !distExists }, () => {
  const sitemap = readFileSync(new URL('sitemap.xml', dist), 'utf8');
  for (const lang of langCodes) {
    assert.ok(sitemap.includes(`<loc>https://yesplaymusic.0xtangerine.com/${lang}/</loc>`), `sitemap must list /${lang}/`);
    assert.ok(sitemap.includes(`hreflang="${htmlLangOf[lang]}"`), `sitemap must declare hreflang ${htmlLangOf[lang]}`);
  }
  assert.ok(sitemap.includes('hreflang="x-default"'));
  const llms = readFileSync(new URL('llms.txt', dist), 'utf8');
  for (const lang of langCodes) {
    assert.ok(llms.includes(`/${lang}/`), `llms.txt must link the /${lang}/ page`);
  }
});
