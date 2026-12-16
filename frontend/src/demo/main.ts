// Entry point of the static demo (npm run build:demo). It runs the unchanged
// app against an in-browser fake backend. Not part of the production build.
import { HashLocationStrategy, LocationStrategy } from '@angular/common';
import { HTTP_INTERCEPTORS } from '@angular/common/http';
import {
  enableProdMode,
  inject,
  Injectable,
  NgModule,
  NgModuleRef,
  provideZoneChangeDetection,
} from '@angular/core';
import { platformBrowser } from '@angular/platform-browser';
import { Router } from '@angular/router';

import { AppComponent } from '../app/app.component';
import { AppModule } from '../app/app.module';
import { setLanguage } from '../app/i18n/i18n';
import { AuthService } from '../app/services/auth-service/auth.service';
import { BrandingService } from '../app/services/branding-service/branding.service';
import { DataService } from '../app/services/data-service/data.service';
import { NetworkService } from '../app/services/network-service/network.service';
import {
  currentProfile,
  DEMO_ROLES,
  DemoBackend,
  loadFixtures,
  switchProfile,
} from './demo-backend';
import { demoLanguage, ENGLISH, switchLanguage } from './language';

/** Keeps the chosen role across the reload of a language switch. */
const ROLE_KEY = 'malis_demo_role';

/** There is no identity provider: "Anmelden" goes straight into the app. */
@Injectable()
class DemoAuthService extends AuthService {
  private readonly demoRouter: Router;

  constructor() {
    const router = inject(Router);
    super(router, inject(NetworkService), inject(DataService));
    this.demoRouter = router;
  }

  public override redirectToLogin() {
    this.demoRouter.navigate(['home']);
  }
}

/** Keeps the built-in default branding without asking a backend. */
@Injectable()
class DemoBrandingService extends BrandingService {
  public override async load(): Promise<void> {
    document.title = 'MALIS Demo';
    if (demoLanguage() !== 'en') {
      await setLanguage();
      return;
    }
    await setLanguage(ENGLISH.locale, ENGLISH.frontend);

    // the server side of the branding, here taken from the same file
    const texts = ENGLISH.backend;
    const categories = ['1', '2'].map(id => {
      const name =
        id === '1'
          ? texts['branding.category1Name']
          : texts['branding.category2Name'];
      return {
        shortName: name,
        button: texts['branding.categoryButton'].replace('{name}', name),
        title: texts['branding.categoryTitle'].replace('{name}', name),
      };
    });
    this.config = {
      ...this.config,
      description: texts['branding.description'],
      loginHint: texts['branding.loginHint'],
      categories,
    };
  }
}

@NgModule({
  imports: [AppModule],
  providers: [
    { provide: HTTP_INTERCEPTORS, useClass: DemoBackend, multi: true },
    { provide: LocationStrategy, useClass: HashLocationStrategy },
    { provide: AuthService, useClass: DemoAuthService },
    { provide: BrandingService, useClass: DemoBrandingService },
  ],
  bootstrap: [AppComponent],
})
class DemoModule {}

/** Badge with the link to the repository and the role switcher. */
function showDemoBar(app: NgModuleRef<DemoModule>) {
  const router = app.injector.get(Router);
  const auth = app.injector.get(AuthService);

  const bar = document.createElement('div');
  bar.style.cssText =
    'position:fixed;right:12px;bottom:12px;z-index:2000;display:flex;gap:10px;' +
    'align-items:center;padding:6px 12px;border-radius:18px;background:#222e;' +
    'color:#fff;font:12px Roboto,sans-serif';

  const label = document.createElement('label');
  label.textContent = 'Demo · view as ';
  const select = document.createElement('select');
  select.setAttribute('aria-label', 'Role');
  for (const role of DEMO_ROLES) {
    select.add(new Option(role.label, String(role.profileid)));
  }
  const savedRole = sessionStorage.getItem(ROLE_KEY);
  if (savedRole && DEMO_ROLES.some(r => String(r.profileid) === savedRole)) {
    select.value = savedRole;
  }
  let current = select.value;
  select.addEventListener('change', async () => {
    // leaving can be refused, e.g. to keep a half-filled shopping cart
    if (router.url !== '/login' && !(await router.navigateByUrl('/login'))) {
      select.value = current;
      return;
    }
    current = select.value;
    switchProfile(Number(current));
    auth.endSession();
    await router.navigateByUrl('/home/orders');
  });
  label.appendChild(select);

  const link = document.createElement('a');
  link.href = 'https://github.com/N0tAScooby/MALIS';
  link.textContent = 'GitHub';
  link.style.color = '#fff';

  const language = document.createElement('select');
  language.setAttribute('aria-label', 'Language');
  language.add(new Option('Deutsch', 'de'));
  language.add(new Option('English', 'en'));
  language.value = demoLanguage();
  language.addEventListener('change', () => {
    sessionStorage.setItem(ROLE_KEY, String(currentProfile()));
    switchLanguage(language.value === 'en' ? 'en' : 'de');
  });

  bar.append(label, language, link);
  document.body.appendChild(bar);
}

enableProdMode();

loadFixtures()
  .then(() => {
    const role = Number(sessionStorage.getItem(ROLE_KEY));
    if (DEMO_ROLES.some(r => r.profileid === role)) {
      switchProfile(role);
    }
  })
  .then(() =>
    platformBrowser().bootstrapModule(DemoModule, {
      applicationProviders: [provideZoneChangeDetection()],
    })
  )
  .then(showDemoBar)
  .catch(err => console.error(err));
