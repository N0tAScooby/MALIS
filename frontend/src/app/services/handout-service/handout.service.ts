import { Injectable } from '@angular/core';
import {
  HandoutParams,
  NetworkService,
  NotEnoughItemsError,
} from '../network-service/network.service';
import { MessageService } from '../message-service/message.service';

// Books a handout and offers "Trotzdem buchen" (force=true) if stock is short.
// Not part of NetworkService to avoid an import cycle with MessageService.
@Injectable({
  providedIn: 'root',
})
export class HandoutService {
  constructor(
    private network: NetworkService,
    private message: MessageService
  ) {}

  public bookHandout(
    params: HandoutParams,
    onSuccess: () => void,
    successMessage?: string
  ): void {
    this.network.createHandout(params, false).subscribe(
      () => {
        this.message.showToast(successMessage ?? 'Artikel erfolgreich ausgegeben');
        onSuccess();
      },
      err => this.handleError(err, params, onSuccess, successMessage)
    );
  }

  private handleError(
    err: any,
    params: HandoutParams,
    onSuccess: () => void,
    successMessage?: string
  ): void {
    const body = err?.error as NotEnoughItemsError | undefined;
    if (body?.error === 'not_enough_items_in_storage' && body.shortages) {
      const list = body.shortages
        .map(s => `${s.name}: ${s.in_storage}/${s.requested} vorrätig`)
        .join('\n');
      const ref = this.message.showAlert({
        title: 'Nicht genug Artikel',
        message:
          'Folgende Artikel sind nicht ausreichend im Lager:\n' +
          list +
          '\n\nTrotzdem buchen? Die betroffenen Artikel werden im Bestand auf 0 gesetzt.',
        buttons: [
          { name: 'Abbrechen', value: 0 },
          { name: 'Trotzdem buchen', value: 1, raised: true },
        ],
      });
      ref.subscribe(res => {
        if (res.payload?.value === 1) {
          this.network.createHandout(params, true).subscribe(
            () => {
              this.message.showToast(
                successMessage ?? 'Artikel erfolgreich ausgegeben'
              );
              onSuccess();
            },
            forceErr => {
              this.message.showToast(
                'Ups! Etwas ist schiefgelaufen: ' + forceErr.error
              );
            }
          );
        }
      });
      return;
    }

    this.message.showToast('Ups! Etwas ist schiefgelaufen: ' + err.error);
  }
}