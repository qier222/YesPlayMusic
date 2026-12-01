// Hand-written per-locale sitemap. Each URL lists hreflang alternates, matching the <head> links.
import { execFileSync } from 'node:child_process';
import type { APIRoute } from 'astro';
import { languages, pathOf, type Lang } from '../i18n';
// <lastmod>: commit date of the latest commit touching landing/, or the build date outside a git checkout.
export function lastmod(): string {
  try {
    // Anchor the pathspec at the repo top level: 'landing/' means the same thing no matter where the build runs
    const top = execFileSync('git', ['rev-parse', '--show-toplevel'], { encoding: 'utf8' }).trim();
    return execFileSync('git', ['log', '-1', '--format=%cI', '--', 'landing/'], { cwd: top, encoding: 'utf8' }).trim() || new Date().toISOString();
  } catch {
    return new Date().toISOString();
  }
}

export const GET: APIRoute = ({ site }) => {
  const langs = Object.keys(languages) as Lang[];
  const href = (p: string) => new URL(p, site).href;
  const hreflang = (l: Lang) => (l === 'zh' ? 'zh-CN' : l);
  const alternates = [
    ...langs.map((l) => `    <xhtml:link rel="alternate" hreflang="${hreflang(l)}" href="${href(pathOf(l))}"/>`),
    `    <xhtml:link rel="alternate" hreflang="x-default" href="${href('/')}"/>`,
  ].join('\n');
  const mod = lastmod();
  const urls = langs.map((l) => `  <url>\n    <loc>${href(pathOf(l))}</loc>\n    <lastmod>${mod}</lastmod>\n${alternates}\n  </url>`).join('\n');
  const body = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">
${urls}
</urlset>
`;
  return new Response(body, { headers: { 'Content-Type': 'application/xml; charset=utf-8' } });
};
