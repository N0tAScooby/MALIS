import { Component, OnInit, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { DataService } from 'src/app/services/data-service/data.service';
import { HandoutService } from 'src/app/services/handout-service/handout.service';
import {
  ItemDetails,
  HandedoutItems,
  NetworkService,
  ItemBackend,
  BurdenAccount,
} from 'src/app/services/network-service/network.service';
import { Order } from '../../orders/orders.component';

@Component({
  selector: 'app-order-user-details',
  templateUrl: './order-user-details.component.html',
  styleUrls: ['./order-user-details.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class OrderUserDetailsComponent implements OnInit {
  public order: Order;
  public orderDetails: ItemDetails[];
  public displayUnhandedOutItems: ItemDetails[] = [];
  public comment = '';
  public handedoutItems: HandedoutItems[] = [];
  public groupedHandouts: GroupedHandouts[];
  public isAdmin = false;

  public customer_firstname = '';
  public customer_lastname = '';
  public customer_organisation = '';

  public selectedBurdenAccount: BurdenAccount = {} as BurdenAccount;

  constructor(
    private route: ActivatedRoute,
    private network: NetworkService,
    private data: DataService,
    private auth: AuthService,
    private handout: HandoutService
  ) {
    this.isAdmin = this.auth.getAdminStatus();
  }

  ngOnInit() {
    this.route.paramMap.subscribe(params => {
      const orderid = params.get('order');
      if (!orderid) {
        return;
      }
      // Bestellliste liegt nur im Speicher; nach einem Reload neu laden.
      this.data
        .ensureOrder(Number.parseInt(orderid), this.auth.getOrderQuery())
        .then(order => {
          if (order) {
            this.order = order;
            this.customer_firstname = order.firstname;
            this.customer_lastname = order.lastname;
            this.customer_organisation = order.organisation;
            if (order.burden_account_id) {
              this.findBurdenAccountByID();
            }
          }
          this.getOrderDetails(orderid);
        });
    });
  }

  private findBurdenAccountByID() {
    this.network.getBurdenAccounts().subscribe(burdenAccounts => {
      this.selectedBurdenAccount = burdenAccounts.find(
        b => b.burden_account_id === this.order.burden_account_id
      ) as BurdenAccount;
    });
  }

  private getOrderDetails(orderid: string) {
    this.handedoutItems = [];
    // this.displayHandedOutItems = [];
    this.displayUnhandedOutItems = [];
    this.network.getAllPurchasedItem(orderid).subscribe(
      res => {
        this.orderDetails = res;
      },
      () => {},
      () => {
        this.network.getHandoutSummary(orderid).subscribe(hanoutsummars => {
          const allHandouts: HandedoutItems[] = [];
          if (hanoutsummars) {
            for (const h of hanoutsummars) {
              const idx = allHandouts.find(
                a => a.itemid === h.itemid && a.handoutid == h.handoutid
              );
              if (idx) {
                idx.handedoutamount += h.handedoutamount;
              } else {
                allHandouts.push(h);
              }
            }
          }
          this.handedoutItems = allHandouts;
          this.groupHandedItems();
          this.calculateUnhandedOutItems();
        });
      }
    );
  }

  private groupHandedItems() {
    this.groupedHandouts = [];
    for (const item of this.handedoutItems) {
      const group = this.groupedHandouts.find(a => a.date === item.handoutdate);
      if (group) {
        group.items.push(item);
      } else {
        this.groupedHandouts.push({ date: item.handoutdate, items: [item] });
      }
    }
  }

  private calculateUnhandedOutItems() {
    if (this.handedoutItems) {
      const groupedItems: HandedoutItems[] = [];
      for (const h of this.handedoutItems) {
        const handed = groupedItems.find(a => a.itemid == h.itemid);
        if (handed) {
          handed.handedoutamount = handed.handedoutamount + h.handedoutamount;
        } else {
          groupedItems.push(h);
        }
      }

      for (const item of this.orderDetails) {
        const handedoutitem = groupedItems.find(a => a.itemid === item.itemid);
        if (handedoutitem) {
          const diff =
            handedoutitem.orderedamount - handedoutitem.handedoutamount;
          const changedAmount = item;
          changedAmount.amount = diff;
          if (diff > 0) {
            this.displayUnhandedOutItems.push(changedAmount);
          }
        } else {
          this.displayUnhandedOutItems.push(item);
        }
      }
    } else {
      this.displayUnhandedOutItems = this.orderDetails;
    }
    this.getInfoForEachItem();
  }

  private getInfoForEachItem() {
    for (const item of this.displayUnhandedOutItems) {
      this.network.getItem(item.itemid.toString()).subscribe(i => {
        item.unitsize = i.unitsize;
      });
    }
  }

  static toggleClicked(event: any, item: ItemDetails) {
    if (event.checked) {
      item.handedAmount = item.amount;
    } else {
      item.handedAmount = 0;
    }
    item.itemComplete = event.checked;
  }

  public saveOrderStauts() {
    this.createNewHandout();
  }

  private createNewHandout() {
    const items: ItemBackend[] = [];
    for (const item of this.orderDetails) {
      if (item.handedAmount) {
        if (item.price) {
          items.push({
            amount: item.handedAmount,
            itemid: item.itemid,
            price: item.price,
          });
        } else {
          items.push({ amount: item.handedAmount, itemid: item.itemid });
        }
      }
    }

    this.handout.bookHandout(
      {
        comment: this.comment,
        customerid: this.order.userid,
        expirationcleanup: false,
        items: items,
        orderid: this.order.orderid,
      },
      () => {
        this.getOrderDetails(this.order.orderid.toString());
      }
    );
  }

  public createBillingPDF(
    orderid: number,
    firstname: string,
    lastname: string,
    organisation: string
  ) {
    this.network
      .createBillingPDF(orderid, firstname, lastname, organisation)
      .subscribe(
        res => {
          this.data.downloadBillPdf(this.order.date, true, res);
        },
        () => {}
      );
  }
}

export type GroupedHandouts = {
  date: string;
  items: HandedoutItems[];
};
