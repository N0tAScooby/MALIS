import {
  Component,
  Inject,
  OnInit,
  ChangeDetectionStrategy,
} from '@angular/core';
import { MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';
import {
  ItemBackend,
  ItemDetails,
  NetworkService,
} from 'src/app/services/network-service/network.service';
import { HandoutService } from 'src/app/services/handout-service/handout.service';
import { Order } from '../../main/orders/orders.component';

@Component({
  selector: 'app-edit-order-dialog',
  templateUrl: './edit-order-dialog.component.html',
  styleUrls: ['./edit-order-dialog.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class EditOrderDialogComponent implements OnInit {
  public purchasedItems: ItemDetails[] = [];
  public comment = '';

  constructor(
    @Inject(MAT_DIALOG_DATA) public data: { order: Order },
    private network: NetworkService,
    private dialogRef: MatDialogRef<EditOrderDialogComponent>,
    private handout: HandoutService
  ) {}

  ngOnInit(): void {
    this.network
      .getAllPurchasedItem(this.data.order.orderid.toString())
      .subscribe(res => {
        this.purchasedItems = res;
        for (const item of this.purchasedItems) {
          item.itemComplete = false;
          item.handedAmount = 0;
          // item.price = 0;
        }
      });
  }

  public cancel() {
    this.dialogRef.close({ cancelled: true });
  }

  public saveOrderStauts() {
    this.createNewHandout();
  }

  public toggleClicked(event: any, item: ItemDetails) {
    if (event.checked) {
      item.handedAmount = item.amount;
    } else {
      item.handedAmount = 0;
    }
    item.itemComplete = event.checked;
  }

  private createNewHandout() {
    const items: ItemBackend[] = [];
    for (const item of this.purchasedItems) {
      if (item.price) {
        items.push({
          amount: item.amount,
          itemid: item.itemid,
          price: item.price,
        });
      }
    }

    this.handout.bookHandout(
      {
        comment: this.comment,
        customerid: this.data.order.userid,
        expirationcleanup: false,
        items: items,
        orderid: this.data.order.orderid,
      },
      () => {
        this.dialogRef.close({ cancelled: true });
      }
    );
  }
}
