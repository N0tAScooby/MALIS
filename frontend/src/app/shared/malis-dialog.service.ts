import { Injectable, inject } from '@angular/core';
import { MatDialog, MatDialogConfig } from '@angular/material/dialog';
import { ComponentType } from '@angular/cdk/portal';
import { Observable, map } from 'rxjs';

/** Einheitliches Dialog-Ergebnis: ESC/Rand-Klick → { cancelled: true }, sonst
 *  das Ergebnis der Komponente (payload). Vorher warf `!data.cancel` bei ESC. */
export interface MalisDialogResult<T = unknown> {
  cancelled: boolean;
  payload?: T;
}

@Injectable({ providedIn: 'root' })
export class MalisDialogService {
  private readonly dialog = inject(MatDialog);

  open<C, T = unknown>(
    component: ComponentType<C>,
    data?: unknown,
    config?: MatDialogConfig,
  ): Observable<MalisDialogResult<T>> {
    return this.dialog
      .open(component, { ...config, data })
      .afterClosed()
      .pipe(
        map((res) =>
          res === undefined || res === null
            ? { cancelled: true }
            : (res as MalisDialogResult<T>),
        ),
      );
  }
}
