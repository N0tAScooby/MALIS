import {
  Component,
  Inject,
  OnInit,
  ChangeDetectionStrategy,
} from '@angular/core';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  Item,
  NetworkService,
} from 'src/app/services/network-service/network.service';

@Component({
  selector: 'app-expiration-dialog',
  templateUrl: './expiration-dialog.component.html',
  styleUrls: ['./expiration-dialog.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class ExpirationDialogComponent implements OnInit {
  constructor(
    @Inject(MAT_DIALOG_DATA) public data: { item: Item },
    private network: NetworkService,
    private dialogRef: MatDialogRef<ExpirationDialogComponent>,
    private messageService: MessageService
  ) {}

  ngOnInit(): void {}

  public correctAmount(newamount: number) {
    this.dialogRef.close({ cancelled: false, payload: { item: this.data.item } });
  }

  public closeDialog() {
    this.dialogRef.close({ cancelled: true });
  }
}
