import { Injectable } from '@angular/core';
import { setLanguage } from 'src/app/i18n/i18n';
import { environment } from 'src/environments/environment';

/** Installation specific texts, language and colour, configured on the backend. */
export interface Category {
  button: string;
  title: string;
  shortName: string;
}

export interface Branding {
  name: string;
  shortName: string;
  description: string;
  loginHint: string;
  accountName: string;
  primaryColor: string;
  /** texts for the stored category ids 1 and 2, in that order */
  categories: Category[];
  /** from the installation's strings.json, absent for plain German */
  locale?: string;
  strings?: Record<string, string>;
}

const DEFAULT_BRANDING: Branding = {
  name: 'MALIS',
  shortName: 'MALIS',
  description: 'Portal für Bestellungen aus dem Lager.',
  loginHint: 'Anmeldung mit dem Konto deiner Organisation.',
  accountName: 'SSO',
  primaryColor: '#1f5f99',
  categories: [
    {
      button: 'Material bestellen',
      title: 'Neue Bestellung: Material',
      shortName: 'Material',
    },
    {
      button: 'Ausrüstung bestellen',
      title: 'Neue Bestellung: Ausrüstung',
      shortName: 'Ausrüstung',
    },
  ],
};

@Injectable({ providedIn: 'root' })
export class BrandingService {
  public config: Branding = DEFAULT_BRANDING;

  /** Runs before the app starts; keeps the defaults if the backend is unreachable. */
  public async load(): Promise<void> {
    try {
      const response = await fetch(
        environment.path + environment.pathExtension + '/config',
        { signal: AbortSignal.timeout(3000) },
      );
      if (response.ok) {
        this.config = { ...DEFAULT_BRANDING, ...(await response.json()) };
      }
    } catch (error) {
      console.warn('Could not load the branding', error);
    }
    await setLanguage(this.config.locale, this.config.strings);
    document.title = this.config.name;
    document.documentElement.style.setProperty(
      '--malis-primary',
      this.config.primaryColor,
    );
  }
}
