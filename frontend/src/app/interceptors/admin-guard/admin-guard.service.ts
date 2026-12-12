import { Injectable } from '@angular/core';
import { ActivatedRouteSnapshot, Router, UrlTree } from '@angular/router';
import { AuthService } from 'src/app/services/auth-service/auth.service';

/**
 * Rollen-Guard. Das Profil liegt nur im Speicher; nach einem Reload wird es
 * deshalb zuerst über GET /profile geladen, bevor die Rolle geprüft wird.
 */
@Injectable({
  providedIn: 'root',
})
export class AdminGuardService {
  constructor(
    private auth: AuthService,
    private router: Router
  ) {}

  async canActivate(route: ActivatedRouteSnapshot): Promise<boolean | UrlTree> {
    const result = await this.auth.ensureProfile();
    if (result.state === 'unauthenticated') {
      return this.router.createUrlTree(['/login']);
    }
    if (result.state === 'no_profile') {
      return this.router.createUrlTree(['/login'], {
        queryParams: { profile: 'missing' },
      });
    }

    const { roles } = route.data as { roles?: string[] };
    const role = this.auth.getUserInfo()?.role;
    if (roles && role && roles.includes(role)) {
      return true;
    }
    return this.router.createUrlTree(['/home/orders']);
  }
}
