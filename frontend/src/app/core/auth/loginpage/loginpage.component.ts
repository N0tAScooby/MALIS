import { Component, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { BrandingService } from 'src/app/services/branding-service/branding.service';

@Component({
  selector: 'app-loginpage',
  templateUrl: './loginpage.component.html',
  styleUrls: ['./loginpage.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class LoginpageComponent {
  // When true, the user has authenticated at the IdP but has no app profile yet
  // (first login) — show the profile-creation form instead of the login button.
  public profileMissing = false;

  constructor(
    private route: ActivatedRoute,
    public branding: BrandingService,
  ) {
    this.route.queryParams.subscribe(params => {
      this.profileMissing = params['profile'] === 'missing';
    });
  }
}
