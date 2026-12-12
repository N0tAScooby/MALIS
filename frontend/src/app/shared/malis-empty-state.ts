import { Component, Input } from '@angular/core';

/** Leere-Zustand für Tabellen/Warenkörbe — ersetzt die wortgleichen h3-Kopien. */
@Component({
  selector: 'malis-empty-state',
  standalone: false,
  template: `
    <div class="malis-empty">
      <p class="malis-empty__message">{{ message }}</p>
      @if (hint) {
        <p class="malis-empty__hint">{{ hint }}</p>
      }
    </div>
  `,
  styles: [
    `
      .malis-empty { padding: 18px 16px; text-align: center; }
      .malis-empty__message { margin: 0; font-weight: 500; font-size: 14px; color: rgba(0, 0, 0, 0.65); }
      .malis-empty__hint { margin: 2px 0 0; font-size: 12px; color: rgba(0, 0, 0, 0.45); }
    `,
  ],
})
export class MalisEmptyStateComponent {
  @Input() message = '';
  @Input() hint = '';
}
