import { Component, Inject, ChangeDetectionStrategy } from '@angular/core';
import { MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';
import { MatTableDataSource } from '@angular/material/table';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  Item,
  ItemBackend,
  NetworkService,
} from 'src/app/services/network-service/network.service';
import { t } from 'src/app/i18n/i18n';

@Component({
  // eslint-disable-next-line @angular-eslint/component-selector
  selector: 'add-items-to-order-dialog',
  templateUrl: './add-items-to-order-dialog.component.html',
  styleUrls: ['./add-items-to-order-dialog.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class AddItemToOrderComponent {
  public allItems: Item[] = [];
  public comment = '';
  public usage = '';
  public dataSource = new MatTableDataSource<Item>(this.allItems);
  public displayedColumns: string[] = ['name', 'size', 'amount'];

  constructor(
    public dialogRef: MatDialogRef<AddItemToOrderComponent>,
    private network: NetworkService,
    private messageService: MessageService,
    private auth: AuthService,
    private message: MessageService,
    @Inject(MAT_DIALOG_DATA)
    public data: { existingItems: Item[]; orderid: number }
  ) {
    this.getAllItems();
  }

  public cancel() {
    this.dialogRef.close({ cancelled: true });
  }

  private getAllItems() {
    this.network.getAllItems().subscribe(allitems => {
      this.allItems = allitems.filter(item => item.isavailablefororder);

      //compare with this.data.existingItems
      this.allItems = this.allItems.filter(item => {
        for (let i = 0; i < this.data.existingItems.length; i++) {
          if (item.itemid == this.data.existingItems[i].itemid) {
            return false;
          }
        }
        return true;
      });

      this.dataSource = new MatTableDataSource<Item>(this.allItems);
      for (const item of this.allItems) {
        item.wantedamount = 0;
      }
    });
  }

  public commitItemsToOrder() {
    const filtereditems = this.allItems.filter(a => a.wantedamount > 0);
    const reduceditems = [];

    for (const item of filtereditems) {
      reduceditems.push({
        amount: item.wantedamount,
        itemid: item.itemid,
        orderid: this.data.orderid,
      });
    }
    this.network.addItemsToOrder(this.data.orderid, reduceditems).subscribe(
      res => {
        this.dialogRef.close({ cancelled: false });
      },
      err => {
        if (err.error === 'order_closed') {
          this.messageService.showAlert({
            message: t('addItems.closedMessage'),
            title: t('addItems.closedTitle'),
            buttons: [{ name: t('common.ok'), value: 0 }],
          });
        } else {
          this.messageService.showToast(
            t('common.somethingWrong', { error: err.error })
          );
        }
      }
    );
  }



  public applyFilter(event: any) {
    const filterValue = (event.target as HTMLInputElement).value;

    this.dataSource.filter = filterValue.trim().toLowerCase();
  }
}
