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
import { AuthService } from '../app/services/auth-service/auth.service';
import { BrandingService } from '../app/services/branding-service/branding.service';
import { DataService } from '../app/services/data-service/data.service';
import { NetworkService } from '../app/services/network-service/network.service';
import {
  DEMO_ROLES,
  DemoBackend,
  loadFixtures,
  switchProfile,
} from './demo-backend';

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
  public override load(): Promise<void> {
    document.title = 'MALIS Demo';
    return Promise.resolve();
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
  for (const role of DEMO_ROLES) {
    select.add(new Option(role.label, String(role.profileid)));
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

  bar.append(label, link);
  document.body.appendChild(bar);
}

enableProdMode();

loadFixtures()
  .then(() =>
    platformBrowser().bootstrapModule(DemoModule, {
      applicationProviders: [provideZoneChangeDetection()],
    })
  )
  .then(showDemoBar)
  .catch(err => console.error(err));
