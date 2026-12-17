import {
  Component,
  OnInit,
  ChangeDetectionStrategy,
} from '@angular/core';
import { MatDialog } from '@angular/material/dialog';
import { MalisTableColumn } from 'src/app/shared/malis-table/malis-table.component';
import { NetworkService } from 'src/app/services/network-service/network.service';
import { CreateOrderDialogComponent } from '../../dialogs/create-order-dialog/create-order-dialog.component';
import { Router } from '@angular/router';
import { DataService } from 'src/app/services/data-service/data.service';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { MessageService } from 'src/app/services/message-service/message.service';
import { BrandingService } from 'src/app/services/branding-service/branding.service';
import { t } from 'src/app/i18n/i18n';

@Component({
  selector: 'app-orders',
  templateUrl: './orders.component.html',
  styleUrls: ['./orders.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class OrdersComponent implements OnInit {
  public allPurchases: Order[] = [];
  private orginalPurchases: Order[];
  public orderStatus: 'open' | 'closed' | 'all' = 'open';
  public tableColumns: MalisTableColumn[] = [];

  constructor(
    private dialog: MatDialog,
    private network: NetworkService,
    private router: Router,
    private data: DataService,
    private auth: AuthService,
    private message: MessageService,
    public branding: BrandingService
  ) {
    this.reloadData();
  }

  ngOnInit() {
    this.buildColumns();
    if (this.auth.getAdminStatus() || this.auth.getClothesMasterStatus()) {
      this.orderStatus = 'open';
    } else {
      this.orderStatus = 'all';
    }
    const admin = this.auth.getAdminStatus();
  }

  /** Rollenabhängige Spalten: Admins/Orders-Master sehen zusätzlich die Organisation. */
  private buildColumns() {
    const isAdmin =
      this.auth.getAdminStatus() || this.auth.getClothesMasterStatus();
    const cols: MalisTableColumn[] = [
      {
        key: 'category',
        label: t('orders.category'),
        type: 'img',
        width: '60px',
        get: (o: Order) =>
          o.category === 2
            ? 'branding/category2.svg'
            : 'branding/category1.svg',
      },
      { key: 'date', label: t('common.date'), type: 'date' },
      { key: 'usage', label: t('orders.purpose'), width: '38%' },
      {
        key: 'name',
        label: t('common.name'),
        get: (o: Order) => `${o.firstname}, ${o.lastname}`,
      },
    ];
    if (isAdmin) {
      cols.push({ key: 'organisation', label: t('common.organisation') });
    }
    cols.push({
      key: 'progressStatus',
      label: t('common.status'),
      type: 'badge',
      badgeState: (o: Order) => (o.isclosed ? 'closed' : 'open'),
    });
    this.tableColumns = cols;
  }

  public openMedicalDialog() {
    this.router.navigate(['home/orders/new-order']);
  }

  public openClothesDialog() {
    this.router.navigate(['home/orders/new-clothes-order']);
  }

  private reloadData() {
    this.network
      .getAllUserPurchases({
        admin: this.auth.getAdminStatus() || this.auth.getClothesMasterStatus(),
        userid: this.auth.getUserInfo().profileid.toString(),
      })
      .subscribe(
        res => {
          this.orginalPurchases = JSON.parse(JSON.stringify(res));
          this.allPurchases = res;

          for (const item of this.allPurchases) {
            item.fullname = item.firstname + ' ' + item.lastname;
          }
          this.filterOrders();
          this.data.setOrders(res);
        },
        () => {}
      );
  }

  public openOrder(element: Order) {
    if (this.auth.getAdminStatus() || this.auth.getClothesMasterStatus()) {
      this.router.navigate(['/home/orders/details', element.orderid]);
    } else {
      this.router.navigate(['/home/orders/user-details', element.orderid]);
    }
  }

  public filterOrders() {
    if (this.orderStatus === 'all') {
      this.allPurchases = this.orginalPurchases;
    } else if (this.orderStatus === 'closed') {
      this.allPurchases = this.orginalPurchases.filter(
        order => order.isclosed === true
      );
    } else if (this.orderStatus === 'open') {
      this.allPurchases = this.orginalPurchases.filter(
        order => order.isclosed === false
      );
    }

    // filter by user role clothes or admin and include own orders
    const { role, firstname, lastname } = this.auth.getUserInfo();
    if (this.auth.getAdminRoles().includes(role)) {
      this.allPurchases = this.allPurchases.filter(
        order =>
          order.category === 1 ||
          (order.firstname === firstname && order.lastname === lastname)
      );
    } else if (this.auth.getClothesMasterRoles().includes(role)) {
      this.allPurchases = this.allPurchases.filter(
        order =>
          order.category === 2 ||
          (order.firstname === firstname && order.lastname === lastname)
      );
    }

    for (let i = 0; i < this.allPurchases.length; i++) {
      const order = this.allPurchases[i];
      if (order.category === 1) {
        order.plainTextCategory = this.branding.config.categories[0].shortName;
      } else if (order.category === 2) {
        order.plainTextCategory = this.branding.config.categories[1].shortName;
      }
    }

    return this.orginalPurchases;
  }
}

export type Order = {
  comment: string;
  usage: string;
  date: string;
  firstname: string;
  isclosed: boolean;
  lastname: string;
  orderid: number;
  organisation: string;
  userid: number;
  fullname: string;
  burden_account_id: number | null;
  category: number;
  plainTextCategory: string;
};
