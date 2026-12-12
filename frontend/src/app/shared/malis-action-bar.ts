import { Component, EventEmitter, Input, Output } from '@angular/core';

export interface MalisAction {
  action: string;
  label?: string;
  icon?: string;
  type?: 'primary' | 'ghost';
  disabled?: boolean;
  /** Unter 420 px nur Icon zeigen (mobileAdd-Variante). */
  mobileIconOnly?: boolean;
}

/** Aktionsreihen — ersetzt .orderButtons, .filterstatus/mobileAdd und das schwebende Button-Stapel-Detail. */
@Component({
  selector: 'malis-action-bar',
  standalone: false,
  template: `
    <div class="malis-action-bar" [class]="'malis-action-bar--' + align">
      @for (act of actions; track act.action) {
        <button
          mat-raised-button
          type="button"
          [class.malis-action-bar__ghost]="act.type === 'ghost'"
          [class.malis-action-bar__mobile-icon-only]="act.mobileIconOnly"
          [color]="act.type === 'ghost' ? undefined : 'primary'"
          [disabled]="act.disabled"
          (click)="action.emit(act.action)">
          @if (act.icon) {
            <mat-icon>{{ act.icon }}</mat-icon>
          }
          <span class="malis-action-bar__label">{{ act.label }}</span>
        </button>
      }
      <ng-content />
    </div>
  `,
  styles: [
    `
      :host { display: block; }
      .malis-action-bar { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
      /* gleiche Höhe wie Suchfeld/Selects (40px) daneben */
      .malis-action-bar button.mat-mdc-button-base { height: 40px !important; min-height: 40px; }
      .malis-action-bar--right { justify-content: flex-end; }
      .malis-action-bar--column { flex-direction: column; align-items: stretch; }
      .malis-action-bar__ghost {
        background: transparent !important;
        color: var(--malis-primary) !important;
        border: 1px solid var(--malis-primary-border);
        box-shadow: none !important;
      }
      @media (max-width: 420px) {
        .malis-action-bar__mobile-icon-only .malis-action-bar__label { display: none; }
      }
    `,
  ],
})
export class MalisActionBarComponent {
  @Input() actions: MalisAction[] = [];

  @Input() align: 'left' | 'right' | 'column' = 'left';
  @Output() action = new EventEmitter<string>();
}
