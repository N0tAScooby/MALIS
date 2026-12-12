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
  Item,
  NetworkService,
} from 'src/app/services/network-service/network.service';

@Component({
  selector: 'app-create-item-dialog',
  templateUrl: './create-item-dialog.component.html',
  styleUrls: ['./create-item-dialog.component.scss'],
  changeDetection: ChangeDetectionStrategy.Eager,
  standalone: false,
})
export class CreateItemDialogComponent implements OnInit {
  @Input() item: Item;
  @Input() editing = false;
  public changeAmount = false;
  public newKeyword: string = '';

  constructor(
    public dialogRef: MatDialogRef<CreateItemDialogComponent>,
    @Inject(MAT_DIALOG_DATA)
    public data: { item: Item; editing: boolean; changeAmount: boolean },
    private network: NetworkService
  ) {
    // this.resetItem();
  }

  ngOnInit(): void {
    this.editing = this.data.editing;
    if (!this.editing) {
      this.resetItem();
    } else {
      this.item = this.data.item;
      this.item.keyowrdsArray = this.splitKeywords(this.item.keywords);
    }
    if (this.data.changeAmount) {
      this.changeAmount = this.data.changeAmount;
    }
  }

  private resetItem() {
    this.item = {
      amount: 1,
      manufacturer_id: '',
      deliverer: '',
      name: '',
      isavailablefororder: true,
      itemid: 0,
      unitsize: '',
      keywords: '',
      wantedamount: 0,
      category: 1,
    };
  }

  public additem() {
    this.item.amount = Number(this.item.amount);
    this.item.wantedamount = Number(this.item.wantedamount);
    this.item.category = Number(this.item.category);
    this.dialogRef.close({ cancelled: false, payload: { item: this.item } });
  }

  public cancel() {
    this.item.amount = Number(this.item.amount);
    this.dialogRef.close({ cancelled: true });
  }

  public changeItem() {
    this.item.amount = Number(this.item.amount);
    this.dialogRef.close({ cancelled: false, payload: { item: this.item, changed: true } });
  }

  public updateAvailability(element: Item) {
    if (this.editing) {
      this.network
        .updateItemAvailability(element.itemid, element.isavailablefororder)
        .subscribe(res => {});
    }
  }

  public splitKeywords(keywords: string) {
    if (keywords) {
      const splits = keywords.split(',');
      const newsplits: string[] = [];
      for (const split of splits) {
        newsplits.push(split.trim());
      }
      return newsplits;
    }
    return [];
  }

  public removeKeyword(event: any, keyword: string) {
    // console.log('event', event);
    const trimedKeyword = keyword.trim();
    // console.log('trimmed keyword', trimedKeyword);
    const splits = this.item.keywords.split(',');
    // console.log('splits', splits);
    const newsplits: string[] = [];
    for (const split of splits) {
      newsplits.push(split.trim());
    }
    const idx = newsplits.findIndex(a => a == trimedKeyword);
    let newstring = '';
    newsplits.splice(idx, 1);
    for (let i = 0; i < newsplits.length; i++) {
      newstring = newstring + newsplits[i] + ',';
    }
    newstring = newstring.slice(0, -1);
    this.item.keywords = newstring;
    this.item.keyowrdsArray = this.splitKeywords(this.item.keywords);
  }

  public addKeyword() {
    if (this.newKeyword.trim().length > 0) {
      if (this.item.keywords.length > 0) {
        this.item.keywords = this.item.keywords + ',' + this.newKeyword;
      } else {
        this.item.keywords = this.newKeyword.trim();
      }
      this.item.keyowrdsArray = this.splitKeywords(this.item.keywords);
    }
  }
}
