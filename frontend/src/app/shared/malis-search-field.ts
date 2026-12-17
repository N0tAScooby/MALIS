import { Component, EventEmitter, Input, OnDestroy, Output } from '@angular/core';
import { Subject } from 'rxjs';
import { debounceTime, distinctUntilChanged } from 'rxjs/operators';
import { t } from 'src/app/i18n/i18n';

/** Suchleiste mit Lupe — ersetzt die 10 kopierten "Suchen"-mat-form-fields. */
@Component({
  selector: 'malis-search-field',
  standalone: false,
  template: `
    <mat-form-field appearance="outline" subscriptSizing="dynamic" class="malis-search-field">
      <mat-icon class="malis-search-field__icon" matPrefix>search</mat-icon>
      <input
        matInput
        type="text"
        [placeholder]="placeholder"
        (input)="onInput($event)" />
    </mat-form-field>
  `,
  styles: [
    `
      .malis-search-field { width: 100%; max-width: 300px; }
      .malis-search-field__icon { color: rgba(0, 0, 0, 0.45); font-size: 18px; width: 18px; height: 18px; padding-right: 2px; }

    `,
  ],
})
export class MalisSearchFieldComponent implements OnDestroy {
  @Input() placeholder = t('common.searchTable');
  @Input() debounceMs = 250;
  @Output() filter = new EventEmitter<string>();

  private readonly input$ = new Subject<string>();
  private readonly sub = this.input$
    .pipe(debounceTime(this.debounceMs), distinctUntilChanged())
    .subscribe((v) => this.filter.emit(v));

  onInput(e: Event): void {
    this.input$.next((e.target as HTMLInputElement).value);
  }

  ngOnDestroy(): void {
    this.sub.unsubscribe();
  }
}
