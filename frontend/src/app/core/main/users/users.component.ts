import {
  ChangeDetectorRef,
  Component,
  OnInit,
  ChangeDetectionStrategy,
  inject,
} from '@angular/core';
import { MatDialog, MatDialogRef } from '@angular/material/dialog';
import { MalisDialogService } from 'src/app/shared/malis-dialog.service';
import {
  NetworkService,
  User,
} from 'src/app/services/network-service/network.service';
import { EditUserComponent } from '../../dialogs/edit-user/edit-user.component';
import { MalisCellEvent, MalisTableColumn } from 'src/app/shared/malis-table/malis-table.component';
import { Order } from '../orders/orders.component';
import { BrandingService } from 'src/app/services/branding-service/branding.service';
import { roleLabel, t } from 'src/app/i18n/i18n';

@Component({
  selector: 'app-users',
  templateUrl: './users.component.html',
  styleUrls: ['./users.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class UsersComponent implements OnInit {
  private allusers: User[] = [];
  public tableColumns: MalisTableColumn[] = [
    { key: 'account', label: t('users.account'), type: 'template' },
    { key: 'lastname', label: t('common.lastName') },
    { key: 'firstname', label: t('common.firstName') },
    { key: 'organisation', label: t('common.organisation') },
    { key: 'email', label: t('common.email') },
    { key: 'telephone', label: t('common.telephone') },
    { key: 'role', label: t('common.role'), get: (u: User) => roleLabel(u.role) },
    {
      key: 'isblocked',
      label: t('users.blocked'),
      get: (u: User) => (u.isblocked ? t('common.yes') : t('common.no')),
    },
    {
      key: 'edit',
      label: t('common.edit'),
      type: 'actions',
      actions: [{ action: 'edit', icon: 'edit', label: t('common.edit') }],
    },
  ];
  public cardIcon = (_row: User) => 'person';

  private readonly dialogs = inject(MalisDialogService);

  constructor(
    private network: NetworkService,
    private dialog: MatDialog,
    private changeDetection: ChangeDetectorRef,
    public branding: BrandingService
  ) {}

  ngOnInit(): void {
    this.loadData();
  }

  private loadData() {
    this.network.getUsers().subscribe(res => {
      this.allusers = res;
    });
  }

  public onCellAction(ev: MalisCellEvent) {
    if (ev.action === 'edit') {
      this.editUser(ev.row);
    }
  }

  public editUser(element: User) {
    const dial = this.dialogs.open<EditUserComponent, { saved: boolean }>(
      EditUserComponent,
      {
        data: { user: element },
        panelClass: 'userOrder',
      }
    );
    dial.subscribe(res => {
      if (res.cancelled) {
        this.changeDetection.markForCheck();
        this.changeDetection.detectChanges();
      } else if (res.payload?.saved) {
        this.loadData();
      }
    });
  }
}
