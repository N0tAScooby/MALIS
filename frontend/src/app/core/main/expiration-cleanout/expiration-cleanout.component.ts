import {
  Component,
  ChangeDetectionStrategy,
} from '@angular/core';
import { MatDialog, MatDialogRef } from '@angular/material/dialog';
import { Router } from '@angular/router';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  ExpirationCleanout,
  Handout,
  NetworkService,
} from 'src/app/services/network-service/network.service';
import { CreateOrderDialogComponent } from '../../dialogs/create-order-dialog/create-order-dialog.component';
import {
  MalisCellEvent,
  MalisTableColumn,
} from 'src/app/shared/malis-table/malis-table.component';

@Component({
  selector: 'app-expiration-cleanout',
  templateUrl: './expiration-cleanout.component.html',
  styleUrls: ['./expiration-cleanout.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class ExpirationCleanoutComponent {
  public allItems: ExpirationCleanout[] = [];

  public tableColumns: MalisTableColumn[] = [
    {
      key: 'forename',
      label: 'Admin Vorname',
      get: (i: ExpirationCleanout) => i.admin_user_firstname,
    },
    {
      key: 'lastname',
      label: 'Admin Nachname',
      get: (i: ExpirationCleanout) => i.admin_user_lastname,
    },
    {
      key: 'comment',
      label: 'Kommentar',
      get: (i: ExpirationCleanout) => i.handout_comment,
    },
    {
      key: 'date',
      label: 'Erstellungsdatum',
      type: 'date',
      get: (i: ExpirationCleanout) => i.handoutdate,
    },
    {
      key: 'delete',
      label: 'Löschen',
      type: 'actions',
      actions: [{ action: 'delete', icon: 'delete', label: 'Löschen' }],
    },
  ];

  public cardIcon = (_row: ExpirationCleanout) => 'inventory';

  constructor(
    private network: NetworkService,
    private dialog: MatDialog,
    private messageService: MessageService,
    private router: Router
  ) {
    this.receiveNewData();
  }

  public onCellAction(ev: MalisCellEvent) {
    if (ev.action === 'create') {
      this.openDialog();
    }
    if (ev.action === 'report') {
      this.getInventoryPrintout();
    }
    if (ev.action === 'delete') {
      this.deleteHandout(ev.row);
    }
  }

  public getInventoryPrintout() {
    this.network.getInventoryPrintout().subscribe(
      res => {
        this.downloadBillPdf(true, res);
      },
      err => {
        this.messageService.showToast('Erstellen nicht möglich');
      }
    );
  }

  public downloadBillPdf(download: boolean, blob: Blob) {
    if (download) {
      const downloadURL = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = downloadURL;
      link.download =
        'Inventur vom ' + new Date().toLocaleDateString('de-DE') + '.pdf';
      link.click();
    } else {
      this.messageService.showToast('Inventur wurde erfolgreich erstellt.');
    }
  }

  public openDialog() {
    /*
     * const dial: MatDialogRef<CreateOrderDialogComponent> = this.dialog.open(
     *   CreateOrderDialogComponent,
     *   {
     *     data: { inventory: true },
     *   }
     * );
     */

    /*
     * dial.afterClosed().subscribe(data => {
     *   console.log('closed data', data);
     *   if (!data.cancel) {
     *     console.log('closed data');
     *     this.receiveNewData();
     *   }
     * });
     * this.rotuer.navigate(['/expirationcleanout-newcleanout']);
     */
    this.router.navigate(['home/expirationcleanout-newcleanout']);
  }

  public deleteHandout(element: Handout) {
    const dial = this.messageService.showAlert({
      title: 'Ausbuchung Rückgängig machen',
      message:
        'Dies macht die Ausbuchung rückgängig und fügt die Ausbuchung wiede dem Bestand zu',
      buttons: [
        { name: 'Abbrechen', value: 0, raised: true },
        { name: 'Fortfahren', value: 1 },
      ],
    });

    dial.subscribe(res => {
      if (res.payload?.value === 1) {
        this.network.deleteHandout(element.handoutid).subscribe(res => {
          this.messageService.showToast(
            'Ausbuchung erfolgreich rückgängig gemacht'
          );
          this.receiveNewData();
        });
      }
    });
  }

  private receiveNewData() {
    this.network.getAllExpirationCleanups().subscribe(allitems => {
      if (allitems) {
        this.allItems = allitems;
      }
    });
  }

  public showDetails(element: ExpirationCleanout) {
    // this.rotuer.navigate(['expirationcleanout/details', element.handoutid]);
    this.router.navigate([
      'home/expirationcleanout/details',
      element.handoutid,
    ]);
  }
}
