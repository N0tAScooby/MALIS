import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { provideRouter } from '@angular/router';

import { AuthService } from './auth.service';
import { DataService } from '../data-service/data.service';

const profile = {
  email: 'max@example.org',
  firstname: 'Max',
  lastname: 'Muster',
  organisation: 'OV Test',
  role: 'admin',
  telephone: '0123',
  isblocked: false,
  profileid: 7,
};

describe('AuthService', () => {
  let service: AuthService;
  let http: HttpTestingController;

  beforeEach(() => {
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    });
    service = TestBed.inject(AuthService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    http.verify();
    localStorage.clear();
  });

  function answerProfileAndRoles() {
    http
      .expectOne(r => r.url.endsWith('/api/v1/profile'))
      .flush(JSON.stringify(profile));
    return Promise.resolve().then(() => {
      http
        .expectOne(r => r.url.endsWith('/users/roles/admin'))
        .flush({ roles: ['admin', 'hausel'] });
      http
        .expectOne(r => r.url.endsWith('/users/roles/clothes'))
        .flush({ roles: ['klamottenmeister'] });
    });
  }

  it('entfernt personenbezogene Altdaten aus dem localStorage', () => {
    localStorage.setItem('user', JSON.stringify(profile));
    localStorage.setItem('orders', '[]');
    localStorage.setItem('shoppingcart', '[]');
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    });
    TestBed.inject(AuthService);
    expect(localStorage.getItem('user')).toBeNull();
    expect(localStorage.getItem('orders')).toBeNull();
    // Warenkorb enthält keine personenbezogenen Daten und bleibt erhalten
    expect(localStorage.getItem('shoppingcart')).toBe('[]');
  });

  it('lädt das Profil über GET /profile und hält es nur im Speicher', async () => {
    const pending = service.ensureProfile();
    await answerProfileAndRoles();
    const result = await pending;

    expect(result.state).toBe('ok');
    expect(service.getUserInfo().email).toBe('max@example.org');
    expect(service.getAdminStatus()).toBe(true);
    expect(service.getAdminRoles()).toEqual(['admin', 'hausel']);
    expect(localStorage.length).toBe(0);

    // zweiter Aufruf kommt aus dem Speicher (kein weiterer Request)
    expect((await service.ensureProfile()).state).toBe('ok');
  });

  it('meldet unauthenticated bei 401', async () => {
    const pending = service.ensureProfile();
    http
      .expectOne(r => r.url.endsWith('/api/v1/profile'))
      .flush('', { status: 401, statusText: 'Unauthorized' });
    expect((await pending).state).toBe('unauthenticated');
  });

  it('schickt bei einer HTML-Antwort (API nicht erreichbar) nicht zur Registrierung', async () => {
    const pending = service.ensureProfile();
    http
      .expectOne(r => r.url.endsWith('/api/v1/profile'))
      .flush('<!doctype html><html></html>');
    expect((await pending).state).toBe('unauthenticated');
  });

  it('erkennt das Klartext-Signal no_profile', async () => {
    const pending = service.ensureProfile();
    http.expectOne(r => r.url.endsWith('/api/v1/profile')).flush('no_profile');
    expect((await pending).state).toBe('no_profile');
  });

  it('verwirft beim Beenden der Sitzung alle Daten im Speicher', async () => {
    const pending = service.ensureProfile();
    await answerProfileAndRoles();
    await pending;
    const data = TestBed.inject(DataService);
    data.setOrders([{ orderid: 1 } as any]);
    localStorage.setItem('shoppingcart', '[]');

    service.endSession();

    expect(service.getUserInfo()).toBeNull();
    expect(service.getAdminStatus()).toBe(false);
    expect(data.getOrders()).toBeNull();
    expect(localStorage.getItem('shoppingcart')).toBeNull();
  });
});
