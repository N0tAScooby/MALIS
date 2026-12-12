import { TestBed } from '@angular/core/testing';
import { provideRouter, UrlTree } from '@angular/router';

import { AuthGuardService } from './auth-guard.service';
import {
  AuthService,
  ProfileResult,
} from 'src/app/services/auth-service/auth.service';

describe('AuthGuardService', () => {
  let guard: AuthGuardService;
  let result: ProfileResult;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        {
          provide: AuthService,
          useValue: { ensureProfile: () => Promise.resolve(result) },
        },
      ],
    });
    guard = TestBed.inject(AuthGuardService);
  });

  it('lässt angemeldete Benutzer mit Profil durch', async () => {
    result = { state: 'ok' };
    expect(await guard.canActivate()).toBe(true);
  });

  it('schickt Benutzer ohne Profil zur Profilanlage', async () => {
    result = { state: 'no_profile' };
    const res = await guard.canActivate();
    expect(res instanceof UrlTree && res.toString()).toBe(
      '/login?profile=missing'
    );
  });

  it('schickt nicht angemeldete Benutzer zur Anmeldung', async () => {
    result = { state: 'unauthenticated' };
    const res = await guard.canActivate();
    expect(res instanceof UrlTree && res.toString()).toBe('/login');
  });
});
