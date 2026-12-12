import { Injectable } from '@angular/core';
import { Router } from '@angular/router';
import { firstValueFrom } from 'rxjs';
import { NetworkService, User } from '../network-service/network.service';
import { DataService } from '../data-service/data.service';
import { environment } from 'src/environments/environment';

// Session state according to GET /profile; no_profile = first login.
export type ProfileState = 'unauthenticated' | 'no_profile' | 'ok';
export type ProfileResult = {
  state: ProfileState;
  user?: User;
  // Populated when state === 'no_profile' (OIDC claims from the IdP userinfo).
  given_name?: string;
  family_name?: string;
  email?: string;
};

// Alte localStorage-Schlüssel mit personenbezogenen Daten, beim Start gelöscht
const LEGACY_STORAGE_KEYS = [
  'user',
  'acode',
  'clcode',
  'adminroles',
  'clothesmasterroles',
  'orders',
  'orderid',
  'handoutid',
  'workinglist',
];

// Der Benutzer liegt nur im Speicher, nie im localStorage (DSGVO).
@Injectable({
  providedIn: 'root',
})
export class AuthService {
  constructor(
    private router: Router,
    private network: NetworkService,
    private data: DataService
  ) {
    AuthService.removeLegacyStorage();
  }

  private loggedIn = false;
  private isAdmin = false;
  private isClothesMaster = false;
  private user: User | null = null;
  private adminRoles: string[] = [];
  private clothesMasterRoles: string[] = [];
  /** laufender bzw. zuletzt erfolgreicher Profil-Abruf (dedupliziert Guards) */
  private profileRequest: Promise<ProfileResult> | null = null;

  // OIDC name claims captured when GET /profile reports no app profile yet,
  // so the register form can prefill firstname/lastname on first login.
  private pendingGivenName = '';
  private pendingFamilyName = '';

  private static removeLegacyStorage() {
    try {
      for (const key of LEGACY_STORAGE_KEYS) {
        localStorage.removeItem(key);
      }
    } catch {
      // localStorage nicht verfügbar (z. B. Privatmodus) — nichts zu tun
    }
  }

  /** Returns the OIDC given_name captured during the no-profile probe. */
  public getPendingGivenName() {
    return this.pendingGivenName;
  }

  /** Returns the OIDC family_name captured during the no-profile probe. */
  public getPendingFamilyName() {
    return this.pendingFamilyName;
  }

  /** login of user successfull */
  public loginSuccessfull() {
    this.router.navigate(['home']);
    this.loggedIn = true;
  }

  /** logout of user — clears the backend session cookie, then returns to login */
  public logout() {
    this.network.logout().subscribe({
      next: () => this.endSession(),
      // even if the call fails, drop the local session and return to login
      error: () => this.endSession(),
    });
  }

  /** Wie Logout, aber ohne Backend-Aufruf (z. B. nach Kontolöschung). */
  public endSession() {
    this.clearLocalSession();
    this.router.navigate(['login']);
  }

  private clearLocalSession() {
    this.loggedIn = false;
    this.isAdmin = false;
    this.isClothesMaster = false;
    this.user = null;
    this.adminRoles = [];
    this.clothesMasterRoles = [];
    this.profileRequest = null;
    this.pendingGivenName = '';
    this.pendingFamilyName = '';
    this.data.clear();
    try {
      localStorage.removeItem('shoppingcart');
    } catch {
      // ignore
    }
    AuthService.removeLegacyStorage();
  }

  /** kick off OIDC login by redirecting the browser to the backend /api/v1/login */
  public redirectToLogin() {
    window.location.href =
      environment.path + environment.pathExtension + '/login';
  }

  /** get login status  */
  public getLoginStatus() {
    return this.loggedIn;
  }

  /** set user infos so that they are available gloabally (in memory only) */
  public setUserInfo(user: User) {
    this.user = user;
    this.loggedIn = true;
    const role = (user.role ?? '').toLowerCase();
    this.isAdmin = role === 'admin' || role === 'hausel';
    this.isClothesMaster = role === 'klamottenmeister';
  }

  /** get info if user is admin */
  public getAdminStatus() {
    return this.isAdmin;
  }

  /** get info if user is clothesmaster */
  public getClothesMasterStatus() {
    return this.isClothesMaster;
  }

  /** Aktuell angemeldeter Benutzer; null solange das Profil nicht geladen ist. */
  public getUserInfo(): User {
    return this.user as User;
  }

  /** Parameter für GET /purchases bzw. /purchase/{userid} je nach Rolle. */
  public getOrderQuery(): { admin: boolean; userid?: string } {
    return {
      admin: this.isAdmin || this.isClothesMaster,
      userid: this.user?.profileid?.toString(),
    };
  }

  public getAdminRoles() {
    return this.adminRoles;
  }

  public getClothesMasterRoles() {
    return this.clothesMasterRoles;
  }

  public async loadAdminRoles(): Promise<void> {
    try {
      const res = await firstValueFrom(this.network.getAdminRoles());
      this.adminRoles = res?.roles ?? [];
    } catch (err) {
      console.error('error loading admin roles', err);
    }
  }

  public async loadClothesMasterRoles(): Promise<void> {
    try {
      const res = await firstValueFrom(this.network.getClothesMasterRoles());
      this.clothesMasterRoles = res?.roles ?? [];
    } catch (err) {
      console.error('error loading clothesmaster roles', err);
    }
  }

  /** Profil aus dem Speicher, sonst einmalig laden (auch bei parallelen Guards). */
  public ensureProfile(): Promise<ProfileResult> {
    if (this.user) {
      return Promise.resolve({ state: 'ok', user: this.user });
    }
    if (!this.profileRequest) {
      this.profileRequest = this.loadProfile().then(result => {
        // Nur einen erfolgreichen Abruf cachen; sonst beim nächsten Mal neu fragen.
        if (result.state !== 'ok') {
          this.profileRequest = null;
        }
        return result;
      });
    }
    return this.profileRequest;
  }

  public async loadProfile(): Promise<ProfileResult> {
    let body: string;
    try {
      body = await firstValueFrom(this.network.getProfile());
    } catch {
      return { state: 'unauthenticated' };
    }
    let parsed: any;
    try {
      parsed = JSON.parse(body);
    } catch {
      // Only the backend's plain "no_profile" marker means "register first".
      // Anything else (e.g. index.html because /api isn't proxied to the
      // backend) is an error — don't send the user to the register form.
      if (typeof body === 'string' && body.trim() === 'no_profile') {
        return { state: 'no_profile' };
      }
      console.error('GET /profile returned an unexpected response', body);
      return { state: 'unauthenticated' };
    }
    // Authenticated at the IdP but no app profile yet — the backend returns the
    // OIDC name/email claims so the register form can be prefilled.
    if (!parsed || parsed.no_profile === true) {
      this.pendingGivenName = parsed?.given_name ?? '';
      this.pendingFamilyName = parsed?.family_name ?? '';
      return {
        state: 'no_profile',
        given_name: parsed?.given_name,
        family_name: parsed?.family_name,
        email: parsed?.email,
      };
    }
    const user = parsed as User;
    this.setUserInfo(user);
    await Promise.all([this.loadAdminRoles(), this.loadClothesMasterRoles()]);
    return { state: 'ok', user };
  }
}
