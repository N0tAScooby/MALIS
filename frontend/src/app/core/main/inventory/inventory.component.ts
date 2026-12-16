import {
  Component,
  inject,
  ChangeDetectionStrategy,
} from '@angular/core';
import {
  Item,
  NetworkService,
} from 'src/app/services/network-service/network.service';
import { MatDialog, MatDialogRef } from '@angular/material/dialog';
import { MalisDialogService } from 'src/app/shared/malis-dialog.service';
import { CreateItemDialogComponent } from '../../dialogs/create-item-dialog/create-item-dialog.component';
import { MessageService } from 'src/app/services/message-service/message.service';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import {
  MalisCellEvent,
  MalisTableColumn,
} from 'src/app/shared/malis-table/malis-table.component';
import { t } from 'src/app/i18n/i18n';

@Component({
  selector: 'app-inventory',
  templateUrl: './inventory.component.html',
  styleUrls: ['./inventory.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class InventoryComponent {
  public allItems: Item[] = [];

  private isAdmin = false;
  private isClothesMaster = false;

  /** Spalten der Bestandstabelle — Sonderzellen (Bestand, Warnicon, Preise)
   *  kommen über [malisCell]-Templates im HTML. */
  public tableColumns: MalisTableColumn[] = [
    { key: 'manufacturerId', label: t('item.number'), get: (i: Item) => i.manufacturer_id },
    { key: 'name', label: t('common.name') },
    { key: 'deliverer', label: t('item.supplier') },
    { key: 'unitsize', label: t('common.size') },
    { key: 'isavailablefororder', label: t('item.orderable'), type: 'toggle' },
    { key: 'amount', label: t('inventory.stock'), type: 'template' },
    { key: 'warnLowAmount', label: t('inventory.minimumStock'), type: 'template', align: 'center' },
    { key: 'price', label: t('inventory.price'), type: 'template', align: 'right' },
    { key: 'priceChecked', label: t('inventory.priceChecked'), type: 'template' },
    {
      key: 'delete',
      label: t('common.delete'),
      type: 'actions',
      actions: [{ action: 'delete', icon: 'delete', label: t('common.delete') }],
    },
  ];

  /** Icon aller Mobilkarten (Alt-Look: Koffer-Icon links). */
  public cardIcon = (_row: Item) => 'inventory_2';

  private readonly dialogs = inject(MalisDialogService);

  constructor(
    private network: NetworkService,
    private dialog: MatDialog,
    private messageService: MessageService,
    private auth: AuthService
  ) {
    this.receiveNewData();
  }

  public openDialog(editing?: boolean, item?: Item, changeAmount?: boolean) {
    const dial = this.dialogs.open<CreateItemDialogComponent, { item: Item; changed?: boolean }>(
      CreateItemDialogComponent,
      editing && item
        ? { item: item, editing: editing, changeAmount: changeAmount }
        : { item: null, editing: false },
    );
    dial.subscribe(data => {
      if (!data.cancelled) {
        const item = data.payload?.item as Item;
        if (editing) {
          // add editing route
          if (data.payload?.changed) {
            this.network
              .updateItem({
                itemid: item.itemid,
                manufacturer_id: item.manufacturer_id,
                deliverer: item.deliverer,
                amount: item.amount,
                isavailablefororder: item.isavailablefororder,
                name: item.name,
                unitsize: item.unitsize,
                wantedamount: item.wantedamount,
                keywords: item.keywords,
                category: 0, //not needed
              })
              .subscribe(
                changed => {
                  this.messageService.showToast(
                    t('inventory.updated', {
                      name: item.name + ' ' + item.unitsize,
                    })
                  );
                },
                err => {
                  this.messageService.showToast(
                    t('inventory.updateFailed')
                  );
                }
              );
          }
        } else {
          if (this.isAdmin) {
            item.category = 1;
          } else if (this.isClothesMaster) {
            item.category = 2;
          }
          this.network
            .createitem(
              item.manufacturer_id,
              item.deliverer,
              item.name,
              item.amount,
              item.unitsize,
              item.wantedamount,
              item.keywords,
              item.category
            )
            .subscribe(
              res => {
                this.receiveNewData();
              },
              err => {
                if (err.error === 'item_exists') {
                  this.messageService.showAlert({
                    message: t('inventory.existsMessage'),
                    title: t('inventory.existsTitle'),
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
      } else {
        this.receiveNewData();
      }
    });
  }

  private receiveNewData() {
    this.network.getAllItems().subscribe(allitems => {
      this.allItems = allitems;

      // filter by user role clothes or admin
      const { role } = this.auth.getUserInfo();
      if (this.auth.getAdminRoles().includes(role)) {
        this.allItems = this.allItems.filter(item => item.category === 1);
        this.isAdmin = true;
      } else if (this.auth.getClothesMasterRoles().includes(role)) {
        this.allItems = this.allItems.filter(item => item.category === 2);
        this.isClothesMaster = true;
      }
    });
  }

  /** Zell-Aktionen aus malis-table: Bestellbar-Toggle, Löschen, "Neuen Eintrag". */
  public onCellAction(ev: MalisCellEvent) {
    if (ev.action === 'create') {
      this.openDialog();
      return;
    }
    if (ev.action === 'delete') {
      this.deleteItem(ev.row);
      return;
    }
    if (ev.action === 'toggle:isavailablefororder') {
      // erst die Anfrage (liest den alten Wert), dann das lokale Feld drehen
      this.updateAvailability(ev.row);
      ev.row.isavailablefororder = ev.value as boolean;
    }
  }

  public editItem(element: Item) {
    this.openDialog(true, element);
  }

  public changeAmount(element: Item) {
    this.openDialog(true, element, true);
  }

  public updateAvailability(element: Item) {
    this.network
      .updateItemAvailability(element.itemid, !element.isavailablefororder)
      .subscribe(res => {
        let str = '';
        if (element.isavailablefororder) {
          str =
            t('inventory.orderableAgain', {
            name: element.name + ' ' + element.unitsize,
          });
        } else {
          str =
            t('inventory.notOrderable', {
            name: element.name + ' ' + element.unitsize,
          });
        }
        this.messageService.showToast(str);
      });
  }

  public deleteItem(element: Item) {
    const dial = this.messageService.showAlert({
      title: t('common.entryDelete'),
      message:
        t('inventory.confirmDelete', {
          name: element.name + ' ' + element.unitsize,
        }),
      buttons: [
        { name: t('common.cancel'), value: 0, raised: true },
        { name: t('common.delete'), value: 1 },
      ],
    });

    dial.subscribe(res => {
      if (res.payload?.value === 1) {
        this.network.deleteItem(element.itemid).subscribe(res => {
          this.messageService.showToast(
            t('inventory.deleted', {
              name: element.name + ' ' + element.unitsize,
            })
          );
          this.receiveNewData();
        });
      }
    });
  }
}
