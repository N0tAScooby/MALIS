import { Injectable } from '@angular/core';
import {
  HandoutParams,
  NetworkService,
  NotEnoughItemsError,
} from '../network-service/network.service';
import { MessageService } from '../message-service/message.service';
import { t } from 'src/app/i18n/i18n';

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
        this.message.showToast(successMessage ?? t('handout.issued'));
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
        .map(s => t('handout.shortage', {
          name: s.name,
          inStorage: s.in_storage,
          requested: s.requested,
        }))
        .join('\n');
      const ref = this.message.showAlert({
        title: t('handout.shortageTitle'),
        message:
          t('handout.shortageMessage', { list }),
        buttons: [
          { name: t('common.cancel'), value: 0 },
          { name: t('handout.forceButton'), value: 1, raised: true },
        ],
      });
      ref.subscribe(res => {
        if (res.payload?.value === 1) {
          this.network.createHandout(params, true).subscribe(
            () => {
              this.message.showToast(
                successMessage ?? t('handout.issued')
              );
              onSuccess();
            },
            forceErr => {
              this.message.showToast(
                t('common.somethingWrong', { error: forceErr.error })
              );
            }
          );
        }
      });
      return;
    }

    this.message.showToast(t('common.somethingWrong', { error: err.error }));
  }
}