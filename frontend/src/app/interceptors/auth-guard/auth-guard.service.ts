import { Injectable } from '@angular/core';
import { Router, UrlTree } from '@angular/router';
import { AuthService } from 'src/app/services/auth-service/auth.service';

@Injectable({
  providedIn: 'root',
})
export class AuthGuardService {
  constructor(
    private auth: AuthService,
    private router: Router
  ) {}

  /**
   * Das Profil wird nur im Speicher gehalten. Ist es (z. B. nach einem
   * Reload) noch nicht geladen, wird es über GET /profile abgerufen.
   */
  async canActivate(): Promise<boolean | UrlTree> {
    const result = await this.auth.ensureProfile();

    if (result.state === 'ok') {
      return true;
    }

    if (result.state === 'no_profile') {
      // Authenticated at the IdP but no app profile yet — send the user to the
      // profile-creation page.
      return this.router.createUrlTree(['/login'], {
        queryParams: { profile: 'missing' },
      });
    }

    // Not authenticated — land on the Angular login page (the "Anmeldung"
    // gateway). The user clicks "Anmelden" there to be redirected to the IdP.
    return this.router.createUrlTree(['/login']);
  }
}
