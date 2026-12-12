import {
  Component,
  Inject,
  ChangeDetectionStrategy,
  inject,
} from '@angular/core';
import {
  MatDialog,
  MatDialogRef,
  MAT_DIALOG_DATA,
} from '@angular/material/dialog';
import { Router } from '@angular/router';
import { MalisDialogService } from 'src/app/shared/malis-dialog.service';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { DataService } from 'src/app/services/data-service/data.service';
import { HandoutService } from 'src/app/services/handout-service/handout.service';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  Item,
  ItemBackend,
  ItemBooked,
  NetworkService,
} from 'src/app/services/network-service/network.service';
import { ExpirationDialogComponent } from '../../dialogs/expiration-dialog/expiration-dialog.component';

@Component({
  selector: 'app-create-order-dialog',
  templateUrl: './create-expiration-cleanout.html',
  styleUrls: ['./create-expiration-cleanout.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class CreateExpirationCleanoutComponent {
  public allItems: Item[] = [];
  public comment = '';
  public workingList: ItemBooked[] = [];

  private readonly dialogs = inject(MalisDialogService);

  constructor(
    private network: NetworkService,
    private messageService: MessageService,
    private auth: AuthService,
    private message: MessageService,
    private dialog: MatDialog,
    private router: Router,
    private handout: HandoutService,
    private data: DataService
  ) {
    /*
     * Arbeitsliste nur im Speicher (DataService) — übersteht Navigation
     * innerhalb der App, aber keinen Reload.
     */
    const saved = this.data.getExpirationWorkingList<ItemBooked>();
    if (saved) {
      this.workingList = saved;
      //@ts-ignore
      this.workingList.sort((a, b) => a.isBooked - b.isBooked);
    } else {
      this.getAllItems();
    }
  }

  public cancel() {
    const alert = this.messageService.showAlert({
      title: 'Ausbuchung abbrechen?',
      message: 'Willst du die Ausbuchung abbrechen?',
      buttons: [
        { name: 'Zurück zur Ausbuchung', value: 1, raised: true },
        { name: 'Ausbuchung abbrechen', value: 0 },
      ],
    });
    alert.subscribe(res => {
      if (res.payload?.value == 0) {
        this.data.setExpirationWorkingList(null);
        this.router.navigate(['home/expirationcleanout']);
      }
    });
  }

  private getAllItems() {
    this.network.getAllItems().subscribe(allitems => {
      this.allItems = allitems;
      for (const item of this.allItems) {
        item.wantedamount = 0;
      }
      // filter by user role clothes or admin
      const { role } = this.auth.getUserInfo();
      if (this.auth.getAdminRoles().includes(role)) {
        this.allItems = this.allItems.filter(item => item.category === 1);
      } else if (this.auth.getClothesMasterRoles().includes(role)) {
        this.allItems = this.allItems.filter(item => item.category === 2);
      }

      this.workingList = JSON.parse(JSON.stringify(this.allItems));
      for (const item of this.workingList) {
        item.isBooked = false;
      }
    });
  }

  private createHandout() {
    const reduceditems = [];

    for (const item of this.workingList) {
      if (item.isBooked) {
        reduceditems.push({
          amount: item.amount - item.wantedamount,
          itemid: item.itemid,
        });
      }
    }
    this.handout.bookHandout(
      {
        comment: this.comment,
        customerid: this.auth.getUserInfo().profileid,
        expirationcleanup: true,
        items: reduceditems as ItemBackend[],
        orderid: null,
      },
      () => {
        this.data.setExpirationWorkingList(null);
        this.router.navigate(['home/expirationcleanout']);
      },
      'Ausbuchung erfolgreich hinzugefügt.'
    );
  }

  /**
   * only if the user
   */
  public checkAllItemsSet() {
    const isBokked = this.workingList.find(a => !a.isBooked);
    if (isBokked) {
      const alert = this.messageService.showAlert({
        title: 'Ausbuchung ausführen',
        message:
          'Es wurde für mind. 1 Eintrag kein Bestand aktulasiert. Möchtest du die Ausbuchung trotzdem durchführen?',
        buttons: [
          { name: 'Abbrechen', value: 0, raised: true },
          { name: 'Ausbuchung durchführen', value: 1, raised: false },
        ],
      });
      alert.subscribe(res => {
        if (res.payload?.value == 1) {
          this.createHandout();
        }
      });
    } else {
      this.createHandout();
    }
  }

  public singleItemChanged(item: Item) {
    // open dialog
    const dial = this.dialogs.open<ExpirationDialogComponent, { item: Item }>(
      ExpirationDialogComponent, {
      data: { item: item },
    });
    dial.subscribe(res => {
      if (res.payload?.item) {
        const it = this.workingList.findIndex(a => a == res.payload?.item);
        if (it != -1) {
          this.workingList[it].isBooked = true;
          /*
           *  this.workingList.splice(it, 1);
           */

          //@ts-ignore
          this.workingList.sort((a, b) => a.isBooked - b.isBooked);

          this.saveWorkingListPermanent(this.workingList);
        }
      }
    });
  }

  public removeItemFromWorkingList(item: ItemBooked) {
    const idx = this.workingList.findIndex(a => a == item);
    // this.workingList.splice(idx, 1);
    this.workingList[idx].isBooked = false;
    //@ts-ignore
    this.workingList.sort((a, b) => a.isBooked - b.isBooked);
    this.saveWorkingListPermanent(this.workingList);
  }

  private saveWorkingListPermanent(list: ItemBooked[]) {
    this.data.setExpirationWorkingList(list);
  }
}
