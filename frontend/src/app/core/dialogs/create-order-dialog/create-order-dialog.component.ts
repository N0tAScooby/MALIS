import { Component, Inject, ChangeDetectionStrategy } from '@angular/core';
import { MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';
import { MatTableDataSource } from '@angular/material/table';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { HandoutService } from 'src/app/services/handout-service/handout.service';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  Item,
  ItemBackend,
  NetworkService,
} from 'src/app/services/network-service/network.service';

@Component({
  selector: 'app-create-order-dialog',
  templateUrl: './create-order-dialog.component.html',
  styleUrls: ['./create-order-dialog.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class CreateOrderDialogComponent {
  public allItems: Item[] = [];
  public comment = '';
  public usage = '';
  public dataSource = new MatTableDataSource<Item>(this.allItems);
  public displayedColumns: string[] = ['name', 'size', 'amount'];

  constructor(
    public dialogRef: MatDialogRef<CreateOrderDialogComponent>,
    private network: NetworkService,
    private messageService: MessageService,
    private auth: AuthService,
    private message: MessageService,
    private handout: HandoutService,
    @Inject(MAT_DIALOG_DATA) public data: { inventory: boolean }
  ) {
    this.getAllItems();
  }

  public cancel() {
    this.dialogRef.close({ cancelled: true });
  }

  private getAllItems() {
    this.network.getAllItems().subscribe(allitems => {
      this.allItems = allitems.filter(item => item.isavailablefororder);
      this.dataSource = new MatTableDataSource<Item>(this.allItems);
      for (const item of this.allItems) {
        item.wantedamount = 0;
      }
    });
  }

  public createOrder() {
    const filtereditems = this.allItems.filter(a => a.wantedamount > 0);
    const reduceditems = [];

    if (this.data.inventory) {
      for (const item of filtereditems) {
        reduceditems.push({
          amount: item.wantedamount,
          itemid: item.itemid,
          category: item.category,
        });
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
          this.dialogRef.close({ cancelled: false });
        }
      );
    } else {
      for (const item of filtereditems) {
        reduceditems.push({
          amount: item.wantedamount,
          id: item.itemid,
          category: item.category,
        });
      }
      this.network
        .createOrder(
          this.comment,
          this.usage,
          reduceditems,
          1,
          1 // category
        )
        .subscribe(
          res => {
            this.dialogRef.close({ cancelled: false });
          },
          err => {
            if (err.error == 'no_items_in_order') {
              this.message.showToast(
                'Die Bestellung hat keine Einträge und wurde nicht erstellt.'
              );
            } else if (err.error == 'item_not_for_order') {
              this.message.showToast(
                'Die Bestellung enthält Einträge, welche nicht bestellt werden können.'
              );
            }
          }
        );
    }
  }



  public applyFilter(event: any) {
    const filterValue = (event.target as HTMLInputElement).value;
    this.dataSource.filter = filterValue.trim().toLowerCase();
  }
}
