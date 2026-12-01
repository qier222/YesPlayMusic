import zh from './zh';
import zhHant from './zh-hant';
import en from './en';
import ja from './ja';
import ko from './ko';
import fr from './fr';
import de from './de';
import es from './es';
import ru from './ru';
import pt from './pt';
import id from './id';
import it from './it';
import tr from './tr';
import vi from './vi';
import th from './th';
import pl from './pl';
import nl from './nl';

// Same order as the app's AppLanguage list (lib/l10n/l10n.dart)
export const languages = {
  zh: '简体中文',
  'zh-hant': '繁體中文',
  en: 'English',
  ja: '日本語',
  ko: '한국어',
  fr: 'Français',
  de: 'Deutsch',
  es: 'Español',
  ru: 'Русский',
  pt: 'Português',
  id: 'Bahasa Indonesia',
  it: 'Italiano',
  tr: 'Türkçe',
  vi: 'Tiếng Việt',
  th: 'ไทย',
  pl: 'Polski',
  nl: 'Nederlands',
} as const;
export type Lang = keyof typeof languages;
export type Dict = typeof zh;

const dicts: Record<Lang, Dict> = { zh, 'zh-hant': zhHant, en, ja, ko, fr, de, es, ru, pt, id, it, tr, vi, th, pl, nl };
export const t = (lang: Lang) => dicts[lang];
export const pathOf = (lang: Lang) => `/${lang}/`;
// Canonical BCP-47 tags for hreflang attributes (language code casing: zh-hant → zh-Hant)
export const hreflangOf = (lang: Lang) => dicts[lang].htmlLang;
