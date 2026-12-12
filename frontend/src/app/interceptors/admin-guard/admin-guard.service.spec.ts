import { TestBed } from '@angular/core/testing';
import {
  ActivatedRouteSnapshot,
  provideRouter,
  UrlTree,
} from '@angular/router';

import { AdminGuardService } from './admin-guard.service';
import {
  AuthService,
  ProfileResult,
} from 'src/app/services/auth-service/auth.service';

describe('AdminGuardService', () => {
  let guard: AdminGuardService;
  let result: ProfileResult;
  let role: string;
  const route = {
    data: { roles: ['admin', 'hausel'] },
  } as unknown as ActivatedRouteSnapshot;

  beforeEach(() => {
    const authStub = {
      ensureProfile: () => Promise.resolve(result),
      getUserInfo: () => ({ role }),
    };
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: AuthService, useValue: authStub },
      ],
    });
    guard = TestBed.inject(AdminGuardService);
  });

  it('lässt passende Rollen nach dem (Nach-)Laden des Profils durch', async () => {
    result = { state: 'ok' };
    role = 'admin';
    expect(await guard.canActivate(route)).toBe(true);
  });

  it('leitet andere Rollen auf die Bestellübersicht um', async () => {
    result = { state: 'ok' };
    role = 'user';
    const res = await guard.canActivate(route);
    expect(res instanceof UrlTree && res.toString()).toBe('/home/orders');
  });

  it('leitet ohne Sitzung zur Anmeldung um', async () => {
    result = { state: 'unauthenticated' };
    const res = await guard.canActivate(route);
    expect(res instanceof UrlTree && res.toString()).toBe('/login');
  });
});
