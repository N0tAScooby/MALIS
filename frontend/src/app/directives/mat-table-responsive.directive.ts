import {
  AfterViewInit,
  Directive,
  ElementRef,
  OnDestroy,
  Renderer2
} from '@angular/core';
import { BehaviorSubject, Subject } from 'rxjs';
import { takeUntil } from 'rxjs/operators';

@Directive({
  selector: '[matTableResponsive]',
  standalone: false
})
export class MatTableResponsiveDirective implements AfterViewInit, OnDestroy {
  private onDestroy$ = new Subject<boolean>();
  private tableChanged$ = new BehaviorSubject<boolean>(true);

  // thead/tbody appear late and get re-created, so observe the whole table
  private tableObserver = new MutationObserver(() =>
    this.tableChanged$.next(true)
  );

  constructor(private table: ElementRef, private renderer: Renderer2) {}

  ngAfterViewInit() {
    this.tableObserver.observe(this.table.nativeElement, {
      childList: true,
      subtree: true,
      characterData: true
    });

    // keep data-column-name on every body cell up to date
    this.tableChanged$
      .pipe(takeUntil(this.onDestroy$))
      .subscribe(() => this.setColumnNames());
  }

  private setColumnNames() {
    const root = this.table.nativeElement as HTMLElement;
    const headRow = root.querySelector('thead')?.rows?.item(0);
    const columnNames = headRow
      ? [...headRow.children].map(headerCell => headerCell.textContent ?? '')
      : [];

    [...(root.querySelector('tbody')?.rows ?? [])].forEach(row =>
      [...row.children].forEach(cell =>
        this.renderer.setAttribute(
          cell,
          'data-column-name',
          columnNames[(cell as HTMLTableCellElement).cellIndex] ?? ''
        )
      )
    );
  }

  ngOnDestroy(): void {
    this.tableObserver.disconnect();
    this.onDestroy$.next(true);
  }
}
