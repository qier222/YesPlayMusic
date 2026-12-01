import zh from './zh';
import en from './en';
import pt from './pt';
import id from './id';
import it from './it';
import tr from './tr';
import vi from './vi';
import th from './th';
import pl from './pl';
import nl from './nl';

export const languages = {
  zh: '简体中文',
  en: 'English',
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

const dicts: Record<Lang, Dict> = { zh, en, pt, id, it, tr, vi, th, pl, nl };
export const t = (lang: Lang) => dicts[lang];
export const pathOf = (lang: Lang) => `/${lang}/`;
