import {
  Component,
  Inject,
  Input,
  OnInit,
  ChangeDetectionStrategy,
} from '@angular/core';

import { MatDialogRef, MAT_DIALOG_DATA } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import {
  BurdenAccount,
  NetworkService,
} from 'src/app/services/network-service/network.service';

@Component({
  selector: 'app-create-burden-account-dialog',
  templateUrl: './create-burden-account-dialog.component.html',
  styleUrls: ['./create-burden-account-dialog.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class createBurdenAccountDialogComponent implements OnInit {
  @Input() burdenAccount: BurdenAccount;
  @Input() editing = false;
  public changeAmount = false;
  constructor(
    public dialogRef: MatDialogRef<createBurdenAccountDialogComponent>,
    @Inject(MAT_DIALOG_DATA)
    public data: {
      burdenAccount: BurdenAccount;
      editing: boolean;
      changeAmount: boolean;
    },
    private network: NetworkService
  ) {}

  ngOnInit(): void {
    this.editing = this.data.editing;
    if (!this.editing) {
      this.resetBurdenAccount();
    } else {
      this.burdenAccount = this.data.burdenAccount;
    }
    if (this.data.changeAmount) {
      this.changeAmount = this.data.changeAmount;
    }
  }

  private resetBurdenAccount() {
    this.burdenAccount = {
      burden_account_id: 0,
      created_at: '',
      isdeleted: false,
      kst: 0,
      name: '',
    };
  }

  public addBurdenAccount() {
    this.burdenAccount.kst = Number(this.burdenAccount.kst);
    this.dialogRef.close({ cancelled: false, payload: { burdenaccount: this.burdenAccount } });
  }

  public cancel() {
    this.burdenAccount.kst = Number(this.burdenAccount.kst);
    this.dialogRef.close({ cancelled: true });
  }
}
