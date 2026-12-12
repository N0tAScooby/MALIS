import {
  Component,
  Inject,
  OnInit,
  ChangeDetectionStrategy,
} from '@angular/core';
import { MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';
import { CreateItemDialogComponent } from '../create-item-dialog/create-item-dialog.component';

@Component({
  selector: 'app-custom-dialog',
  templateUrl: './custom-dialog.component.html',
  styleUrls: ['./custom-dialog.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class CustomDialogComponent implements OnInit {
  public title = '';

  constructor(
    public dialogRef: MatDialogRef<CustomDialogComponent>,
    @Inject(MAT_DIALOG_DATA) public data: DialogData
  ) {}

  ngOnInit(): void {}

  public returnValue(button: SingleButton) {
    this.dialogRef.close({ cancelled: false, payload: { value: button.value } });
  }
}

export type DialogData = {
  title: string;
  message: string;
  buttons: SingleButton[];
};

type SingleButton = {
  name: string;
  value: any;
  raised?: boolean;
};
