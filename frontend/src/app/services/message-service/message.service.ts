import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { MatSnackBar } from '@angular/material/snack-bar';
import { MalisDialogService, MalisDialogResult } from 'src/app/shared/malis-dialog.service';
import {
  CustomDialogComponent,
  DialogData,
} from 'src/app/core/dialogs/custom-dialog/custom-dialog.component';

@Injectable({
  providedIn: 'root',
})
export class MessageService {
  private readonly dialogs = inject(MalisDialogService);

  constructor(private _snackBar: MatSnackBar) {}

  public showToast(message: string) {
    this._snackBar.open(message, '', { duration: 3000 });
  }

  /** Bestätigungs-/Info-Dialog. Ergebnis: { cancelled, payload: { value } }
   *  — ESC/Rand-Klick ergibt { cancelled: true }, niemals undefined. */
  public showAlert(data: DialogData): Observable<MalisDialogResult<{ value: number }>> {
    return this.dialogs.open<CustomDialogComponent, { value: number }>(
      CustomDialogComponent,
      { title: data.title, message: data.message, buttons: data.buttons },
    );
  }
}
