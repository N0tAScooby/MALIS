import {
  Component,
  inject,
  ChangeDetectionStrategy,
} from '@angular/core';
import {
  BurdenAccount,
  NetworkService,
} from 'src/app/services/network-service/network.service';

import { MatDialog, MatDialogRef } from '@angular/material/dialog';
import { MalisDialogService } from 'src/app/shared/malis-dialog.service';
import { MessageService } from 'src/app/services/message-service/message.service';
import { createBurdenAccountDialogComponent } from '../../dialogs/create-burden-account-dialog/create-burden-account-dialog';
import {
  MalisCellEvent,
  MalisTableColumn,
} from 'src/app/shared/malis-table/malis-table.component';

@Component({
  selector: 'app-burden-accounts',
  templateUrl: './burden-accounts.component.html',
  styleUrls: ['./burden-accounts.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class BurdenAccountsComponent {
  public allAccounts: BurdenAccount[] = [];

  public tableColumns: MalisTableColumn[] = [
    { key: 'kst', label: 'KST' },
    { key: 'name', label: 'Name' },
    {
      key: 'delete',
      label: 'Löschen',
      type: 'actions',
      actions: [{ action: 'delete', icon: 'delete', label: 'Löschen' }],
    },
  ];

  private readonly dialogs = inject(MalisDialogService);

  constructor(
    private network: NetworkService,
    private dialog: MatDialog,
    private messageService: MessageService
  ) {
    this.receiveNewData();
  }

  public onCellAction(ev: MalisCellEvent) {
    if (ev.action === 'create') {
      this.openDialog();
    }
    if (ev.action === 'delete') {
      this.deleteBurdenAccount(ev.row);
    }
  }

  public openDialog(editing?: boolean) {
    const dial = this.dialogs.open<createBurdenAccountDialogComponent, { burdenaccount: BurdenAccount }>(
      createBurdenAccountDialogComponent,
      { burdenAccount: null, editing: false },
    );

    dial.subscribe(data => {
      if (!data.cancelled) {
        if (!editing) {
          this.network
            .createBurdenAccount(
              data.payload!.burdenaccount.name,
              data.payload!.burdenaccount.kst
            )
            .subscribe(
              res => {
                this.receiveNewData();
              },
              err => {
                this.messageService.showToast(
                  'Ups! Etwas ist schiefgelaufen: ' + err.error
                );
              }
            );
        }
      }
    });
  }

  private receiveNewData() {
    this.network.getBurdenAccounts().subscribe(allAccounts => {
      this.allAccounts = allAccounts;
    });
  }

  public deleteBurdenAccount(element: BurdenAccount) {
    const dial = this.messageService.showAlert({
      title: 'Eintrag löschen',
      message:
        'Willst du die Kostenstelle ' +
        element.kst +
        ' ' +
        element.name +
        ' wirklich löschen?',
      buttons: [
        { name: 'Abbrechen', value: 0, raised: true },
        { name: 'Löschen', value: 1 },
      ],
    });

    dial.subscribe(res => {
      if (res.payload?.value === 1) {
        this.network
          .deleteBurdenAccount(element.burden_account_id)
          .subscribe(res => {
            this.messageService.showToast(
              element.kst + ' ' + element.name + ' wurde erfolgreich gelöscht.'
            );
            this.receiveNewData();
          });
      }
    });
  }
}
