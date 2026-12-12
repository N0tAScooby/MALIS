import { ViewportScroller } from '@angular/common';
import {
  Component,
  Inject,
  OnInit,
  ChangeDetectionStrategy,
} from '@angular/core';
import { MatDialog } from '@angular/material/dialog';
// import { MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';
import { MatTableDataSource } from '@angular/material/table';
import { Router } from '@angular/router';
import { Observable } from 'rxjs';
import { CreateOrderDialogComponent } from 'src/app/core/dialogs/create-order-dialog/create-order-dialog.component';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  BurdenAccount,
  Item,
  ItemBackend,
  NetworkService,
} from 'src/app/services/network-service/network.service';
import { BrandingService } from 'src/app/services/branding-service/branding.service';

@Component({
  selector: 'app-new-clothes-order',
  templateUrl: './new-clothes-order.component.html',
  styleUrls: ['./new-clothes-order.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class NewClothesOrderComponent implements OnInit {
  public allItems: Item[] = [];
  public comment = '';
  public usage = '';
  public selectedBurdenAccount: BurdenAccount = {} as BurdenAccount;
  public dataSource = new MatTableDataSource<Item>(this.allItems);
  public shoppingCart = new MatTableDataSource<Item>();
  public displayedColumns: string[] = ['name', 'size', 'amount'];
  public canLeave: boolean = false;
  public burdenAccounts: BurdenAccount[] = [];

  public data: { inventory: boolean } = { inventory: false };
  constructor(
    // public dialogRef: MatDialogRef<CreateOrderDialogComponent>,
    private network: NetworkService,
    private messageService: MessageService,
    private auth: AuthService,
    private message: MessageService,
    private router: Router,
    private dialog: MatDialog,
    public branding: BrandingService,
    private scroller: ViewportScroller // @Inject(MAT_DIALOG_DATA)
  ) {
    this.getAllItems();
    this.getBurdenAccounts();
  }

  ngOnInit(): void {
    // throw new Error('Method not implemented.');
  }

  public cancel() {
    // this.dialogRef.close({ cancel: true });
    this.clearStorage();
    this.router.navigate(['home/orders']);
  }
  private getBurdenAccounts() {
    this.network.getBurdenAccounts().subscribe(allBurdenAccounts => {
      this.burdenAccounts = allBurdenAccounts.filter(
        bAccount => !bAccount.isdeleted
      );
    });
  }
  private getAllItems() {
    this.network.getAllItems().subscribe(allitems => {
      this.allItems = allitems.filter(
        item => item.isavailablefororder && item.category === 2
      );
      this.dataSource = new MatTableDataSource<Item>(this.allItems);
      for (const item of this.allItems) {
        item.wantedamount = 0;
      }

      const sc = localStorage.getItem('shoppingcart');
      if (sc) {
        const items = JSON.parse(sc);
        for (const item of items) {
          const i = this.allItems.findIndex(a => a.itemid == item.itemid);
          if (i != -1) {
            this.allItems[i].wantedamount = item.wantedamount;
          }
        }
        this.shoppingCart = new MatTableDataSource<Item>(JSON.parse(sc));
        this.dataSource = new MatTableDataSource<Item>(this.allItems);
      }
    });
  }

  public createOrder() {
    const filtereditems = this.allItems.filter(a => a.wantedamount > 0);
    const reduceditems = [];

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
        this.selectedBurdenAccount.burden_account_id,
        2 // category
      )
      .subscribe(
        res => {
          // this.dialogRef.close({ cancel: false });
          this.router.navigate(['home/orders']);
          this.message.showToast(
            'Die Bestellung wurde erfolgreich aufgegeben.'
          );
          this.clearStorage();
          this.canLeave = true;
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

  public applyFilter(event: any) {
    const filterValue = (event.target as HTMLInputElement).value;
    this.dataSource.filter = filterValue.trim().toLowerCase();
  }

  public setShoppingCart() {
    const filtervalues = this.allItems.filter(a => a.wantedamount > 0);
    this.shoppingCart = new MatTableDataSource<Item>(filtervalues);
    localStorage.setItem('shoppingcart', JSON.stringify(filtervalues));
  }

  public checkEmptyShoppingCart() {
    const filtervalues = this.allItems.filter(a => a.wantedamount > 0);
    return filtervalues.length;
  }

  public clearStorage() {
    localStorage.removeItem('shoppingcart');
  }

  confirmDialog() {
    return new Promise<boolean>(resolve => {
      const dialogRef = this.messageService.showAlert({
        title: 'Bestellung abbrechen?',
        buttons: [
          { name: 'Nein', value: 1, raised: true },
          { name: 'Ja', value: 0, raised: false },
        ],
        message: 'Möchtest du die Bestellung abbrechen?',
      });
      dialogRef.subscribe(res => {
        if (res.payload?.value == 0) {
          resolve(true);
        }
        resolve(false);
      });
    });
  }

  public scrollToShoppingCart() {
    const sc = document.getElementById('sc');
    if (sc) {
      sc.scrollIntoView({
        behavior: 'smooth',
        block: 'start',
        inline: 'nearest',
      });
    }
  }
}
