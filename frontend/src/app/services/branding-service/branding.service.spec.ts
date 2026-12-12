import { afterEach, describe, expect, it, vi } from 'vitest';
import { BrandingService } from './branding.service';

describe('BrandingService', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('übernimmt Name und Farbe vom Backend', async () => {
    vi.stubGlobal('fetch', () =>
      Promise.resolve(
        new Response(
          JSON.stringify({ name: 'Testlager', primaryColor: '#123456' }),
        ),
      ),
    );
    const service = new BrandingService();

    await service.load();

    expect(service.config.name).toBe('Testlager');
    expect(service.config.accountName).toBe('SSO');
    expect(document.title).toBe('Testlager');
    expect(
      document.documentElement.style.getPropertyValue('--malis-primary'),
    ).toBe('#123456');
  });

  it('behält die Standardwerte, wenn das Backend nicht erreichbar ist', async () => {
    vi.stubGlobal('fetch', () => Promise.reject(new Error('offline')));
    const service = new BrandingService();

    await service.load();

    expect(service.config.name).toBe('MALIS');
  });
});
