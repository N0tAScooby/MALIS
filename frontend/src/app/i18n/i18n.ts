import { registerLocaleData } from '@angular/common';
import localeDe from '@angular/common/locales/de';
import localeDeExtra from '@angular/common/locales/extra/de';
import { Pipe, PipeTransform } from '@angular/core';

import { de } from './de';

export type TextKey = keyof typeof de;

export const DEFAULT_LOCALE = 'de-DE';
registerLocaleData(localeDe, DEFAULT_LOCALE, localeDeExtra);

/** Date and number formats a strings.json can choose; loaded on demand. */
const LOCALES: Record<string, (() => Promise<{ default: unknown }>) | null> = {
  'de-DE': null, // registered above
  'en-GB': () => import('@angular/common/locales/en-GB'),
  'en-US': null, // built into Angular
  'es-ES': () => import('@angular/common/locales/es'),
  'fr-FR': () => import('@angular/common/locales/fr'),
  'it-IT': () => import('@angular/common/locales/it'),
  'nl-NL': () => import('@angular/common/locales/nl'),
};

let locale = DEFAULT_LOCALE;
let overrides: Record<string, string> = {};

export function currentLocale(): string {
  return locale;
}

/** The supported locale closest to the requested one. */
export function supportedLocale(requested: string): string | undefined {
  if (requested in LOCALES) {
    return requested;
  }
  const language = requested.split('-')[0].toLowerCase();
  return Object.keys(LOCALES).find(l => l.startsWith(language + '-'));
}

/**
 * Switches texts and formats. Has to finish before the first component is
 * created: texts are read once, not observed.
 */
export async function setLanguage(
  requestedLocale?: string,
  texts?: Record<string, string>
): Promise<void> {
  overrides = texts ?? {};
  locale = DEFAULT_LOCALE;

  const unknown = Object.keys(overrides).filter(key => !(key in de));
  if (unknown.length > 0) {
    console.warn('strings.json: unknown frontend keys', unknown);
  }

  if (requestedLocale) {
    const found = supportedLocale(requestedLocale);
    if (found) {
      const load = LOCALES[found];
      if (load) {
        registerLocaleData((await load()).default, found);
      }
      locale = found;
    } else {
      console.warn('strings.json: unsupported locale', requestedLocale);
    }
  }
  [document.documentElement.lang] = locale.split('-');
}

/** Text for a key, with {name} placeholders replaced by params. */
export function t(
  key: TextKey,
  params?: Record<string, string | number | null | undefined>
): string {
  const text = overrides[key] ?? de[key];
  if (!params) {
    return text;
  }
  return text.replace(/\{(\w+)\}/g, (match, name: string) =>
    name in params ? String(params[name] ?? '') : match
  );
}

/** Display name of a stored role id. */
export function roleLabel(role: string): string {
  const key = 'role.' + role;
  return key in de ? t(key as TextKey) : role;
}

@Pipe({ name: 't' })
export class TPipe implements PipeTransform {
  transform = t;
}

@Pipe({ name: 'roleLabel' })
export class RoleLabelPipe implements PipeTransform {
  transform = roleLabel;
}
