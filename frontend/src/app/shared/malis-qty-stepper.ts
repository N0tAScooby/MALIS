import { Component, EventEmitter, forwardRef, Input, Output } from '@angular/core';
import { ControlValueAccessor, NG_VALUE_ACCESSOR } from '@angular/forms';

/** Menge −/Wert/+ — ersetzt die 7 kopierten Stepper inkl. mengeFeld-Breite und inline-JS-Validierung. */
@Component({
  selector: 'malis-qty-stepper',
  standalone: false,
  providers: [
    {
      provide: NG_VALUE_ACCESSOR,
      useExisting: forwardRef(() => MalisQtyStepperComponent),
      multi: true,
    },
  ],
  template: `
    <div class="malis-qty">
      <button
        mat-icon-button
        type="button"
        (click)="dec()"
        [disabled]="disabled || value <= min">
        <mat-icon>remove</mat-icon>
      </button>
      <input
        class="malis-qty__value"
        type="number"
        [min]="min"
        [value]="value"
        [disabled]="disabled"
        (input)="onInput($event)" />
      <button
        mat-icon-button
        type="button"
        (click)="inc()"
        [disabled]="disabled || (max !== null && value >= max)">
        <mat-icon>add</mat-icon>
      </button>
    </div>
  `,
  styles: [
    `
      .malis-qty { display: inline-flex; align-items: center; }
      .malis-qty__value {
        width: 40px; height: 34px; text-align: center; font-variant-numeric: tabular-nums;
        border: 1px solid rgba(0, 0, 0, 0.25); border-radius: 6px; font-size: 13px; outline: none;
        background: transparent;
      }
      .malis-qty__value:disabled { color: rgba(0, 0, 0, 0.4); }
      button[mat-icon-button] { color: var(--malis-primary); }
      button[mat-icon-button]:disabled { color: rgba(0, 0, 0, 0.26); }
    `,
  ],
})
export class MalisQtyStepperComponent implements ControlValueAccessor {
  @Input() value = 0;
  @Input() min = 0;
  /** Optionale Obergrenze, z. B. noch offene Menge. */
  @Input() max: number | null = null;
  @Input() step = 1;
  @Input() disabled = false;
  @Output() change = new EventEmitter<number>();

  private onChange: (v: number | null) => void = () => {};
  private onTouched: () => void = () => {};

  writeValue(v: number | null): void {
    this.value = v ?? 0;
  }

  registerOnChange(fn: (v: number | null) => void): void {
    this.onChange = fn;
  }

  registerOnTouched(fn: () => void): void {
    this.onTouched = fn;
  }

  setDisabledState(isDisabled: boolean): void {
    this.disabled = isDisabled;
  }

  private emit(v: number): void {
    if (this.disabled) {
      return;
    }
    v = Math.max(this.min, v);
    if (this.max !== null && this.max !== undefined) {
      v = Math.min(this.max, v);
    }
    this.value = v;
    this.onTouched();
    this.onChange(v);
    this.change.emit(v);
  }

  dec(): void {
    this.emit(this.value - this.step);
  }

  inc(): void {
    this.emit(this.value + this.step);
  }

  onInput(e: Event): void {
    const n = Number((e.target as HTMLInputElement).value);
    if (!Number.isNaN(n)) {
      this.emit(n);
    }
  }
}
