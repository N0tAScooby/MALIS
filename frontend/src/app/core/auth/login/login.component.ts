import { Component, ChangeDetectionStrategy } from '@angular/core';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { BrandingService } from 'src/app/services/branding-service/branding.service';

@Component({
  selector: 'app-login',
  templateUrl: './login.component.html',
  styleUrls: ['./login.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class LoginComponent {
  constructor(
    private auth: AuthService,
    public branding: BrandingService,
  ) {}

  /** redirect to the backend OIDC login (the IdP owns credentials) */
  public login() {
    this.auth.redirectToLogin();
  }
}
