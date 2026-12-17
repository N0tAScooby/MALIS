import { formatDate } from '@angular/common';

import english from '../../../../languages/en.json';
import { de } from './de';
import {
  currentLocale,
  roleLabel,
  setLanguage,
  supportedLocale,
  t,
  TextKey,
} from './i18n';
import { MalisPaginatorIntl } from './paginator-intl';

const placeholders = (text: string) => (text.match(/\{\w+\}/g) ?? []).sort();

describe('i18n', () => {
  afterEach(() => setLanguage());

  it('is German when nothing is provided', async () => {
    await setLanguage(undefined, undefined);
    expect(currentLocale()).toBe('de-DE');
    expect(t('common.cancel')).toBe('Abbrechen');
    expect(document.documentElement.lang).toBe('de');
  });

  it('overrides single texts and keeps German for the rest', async () => {
    await setLanguage(undefined, { 'common.cancel': 'Stop' });
    expect(t('common.cancel')).toBe('Stop');
    expect(t('common.save')).toBe('Speichern');
  });

  it('fills placeholders', () => {
    expect(t('paginator.range', { start: 1, end: 10, total: 42 })).toBe(
      '1 – 10 von 42'
    );
    expect(t('expiry.correct')).toContain('{amount}');
  });

  it('loads the date formats of the locale', async () => {
    const date = new Date(2026, 0, 31);
    for (const [locale, expected] of [
      ['en-GB', '31/01/2026'],
      ['fr-FR', '31/01/2026'],
      ['de-DE', '31.01.26'],
    ]) {
      await setLanguage(locale);
      expect(formatDate(date, 'shortDate', currentLocale())).toBe(expected);
    }
  });

  it('picks the closest supported locale', async () => {
    expect(supportedLocale('en-AU')).toBe('en-GB');
    expect(supportedLocale('de-AT')).toBe('de-DE');
    expect(supportedLocale('xx-XX')).toBeUndefined();
    await setLanguage('xx-XX');
    expect(currentLocale()).toBe('de-DE');
  });

  it('labels roles and leaves unknown ones alone', async () => {
    expect(roleLabel('klamottenmeister')).toBe('klamottenmeister');
    await setLanguage('en-GB', english.frontend);
    expect(roleLabel('klamottenmeister')).toBe('Clothing manager');
    expect(roleLabel('something')).toBe('something');
  });

  it('translates the paginator', async () => {
    await setLanguage('en-GB', english.frontend);
    const intl = new MalisPaginatorIntl();
    expect(intl.itemsPerPageLabel).toBe('Items per page:');
    expect(intl.getRangeLabel(1, 10, 15)).toBe('11 – 15 of 15');
    expect(intl.getRangeLabel(0, 10, 0)).toBe('0 of 0');
  });

  describe('languages/en.json', () => {
    const en: Record<string, string> = english.frontend;

    it('has exactly the German keys', () => {
      expect(Object.keys(en).sort()).toEqual(Object.keys(de).sort());
    });

    it('keeps every placeholder', () => {
      for (const key of Object.keys(de) as TextKey[]) {
        expect([key, placeholders(en[key])]).toEqual([
          key,
          placeholders(de[key]),
        ]);
      }
    });
  });
});
