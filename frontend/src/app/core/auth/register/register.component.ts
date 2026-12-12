import { Component, ChangeDetectionStrategy } from '@angular/core';
import {
  UntypedFormGroup,
  UntypedFormControl,
  Validators,
} from '@angular/forms';
import { Router } from '@angular/router';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { NetworkService } from 'src/app/services/network-service/network.service';

@Component({
  selector: 'app-register',
  templateUrl: './register.component.html',
  styleUrls: ['./register.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class RegisterComponent {
  constructor(
    private network: NetworkService,
    private router: Router,
    private auth: AuthService
  ) {
    // Prefill the name from the OIDC userinfo claims (given_name/family_name)
    // captured when GET /profile reported no app profile yet. Telephone stays
    // optional and empty.
    this.secondForm.patchValue({
      firstname: this.auth.getPendingGivenName(),
      lastname: this.auth.getPendingFamilyName(),
    });
  }

  // The OIDC account already exists (created at the IdP); this form only
  // collects the app profile details after a first OIDC login.
  public registerBackupPossible = false;

  secondForm: UntypedFormGroup = new UntypedFormGroup({
    firstname: new UntypedFormControl('', Validators.required),
    lastname: new UntypedFormControl('', Validators.required),
    telephone: new UntypedFormControl(''),
    organisation: new UntypedFormControl('', Validators.required),
  });

  public checkSecondFormValid() {
    this.registerBackupPossible = false;
    if (!this.secondForm.get('firstname')?.valid) {
      return;
    }

    if (!this.secondForm.get('lastname')?.valid) {
      return;
    }

    if (!this.secondForm.get('organisation')?.valid) {
      return;
    }

    this.registerBackupPossible = true;
  }

  public createprofile() {
    this.network
      .register(
        this.secondForm.get('firstname')?.value,
        this.secondForm.get('lastname')?.value,
        this.secondForm.get('organisation')?.value,
        this.secondForm.get('telephone')?.value
      )
      .subscribe(() => {
        // profile created — reload it so the session is fully established,
        // then enter the app
        this.auth.loadProfile().then(result => {
          if (result.state === 'ok') {
            this.router.navigate(['home/orders']);
          }
        });
      });
  }
}
