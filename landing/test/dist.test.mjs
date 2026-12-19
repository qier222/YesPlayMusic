// Verifies the built output (dist/) — run after `npm run build`.
import assert from 'node:assert/strict';
import { readFileSync, existsSync } from 'node:fs';
import { test } from 'node:test';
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

const dist = (p) => readFileSync(new URL(`../dist/${p}`, import.meta.url), 'utf8');
const ldJson = (html) =>
  [...html.matchAll(/<script type="application\/ld\+json">([\s\S]*?)<\/script>/g)].map((m) => JSON.parse(m[1]));

const dicts = { zh, 'zh-hant': zhHant, en, ja, ko, fr, de, es, ru, pt, id, it, tr, vi, th, pl, nl };
const pages = Object.fromEntries(Object.keys(dicts).map((lang) => [lang, dist(`${lang}/index.html`)]));

test('all 17 locale pages are built', () => {
  for (const lang of Object.keys(dicts)) {
    assert.ok(existsSync(new URL(`../dist/${lang}/index.html`, import.meta.url)), `missing dist/${lang}/index.html`);
  }
});

for (const [lang, html] of Object.entries(pages)) {
  const d = dicts[lang];

  test(`${lang}: exactly one preload image (the LCP slide)`, () => {
    const images = html.match(/<link rel="preload" as="image"/g) ?? [];
    assert.equal(images.length, 1);
    assert.match(html, /<link rel="preload" as="image"[^>]*fetchPriority="high"/);
  });

  test(`${lang}: JSON-LD is a valid schema.org SoftwareApplication`, () => {
    const [ld] = ldJson(html);
    assert.equal(ld['@context'], 'https://schema.org');
    assert.equal(ld['@type'], 'SoftwareApplication');
    assert.equal(ld['@graph'], undefined, 'no other types in the JSON-LD');
    assert.equal(ld.name, 'YesPlayMusic');
    assert.equal(ld.applicationCategory, 'MultimediaApplication');
    assert.equal(ld.operatingSystem, 'macOS 13+, Windows, Linux');
    assert.deepEqual(ld.offers, { '@type': 'Offer', price: '0', priceCurrency: 'USD' });
    assert.equal(ld.downloadUrl, 'https://github.com/qier222/YesPlayMusic/releases/latest');
    assert.equal(ld.description, d.description);
    assert.equal(ld.url, `https://yesplaymusic.0xtangerine.com/${lang}/`);
    assert.deepEqual(ld.author, { '@type': 'Person', name: 'qier222', url: 'https://github.com/qier222' });
    assert.equal(ld.inLanguage, d.htmlLang);
    assert.equal(ld.aggregateRating, undefined);
    assert.equal(ld.review, undefined);
  });

  test(`${lang}: download section renders statically with direct asset links`, () => {
    assert.match(html, /<section[^>]*id="download"/);
    for (const p of d.download.platforms) {
      assert.ok(html.includes(p.detail), `platform detail missing: ${p.detail}`);
      for (const a of p.assets) {
        assert.match(a.url, /^\/download\/[\w.-]+$/, `asset url must be a /download/ redirect: ${a.url}`);
        assert.ok(html.includes(`href="${a.url}"`), `asset link missing from static HTML: ${a.url}`);
      }
    }
    // the section must not offer the generic releases page as the per-platform button target
    const section = html.slice(html.indexOf('id="download"'), html.indexOf('class="footer"'));
    assert.equal((section.match(/href="[^"]*"/g) ?? []).filter((h) => h.includes('releases/download/') || h.includes('releases/latest/download')).length, 0, 'no stale versioned or latest/download hrefs');
    assert.equal((section.match(/href="\/download\//g) ?? []).length, 6, 'exactly 6 direct asset links in the download section (2 macOS + 2 Windows installers + 2 Linux)');
    assert.ok(!section.includes('portable'), 'no portable links anywhere in the download section');
    // no modal leftovers
    assert.ok(!html.includes('modal-backdrop'), 'modal markup must be gone');
  });

  test(`${lang}: new-section copy is localized, not English fallback`, () => {
    if (lang === 'en') return;
    // The English copy must not appear in a non-English page's download section
    assert.ok(!html.includes(en.download.platforms[1].note), `English download copy leaked into ${lang}`);
    assert.ok(!html.includes(en.download.title), `English download title leaked into ${lang}`);
  });
}

test('sitemap.xml has <lastmod> on every URL and keeps hreflang alternates', () => {
  const xml = dist('sitemap.xml');
  const urls = xml.match(/<url>/g) ?? [];
  assert.equal(urls.length, Object.keys(dicts).length);
  assert.equal((xml.match(/<lastmod>/g) ?? []).length, urls.length);
  assert.match(xml.match(/<lastmod>([^<]*)/)[1], /^\d{4}-\d{2}-\d{2}T/);
  assert.ok(xml.includes('hreflang="zh-CN"'));
  assert.ok(xml.includes('hreflang="x-default"'));
});

test('_headers carries immutable caching for hashed assets', () => {
  const headers = dist('_headers');
  assert.match(headers, /\/_astro\/\*\n {2}Cache-Control: public, max-age=31536000, immutable/);
  assert.match(headers, /\/llms\.txt\n {2}Content-Type: text\/plain; charset=utf-8/);
});

test('Search Console verification file is deployed unchanged', () => {
  const src = readFileSync(new URL('../public/google11c8590d30ed99bc.html', import.meta.url), 'utf8');
  assert.equal(dist('google11c8590d30ed99bc.html'), src);
});
