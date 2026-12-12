import { Injectable } from '@angular/core';
import { environment } from 'src/environments/environment';

/** Installation specific texts and colour, configured on the backend (BRAND_*). */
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
      console.warn('Branding konnte nicht geladen werden', error);
    }
    document.title = this.config.name;
    document.documentElement.style.setProperty(
      '--malis-primary',
      this.config.primaryColor,
    );
  }
}
