/*
 * DE/EN switch of the demo. The app reads its texts once at start, so switching
 * stores the choice and reloads the page (which also resets the demo data).
 */
import english from '../../../languages/en.json';

export type DemoLanguage = 'de' | 'en';

const KEY = 'malis_demo_language';

/** ?lang=en (for links) wins over the last choice; German is the default. */
export function demoLanguage(): DemoLanguage {
  const fromUrl = new URLSearchParams(window.location.search).get('lang');
  if (fromUrl === 'de' || fromUrl === 'en') {
    localStorage.setItem(KEY, fromUrl);
  }
  return localStorage.getItem(KEY) === 'en' ? 'en' : 'de';
}

export function switchLanguage(language: DemoLanguage) {
  localStorage.setItem(KEY, language);
  // the cart holds item names in the old language
  localStorage.removeItem('shoppingcart');
  const url = new URL(window.location.href);
  url.searchParams.delete('lang');
  window.history.replaceState(null, '', url);
  window.location.reload();
}

export const ENGLISH = english;

/** English for the German words in data/fixtures.json. Names stay as they are. */
const SAMPLE_DATA: Record<string, string> = {
  'Beatmungsbeutel Erwachsene': 'Resuscitation bag, adult',
  Dreiecktuch: 'Triangular bandage',
  'Einmalspritzen 5ml': 'Disposable syringes 5 ml',
  'Einsatzhose 52': 'Operational trousers 52',
  'Einsatzjacke XL': 'Operational jacket XL',
  'Einwegkittel M': 'Disposable gown M',
  'FFP2-Maske': 'FFP2 mask',
  Infusionsbesteck: 'Infusion set',
  'Kanülen 0,8mm': 'Cannulas 0.8 mm',
  'Kompressen steril 10x10': 'Sterile compresses 10x10',
  'Nitrilhandschuhe L': 'Nitrile gloves L',
  'Nitrilhandschuhe M': 'Nitrile gloves M',
  'OP-Mütze grün': 'Surgical cap, green',
  'Pflasterrolle 2,5cm': 'Plaster roll 2.5 cm',
  'Poloshirt M': 'Polo shirt M',
  'Rettungsdecke gold/silber': 'Rescue blanket gold/silver',
  'Schutzkittel L': 'Protective gown L',
  'Sicherheitsschuh 43': 'Safety shoe 43',
  'Sterillium 500ml': 'Hand disinfectant 500 ml',
  'Verbandpäckchen 8cm': 'Wound dressing 8 cm',
  'Warnweste gelb': 'Hi-vis vest, yellow',

  '1 Flasche': '1 bottle',
  '1 Paar': '1 pair',
  '1 Rolle': '1 roll',
  '1 Stück': '1 piece',
  '10 Stück': '10 pieces',
  '100 Stück': '100 pieces',
  '20 Stück': '20 pieces',

  Dienstabend: 'Training evening',
  Einkleidung: 'New uniforms',
  Kleidung: 'Clothing',
  Lager: 'Stockroom',
  'RTW-Bestückung': 'Ambulance restock',
  Sanitätsdienst: 'First aid cover',
  Wachstation: 'Lifeguard station',
  Übung: 'Exercise',
  Übungsbestellung: 'Practice order',

  'Altbestellung (Legacy-Benutzer)': 'Old order (legacy user)',
  'Ausstattung neue Helfer': 'Kit for new volunteers',
  'Bestellung Katastrophenschutz': 'Order for civil protection',
  'Bestellung vor Kontolöschung': 'Order before account deletion',
  'Eilbedürftige Nachbestellung': 'Urgent reorder',
  'Klamottenbestellung Q3': 'Clothing order Q3',
  'Lagerauffüllung Verbandsstoffe': 'Restocking dressings',
  'Meine Beispielbestellung': 'My sample order',
  'Rechnungsfertig: Fahrzeugausstattung': 'Ready to bill: vehicle equipment',
  'Rettungshunde Übung Oktober': 'Rescue dog exercise, October',
  'Sanitätsdienst Altstadtfest': 'First aid at the old town festival',
  'Wasserwacht Saisonende Nachfüllung': 'Water rescue end-of-season restock',
  'Winterkleidung Bereitschaft': 'Winter clothing for the unit',

  'Ausgabe Fahrzeugausstattung komplett': 'Vehicle equipment issued in full',
  'Ausgabe Wasserwacht komplett': 'Water rescue order issued in full',
  'Ausgabe vor Kontolöschung': 'Issued before account deletion',
  'Einkleidung Teil 1': 'New uniforms, part 1',
  'Handout Sanitätsdienst': 'Handout first aid cover',
  'Legacy-Ausgabe 2022': 'Legacy issue 2022',
  'Teilausgabe Altstadtfest': 'Partial issue, old town festival',
  'Verfallsbereinigung November': 'Expired stock write-off, November',
  'Übungshandout Juni': 'Exercise handout, June',

  'Offene Bestellungen': 'Open orders',
  'Offene Bestellungen (Vorwoche)': 'Open orders (last week)',
  'Rechnung Zentrallager - Altfall': 'Invoice Zentrallager - old case',
  'Rechnung Zentrallager - Bereitschaft Südheim':
    'Invoice Zentrallager - Bereitschaft Südheim',
  'Rechnung Zentrallager - Wasserwacht Beispielsee':
    'Invoice Zentrallager - Wasserwacht Beispielsee',

  Gelöschter: english.backend['data.anonymizedFirstName'],
  Nutzer: english.backend['data.anonymizedLastName'],
};

/** A copy of the recorded data with the sample words in English. */
export function translateSampleData(value: any): any {
  if (typeof value === 'string') {
    return SAMPLE_DATA[value] ?? value;
  }
  if (Array.isArray(value)) {
    return value.map(translateSampleData);
  }
  if (value && typeof value === 'object') {
    return Object.fromEntries(
      Object.entries(value).map(([k, v]) => [k, translateSampleData(v)])
    );
  }
  return value;
}
