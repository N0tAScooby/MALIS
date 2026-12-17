import { Component, Input } from '@angular/core';
import { t } from 'src/app/i18n/i18n';

export type MalisBadgeState = 'open' | 'closed';
export type MalisBadgeVariant = 'icon' | 'badge' | 'text';

/** Einheitlicher Offen/Geschlossen-Status (Icons, Badge, Text) — ersetzt .open/.closed & Text-Wildwuchs. */
@Component({
  selector: 'malis-status-badge',
  standalone: false,
  template: `
    <span class="malis-badge" [class]="'malis-badge--' + variant + ' malis-badge__' + state">
      @if (variant !== 'text') {
        <mat-icon>{{ state === 'open' ? 'lock_open' : 'lock' }}</mat-icon>
      }
      @if (variant !== 'icon' && label !== '') {
        <span class="malis-badge__label">{{ resolvedLabel }}</span>
      }
    </span>
  `,
  styles: [
    `
      :host { display: inline-flex; }
      .malis-badge { display: inline-flex; align-items: center; gap: 5px; }
      .malis-badge--icon .mat-icon,
      .malis-badge--badge .mat-icon { font-size: 18px; width: 18px; height: 18px; line-height: 1; }
      .malis-badge--badge { height: 24px; padding: 0 10px; border-radius: 999px; font-size: 12px; font-weight: 500; }
      .malis-badge__open { color: #1e8e4f; }
      .malis-badge__closed { color: #c22a2d; }
      .malis-badge--badge.malis-badge__open { background: #e7f5ec; }
      .malis-badge--badge.malis-badge__closed { background: #fbeaea; }
      .malis-badge__label { line-height: 1; }
    `,
  ],
})
export class MalisStatusBadgeComponent {
  @Input() state: MalisBadgeState = 'open';
  @Input() variant: MalisBadgeVariant = 'badge';
  /** Fester Label-Text; leer lassen für Standard (Offen/Geschlossen). */
  @Input() label = '';

  get resolvedLabel(): string {
    return this.label || t(this.state === 'open' ? 'status.open' : 'status.closed');
  }
}
