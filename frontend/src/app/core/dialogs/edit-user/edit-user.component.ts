import { HttpErrorResponse } from '@angular/common/http';
import {
  Component,
  Inject,
  OnInit,
  ChangeDetectionStrategy,
} from '@angular/core';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  NetworkService,
  User,
} from 'src/app/services/network-service/network.service';
import { Order } from '../../main/orders/orders.component';
import { EditOrderDialogComponent } from '../edit-order-dialog/edit-order-dialog.component';
import { t } from 'src/app/i18n/i18n';

@Component({
  selector: 'app-edit-user',
  templateUrl: './edit-user.component.html',
  styleUrls: ['./edit-user.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class EditUserComponent implements OnInit {
  public user: UserExtended;
  public roles: string[] = [];

  constructor(
    @Inject(MAT_DIALOG_DATA) public data: { user: User },
    private network: NetworkService,
    private dialogRef: MatDialogRef<EditUserComponent>,
    private messageService: MessageService
  ) {
    this.network.getRoles().subscribe(
      (roles: any) => {
        this.roles = roles.roles;
      },
      err => {}
    );
  }

  ngOnInit(): void {
    this.user = this.data.user as UserExtended;
    this.user.selectedRole = this.user.role;
    this.user.selectedBlocked = this.user.isblocked;
  }

  public updateUser() {
    if (this.user.role !== this.user.selectedRole) {
      this.network
        .changeUserRole(this.user.profileid, this.user.selectedRole)
        .subscribe(
          res => {},
          err => {},
          () => {}
        );
    }
    if (this.user.isblocked !== this.user.selectedBlocked) {
      this.network
        .changeUserBlockedStatus(this.user.profileid, this.user.selectedBlocked)
        .subscribe(
          res => {},
          err => {},
          () => {}
        );
    }
    this.dialogRef.close({ cancelled: false, payload: { saved: true } });
  }

  public confirmAnonymize() {
    this.messageService
      .showAlert({
        title: t('editUser.confirmTitle'),
        message:
          t('editUser.confirmMessage', {
          name: `${this.user.firstname} ${this.user.lastname}`,
        }),
        buttons: [
          { name: t('common.cancel'), value: 0 },
          { name: t('editUser.confirmButton'), value: 1, raised: true },
        ],
      })
      .subscribe(res => {
        if (!res.cancelled && res.payload?.value === 1) {
          this.anonymize();
        }
      });
  }

  private anonymize() {
    this.network.adminAnonymizeUser(this.user.profileid).subscribe({
      next: () => {
        this.messageService.showToast(t('editUser.anonymized'));
        /*
         * saved → Benutzerliste wird neu geladen (anonymisierte Benutzer
         * liefert GET /admin/users nicht mehr aus).
         */
        this.dialogRef.close({ cancelled: false, payload: { saved: true } });
      },
      error: (err: HttpErrorResponse) => {
        this.messageService.showToast(
          err.status === 403
            ? t('editUser.selfError')
            : t('editUser.anonymizeFailed')
        );
      },
    });
  }

  public close() {
    this.dialogRef.close({ cancelled: true });
  }
}

export type UserExtended = {
  email: string;
  firstname: string;
  isblocked: boolean;
  lastname: string;
  organisation: string;
  role: string;
  telephone: string;
  profileid: number;
  selectedRole: string;
  selectedBlocked: boolean;
};
