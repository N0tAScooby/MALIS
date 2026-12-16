import { HttpErrorResponse } from '@angular/common/http';
import { Component, ChangeDetectionStrategy } from '@angular/core';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  NetworkService,
  User,
} from 'src/app/services/network-service/network.service';
import { BrandingService } from 'src/app/services/branding-service/branding.service';
import { t } from 'src/app/i18n/i18n';

@Component({
  selector: 'app-personal',
  templateUrl: './personal.component.html',
  styleUrls: ['./personal.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class PersonalComponent {
  public user: User = {
    email: '-',
    firstname: '-',
    isblocked: false,
    lastname: '',
    organisation: '-',
    role: '-',
    telephone: '-',
    profileid: -1,
  };
  public editing = false;
  public deleting = false;

  constructor(
    private auth: AuthService,
    private network: NetworkService,
    private message: MessageService,
    private branding: BrandingService
  ) {
    this.getUserInfo();
  }

  private getUserInfo() {
    const user = this.auth.getUserInfo();
    if (user) {
      // Kopie bearbeiten, damit "Abbrechen" den Zustand im AuthService nicht verändert.
      this.user = { ...user };
    }
  }

  public startEditing() {
    if (this.editing) {
      this.getUserInfo();
    }
    this.editing = !this.editing;
  }

  public changePersonalData() {
    this.network
      .updateUserData(
        this.user.firstname,
        this.user.lastname,
        this.user.organisation,
        this.user.profileid,
        this.user.telephone,
        this.user.email
      )
      .subscribe(
        res => {
          this.editing = false;
          this.auth.setUserInfo({ ...this.user });
        },
        err => {
          this.message.showToast(
            t('personal.updateFailed')
          );
        }
      );
  }

  /** DSGVO Art. 17: eigenes Konto löschen (anonymisieren) — mit Bestätigung. */
  public confirmDeleteAccount() {
    this.message
      .showAlert({
        title: t('personal.confirmTitle'),
        message:
          t('personal.confirmMessage', {
          account: this.branding.config.accountName,
        }),
        buttons: [
          { name: t('common.cancel'), value: 0 },
          { name: t('personal.confirmButton'), value: 1, raised: true },
        ],
      })
      .subscribe(res => {
        if (!res.cancelled && res.payload?.value === 1) {
          this.deleteAccount();
        }
      });
  }

  private deleteAccount() {
    this.deleting = true;
    this.network.deleteOwnAccount().subscribe({
      next: () => {
        this.deleting = false;
        this.message.showToast(t('personal.deleted'));
        // Backend hat das Session-Cookie bereits entfernt.
        this.auth.endSession();
      },
      error: (err: HttpErrorResponse) => {
        this.deleting = false;
        if (
          err.status === 409 &&
          String(err.error ?? '').trim() === 'last_admin'
        ) {
          this.message
            .showAlert({
              title: t('personal.lastAdminTitle'),
              message:
                t('personal.lastAdminMessage'),
              buttons: [{ name: t('common.ok'), value: 0, raised: true }],
            })
            .subscribe();
        } else {
          this.message.showToast(
            t('personal.deleteFailed')
          );
        }
      },
    });
  }
}
