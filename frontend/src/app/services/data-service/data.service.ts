import { Injectable } from '@angular/core';
import { Order } from 'src/app/core/main/orders/orders.component';
import { firstValueFrom } from 'rxjs';
import { MessageService } from '../message-service/message.service';
import { NetworkService } from '../network-service/network.service';

@Injectable({
  providedIn: 'root',
})
export class DataService {
  constructor(
    private message: MessageService,
    private network: NetworkService
  ) {}

  /**
   * Zuletzt geladene Bestellliste — nur im Speicher (enthält Namen/
   * Organisationen der Besteller, daher kein localStorage).
   */
  private orders: Order[] | null = null;

  /** Arbeitsliste einer begonnenen Ausbuchung (nur im Speicher). */
  private expirationWorkingList: unknown[] | null = null;

  public getOrder(orderid: number) {
    return this.orders?.find(a => a.orderid === orderid);
  }

  public setOrders(orders: Order[]) {
    this.orders = orders;
  }

  public setOrderState(orderid: number, state: boolean) {
    const order = this.getOrder(orderid);
    if (order) {
      order.isclosed = state;
    }
  }

  public getOrders() {
    return this.orders;
  }

  /**
   * Bestellung aus dem Speicher oder — z. B. nach einem Reload der
   * Detailseite — frisch vom Backend geladen.
   */
  public async ensureOrder(
    orderid: number,
    query: { admin: boolean; userid?: string }
  ): Promise<Order | undefined> {
    const cached = this.getOrder(orderid);
    if (cached) {
      return cached;
    }
    try {
      const orders = await firstValueFrom(
        this.network.getAllUserPurchases(query)
      );
      this.setOrders(orders ?? []);
    } catch {
      return undefined;
    }
    return this.getOrder(orderid);
  }

  public getExpirationWorkingList<T>(): T[] | null {
    return this.expirationWorkingList as T[] | null;
  }

  public setExpirationWorkingList<T>(list: T[] | null) {
    this.expirationWorkingList = list;
  }

  /** Verwirft alle im Speicher gehaltenen Daten (Logout/Kontolöschung). */
  public clear() {
    this.orders = null;
    this.expirationWorkingList = null;
  }

  public downloadBillPdf(orderdate: string, download: boolean, blob: Blob) {
    if (download) {
      const downloadURL = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = downloadURL;
      link.download =
        'Rechnung für Bestellung vom ' +
        DataService.formatDate(new Date(orderdate)) +
        '.pdf';
      link.click();
    } else {
      this.message.showToast('Rechnung wurde erfolgreich erstellt.');
    }
  }

  public downloadPickListPdf(orderdate: string, blob: Blob) {
    const downloadURL = window.URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = downloadURL;
    link.download =
      'Sammelliste für Bestellung vom ' +
      DataService.formatDate(new Date(orderdate)) +
      '.pdf';
    link.click();
  }

  static formatDate(inputDate: any) {
    let date = inputDate.getDate();
    let month = inputDate.getMonth() + 1;
    const year = inputDate.getFullYear();

    date = date.toString().padStart(2, '0');

    month = month.toString().padStart(2, '0');

    return `${date}/${month}/${year}`;
  }
}
