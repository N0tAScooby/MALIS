/* eslint-disable max-lines */
import {
  Component,
  OnInit,
  ChangeDetectionStrategy,
  inject,
} from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { DataService } from 'src/app/services/data-service/data.service';
import { HandoutService } from 'src/app/services/handout-service/handout.service';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  BurdenAccount,
  HandedoutItems,
  ItemBackend,
  ItemDetails,
  NetworkService,
} from 'src/app/services/network-service/network.service';
import { Order } from '../orders/orders.component';
import {
  debounceTime,
  distinctUntilChanged,
  last,
  Subject,
  Subscription,
} from 'rxjs';
import { AddItemToOrderComponent } from '../../dialogs/add-items-to-order-dialog/add-items-to-order-dialog.component';
import { MatDialog } from '@angular/material/dialog';
import { FormControl } from '@angular/forms';
import { MalisDialogService } from 'src/app/shared/malis-dialog.service';
import { t } from 'src/app/i18n/i18n';

@Component({
  selector: 'app-order-details',
  templateUrl: './order-details.component.html',
  styleUrls: ['./order-details.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class OrderDetailsComponent implements OnInit {
  public order: Order;
  public orderDetails: ItemDetails[] = [];
  public comment = '';
  public handedoutItems: HandedoutItems[] = [];
  public groupedHandouts: GroupedHandouts[];
  public editing: boolean = false;

  public customer_firstname = '';
  public customer_lastname = '';
  public customer_organisation = '';
  public customer_email = '';

  public selectedBurdenAccount: BurdenAccount = {} as BurdenAccount;

  userQuestionUpdate = new Subject<string>();

  private readonly dialogs = inject(MalisDialogService);

  constructor(
    private dialog: MatDialog,
    private route: ActivatedRoute,
    private network: NetworkService,
    private data: DataService,
    private messageService: MessageService,
    private auth: AuthService,
    private handout: HandoutService
  ) {}

  ngOnInit() {
    this.route.paramMap.subscribe(params => {
      const orderid = params.get('order');
      if (orderid) {
        this.data
          .ensureOrder(Number.parseInt(orderid), this.auth.getOrderQuery())
          .then(order => {
            if (order) {
              this.order = order;
              this.customer_firstname = order.firstname;
              this.customer_lastname = order.lastname;
              this.customer_organisation = order.organisation;
            }
            if (!order) {
              this.messageService.showToast(t('orderDetails.notFound'));
              return;
            }
            this.getOrderDetails(orderid);
          });
      }
    });

    this.userQuestionUpdate
      .pipe(debounceTime(2000), distinctUntilChanged())
      .subscribe(value => {
        this.updateAllPrices();
      });
  }

  ngOnDestroy(): void {
    this.userQuestionUpdate.unsubscribe();
  }

  public deleteHandout(handoutid: number) {
    this.network.deleteHandout(handoutid).subscribe(
      res => {
        this.messageService.showToast(t('orderDetails.handoutDeleted'));
        this.getOrderDetails(this.order.orderid.toString());
      },
      err => {
        this.messageService.showToast('err.error');
      }
    );
  }

  private findBurdenAccountByID() {
    this.network.getBurdenAccounts().subscribe(burdenAccounts => {
      this.selectedBurdenAccount = burdenAccounts.filter(
        b => b.burden_account_id === this.order.burden_account_id
      )[0] as BurdenAccount;
    });
  }
  private getOrderDetails(orderid: string) {
    this.handedoutItems = [];
    this.network.getAllPurchasedItem(orderid).subscribe(
      res => {
        this.orderDetails = res ?? [];
        // Pre-fill the last known price for bulk confirming. Nothing is saved until
        // "Alle Preise anpassen"; clear an input to skip that item.
        for (const item of this.orderDetails) {
          if (item.price == null) {
            item.price = item.last_price ?? null;
          }
        }
      },
      err => {
      },
      () => {
        this.network.getHandoutSummary(orderid).subscribe(hanoutsummars => {
          if (hanoutsummars) {
            this.groupHandedItems(hanoutsummars);
            this.calcUnhand(hanoutsummars);
          } else {
            this.groupedHandouts = [];
            this.calcUnhand([]);
          }
        });

        this.network.getOrderUsage(this.order.orderid).subscribe(
          res => {
            this.order.usage = res;
          },
          err => {
            this.messageService.showToast('err.error');
          }
        );
        if (this.order.burden_account_id) {
          this.findBurdenAccountByID();
        }
      }
    );
  }

  private groupHandedItems(hanoutsummary: HandedoutItems[]) {
    this.groupedHandouts = [];
    for (const item of hanoutsummary) {
      const group = this.groupedHandouts.find(a => a.date === item.handoutdate);
      if (group) {
        group.items.push(item);
      } else {
        this.groupedHandouts.push({
          handoutid: item.handoutid,
          date: item.handoutdate,
          items: [item],
        });
      }
    }
    this.groupedHandouts = this.groupedHandouts.sort(
      (objA, objB) => Number(new Date(objB.date)) - Number(new Date(objA.date))
    );
  }

  // Summiert die bisherigen Ausgaben je Artikel direkt in orderDetails, damit
  // Ausgabe und Preis in einer gemeinsamen Tabellenzeile stehen können.
  private calcUnhand(hanoutsummary: HandedoutItems[]) {
    for (const item of this.orderDetails) {
      item.handedoutamount = 0;
      item.handedAmount = 0;
    }
    for (const handout of hanoutsummary ?? []) {
      const item = this.orderDetails.find(a => a.itemid === handout.itemid);
      if (item) {
        item.handedoutamount = (item.handedoutamount ?? 0) + handout.handedoutamount;
      }
    }
  }

  /** Noch nicht ausgegebene Menge eines Artikels. */
  public openAmount(item: ItemDetails): number {
    return Math.max(0, item.amount - (item.handedoutamount ?? 0));
  }

  /** Mehr ausgeben als laut Lager vorhanden ist erlaubt (der Lagerstand ist
   *  oft ungenau), wird aber als Hinweis angezeigt. */
  public exceedsStock(item: ItemDetails): boolean {
    return (item.handedAmount || 0) > (item.amountinstorage ?? 0);
  }

  public lineTotal(item: ItemDetails): number {
    return item.price ? item.amount * Number(item.price) : 0;
  }

  public get issueTotal(): number {
    return this.orderDetails.reduce((sum, i) => sum + (i.handedAmount || 0), 0);
  }

  public get orderTotal(): number {
    return this.orderDetails.reduce((sum, i) => sum + this.lineTotal(i), 0);
  }

  public get openTotal(): number {
    return this.orderDetails.reduce((sum, i) => sum + this.openAmount(i), 0);
  }

  public get hasMissingPrices(): boolean {
    return this.orderDetails.some(i => !i.price);
  }

  public saveOrderStatus() {
    this.createNewHandout();
  }

  public saveUsage(usage: string) {
    this.network
      .updateOrderUsage(this.order.orderid, this.order.usage)
      .subscribe(
        res => {
          this.messageService.showToast(t('orderDetails.usageSaved'));
        },
        err => {
          this.messageService.showToast('err.error');
        }
      );
    this.getOrderDetails(this.order.orderid.toString());
  }

  private createNewHandout() {
    // console.log(this.orderDetails);
    const items: ItemBackend[] = [];
    for (const item of this.orderDetails) {
      if (item.handedAmount) {
        items.push({ amount: item.handedAmount, itemid: item.itemid });
      }
    }
    if (items.length === 0) {
      this.messageService.showToast(t('orderDetails.chooseAmount'));
      return;
    }
    this.handout.bookHandout(
      {
        comment: this.comment,
        customerid: this.auth.getUserInfo().profileid,
        expirationcleanup: false,
        items: items,
        orderid: this.order.orderid,
      },
      () => {
        this.getOrderDetails(this.order.orderid.toString());
      }
    );
  }

  public updateAllPrices() {
    for (const item of this.orderDetails) {
      if (item.price) {
        const truncatedPrice = Number(item.price).toFixed(2); // Truncate to two decimal places
        this.updatePrice(item.itemid, Number(truncatedPrice));
      }
    }
  }

  public updatePrice(itemid: number, price: number) {
    // console.log('item', item);
    this.network
      .updatePrice(itemid, this.order.orderid, price)
      .subscribe(res => {
        this.messageService.showToast(t('orderDetails.priceSaved'));
      });
  }

  // A price check older than ~90 days is flagged as stale so the admin notices
  // it may no longer be valid and re-verifies with the seller.
  public isPriceStale(priceUpdatedAt: string): boolean {
    const checked = new Date(priceUpdatedAt).getTime();
    if (Number.isNaN(checked)) {
      return false;
    }
    const ninetyDaysMs = 90 * 24 * 60 * 60 * 1000;
    return Date.now() - checked > ninetyDaysMs;
  }

  public openDialog() {
    const dial = this.dialogs.open(
      AddItemToOrderComponent,
      { existingItems: this.orderDetails, orderid: this.order.orderid },
      { panelClass: 'userOrder' }
    );

    dial.subscribe(data => {
      if (!data.cancelled) {
        this.getOrderDetails(this.order.orderid.toString());
      }
    });
  }

  public createPickListPDF() {
    this.network.getPickListPDF(this.order.orderid).subscribe(
      res => {
        this.data.downloadPickListPdf(this.order.date, res);
      },
      err => {
        this.messageService.showToast(
          t('orderDetails.pickListFailed')
        );
      }
    );
  }

  public createBillingPDF(
    orderid: number,
    firstname: string,
    lastname: string,
    organisation: string,
    download: boolean
  ) {
    this.network
      .createBillingPDF(orderid, firstname, lastname, organisation)
      .subscribe(
        res => {
          this.data.downloadBillPdf(this.order.date, download, res);
          this.closeOrder();
        },
        async err => {
          const errMsg = await err.error.text(); // wtf javascript!?
          if (errMsg === 'invalid_mail') {
            this.messageService.showToast(
              t('orderDetails.invalidMail')
            );
          } else if (errMsg === 'order_unfulfilled') {
            this.messageService.showToast(
              t('orderDetails.unfulfilled')
            );
          } else if (errMsg === 'items_missing_price') {
            this.messageService.showToast(
              t('orderDetails.missingPrices')
            );
          } else {
            this.messageService.showToast(
              t('orderDetails.invoiceFailed', { error: errMsg })
            );
          }
        }
      );
  }

  private closeOrder() {
    this.order.isclosed = true;
    this.data.setOrderState(this.order.orderid, true);
  }

  public mailBillingPDF(
    orderid: number,
    firstname: string,
    lastname: string,
    organisation: string,
    email: string
  ) {
    if (email.length === 0) {
      this.messageService.showToast(t('orderDetails.enterMail'));
      return;
    }
    this.network
      .mailBillingPDF(orderid, firstname, lastname, organisation, email)
      .subscribe(
        res => {
          this.messageService.showToast(
            t('orderDetails.invoiceSent', { email })
          );
          this.closeOrder();
        },
        async err => {
          const errMsg = await err.error.text(); // wtf javascript!?
          if (errMsg === 'invalid_mail') {
            this.messageService.showToast(
              t('orderDetails.invalidMail')
            );
          } else if (errMsg === 'order_unfulfilled') {
            this.messageService.showToast(
              t('orderDetails.unfulfilled')
            );
          } else if (errMsg === 'items_missing_price') {
            this.messageService.showToast(
              t('orderDetails.missingPrices')
            );
          } else {
            this.messageService.showToast(
              t('orderDetails.invoiceFailed', { error: errMsg })
            );
          }
        }
      );
  }

  public openOrderStatus(id: number) {
    this.network.openOrderStatus(id).subscribe(res => {
      this.order.isclosed = false;
      this.data.setOrderState(this.order.orderid, false);
      this.messageService.showToast(t('orderDetails.reopened'));
    });
  }

  public closeOrderStatus(id: number) {
    this.network.closeOrderStatus(id).subscribe(res => {
      this.order.isclosed = true;
      this.data.setOrderState(this.order.orderid, true);
      this.messageService.showToast(t('orderDetails.closedToast'));
    });
  }

  public editOrder() {
    if (this.order.isclosed) {
      this.messageService.showAlert({
        title: t('orderDetails.closedTitle'),
        message:
          t('orderDetails.closedEditMessage'),
        buttons: [{ name: t('common.ok'), value: 0, raised: true }],
      });
    } else {
      this.editing = true;
    }
  }

  public changeAmount(item: ItemDetails) {
    this.network
      .updateOrderedAmount(item.amount, this.order.orderid, item.itemid)
      .subscribe(
        res => {
          this.messageService.showToast(
            t('orderDetails.amountSaved', { amount: item.amount })
          );
        },
        err => {
          if (err.error == 'order_closed') {
            // this.messageService.showToast('Bestellung ist geschlossen! ')
            this.messageService.showAlert({
              title: t('orderDetails.closedAmountTitle'),
              message:
                t('orderDetails.closedAmountMessage'),
              buttons: [{ name: t('common.ok'), raised: true, value: 0 }],
            });
          } else {
            this.messageService.showToast(
              t('orderDetails.amountFailed')
            );
          }
        }
      );
  }

  public endEditing() {
    this.editing = false;
  }

  public deleteItem(item: ItemDetails) {
    this.network.deleteItemFromOrder(this.order.orderid, item.itemid).subscribe(
      res => {
        const idx = this.orderDetails.findIndex(a => a == item);
        if (idx != -1) {
          this.orderDetails.splice(idx, 1);
          this.messageService.showToast(t('orderDetails.itemDeleted', { name: item.name }));
        }
      },
      err => {
        if (err.error == 'cant_delete') {
          this.messageService.showToast(
            t('orderDetails.cantDelete')
          );
        }
      }
    );
  }
}

export type GroupedHandouts = {
  handoutid: number;
  date: string;
  items: HandedoutItems[];
};
