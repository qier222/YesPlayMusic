// Handles / (language redirect) and /download/* (latest-release asset redirect);
// everything else is served as static assets.
// Language redirect rule: the language picked in the menu (cookie `lang`) wins; otherwise the first
// supported language in Accept-Language; otherwise English.
const LANGS = ['zh', 'zh-hant', 'en', 'ja', 'ko', 'fr', 'de', 'es', 'ru', 'pt', 'id', 'it', 'tr', 'vi', 'th', 'pl', 'nl'];
const FALLBACK = 'en';

const REPO = 'https://github.com/qier222/YesPlayMusic';
const API_LATEST = 'https://api.github.com/repos/qier222/YesPlayMusic/releases/latest';
// Generic download paths → asset filename suffix. Asset filenames carry the version
// (YesPlayMusic-<version>-<suffix>), so a static href can never point at them directly:
// this endpoint resolves the latest release at the edge and 302s to the real asset.
const ASSET_SUFFIXES = new Set([
  'macos.dmg',
  'macos-x64.dmg',
  'windows-x64-setup.exe',
  'windows-x64-portable.zip',
  'windows-arm64-setup.exe',
  'windows-arm64-portable.zip',
  'linux-x64.tar.gz',
  'linux-arm64.tar.gz',
]);

function fromCookie(header) {
  const m = header?.match(/(?:^|;\s*)lang=([a-z-]+)/);
  return m && LANGS.includes(m[1]) ? m[1] : null;
}

// Mirrors the app's resolveAppLocale (lib/l10n/l10n.dart): Traditional Chinese (zh-Hant or
// the TW/HK/MO regions) routes to zh-hant, every other zh* variant to zh.
function resolveTag(tag) {
  const subtags = tag.split('-');
  const base = subtags[0];
  if (base === 'zh') {
    const hant = subtags.slice(1).some((x) => ['hant', 'tw', 'hk', 'mo'].includes(x));
    return hant ? 'zh-hant' : 'zh';
  }
  return LANGS.includes(base) ? base : null;
}

function fromAcceptLanguage(header) {
  if (!header) return null;
  const prefs = header
    .split(',')
    .map((part, i) => {
      const [tag, ...params] = part.trim().toLowerCase().split(';');
      const q = params.map((p) => p.trim()).find((p) => p.startsWith('q='));
      return { tag, q: q ? Number(q.slice(2)) || 0 : 1, i };
    })
    .filter((p) => p.tag && p.q > 0)
    .sort((a, b) => b.q - a.q || a.i - b.i);
  for (const { tag } of prefs) {
    const lang = resolveTag(tag);
    if (lang) return lang;
  }
  return null;
}

// Latest release as { tag, assets: [{name}] }, cached at the edge for an hour.
// The API response itself is tiny and anonymous rate limits are per-IP, so the cache
// keeps us well clear of them even on popular links.
async function latestRelease() {
  // caches.default only exists in the Workers runtime — tests call fetch() without it
  const cache = globalThis.caches?.default;
  const cached = cache && (await cache.match(API_LATEST));
  if (cached) return cached.json();
  const res = await fetch(API_LATEST, {
    headers: { Accept: 'application/vnd.github+json', 'User-Agent': 'yesplaymusic-landing' },
  });
  if (!res.ok) return null;
  const data = await res.json();
  const assets = Array.isArray(data.assets) ? data.assets.filter((a) => typeof a?.name === 'string') : [];
  const body = JSON.stringify({ tag: typeof data.tag_name === 'string' ? data.tag_name : null, assets });
  const response = new Response(body, {
    headers: { 'Content-Type': 'application/json', 'Cache-Control': 'public, max-age=3600' },
  });
  if (cache) await cache.put(API_LATEST, response.clone());
  return { tag: typeof data.tag_name === 'string' ? data.tag_name : null, assets };
}

async function downloadAsset(request, suffix, env) {
  const fallback = `${REPO}/releases/latest`;
  try {
    const release = await latestRelease();
    const name = release?.assets.find((a) => a.name.endsWith(`-${suffix}`))?.name;
    if (release?.tag && name) {
      return Response.redirect(`${REPO}/releases/download/${release.tag}/${name}`, 302);
    }
  } catch {
    // fall through to the releases page
  }
  return Response.redirect(fallback, 302);
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);

    if (url.pathname.startsWith('/download/')) {
      const suffix = decodeURIComponent(url.pathname.slice('/download/'.length));
      if (!ASSET_SUFFIXES.has(suffix)) return env.ASSETS.fetch(request);
      return downloadAsset(request, suffix, env);
    }

    if (url.pathname !== '/') return env.ASSETS.fetch(request);

    const lang =
      fromCookie(request.headers.get('Cookie')) ?? fromAcceptLanguage(request.headers.get('Accept-Language')) ?? FALLBACK;
    url.pathname = `/${lang}/`;
    return new Response(null, {
      status: 302,
      headers: {
        Location: url.toString(),
        Vary: 'Accept-Language, Cookie',
        'Cache-Control': 'private, no-store',
      },
    });
  },
};
