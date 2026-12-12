import { Component, Input } from '@angular/core';

/** Seitenabschnitt (Karte mit Kopfzeile) — ersetzt die drei unterschiedlichen Karten-Stile. */
@Component({
  selector: 'malis-section',
  standalone: false,
  template: `
    <div class="malis-section" [class.malis-section--detail]="variant === 'detail'">
      <div class="malis-section__head">
        <span class="malis-section__title">{{ title }}<ng-content select="[sectionTitleSuffix]" /></span>
        <span class="malis-section__head-actions"><ng-content select="[sectionActions]" /></span>
      </div>
      <div class="malis-section__body"><ng-content /></div>
    </div>
  `,
  styles: [
    `
      :host { display: block; }
      .malis-section { background: #fff; border: 1px solid #e2dede; border-radius: 10px; overflow: hidden; }
      .malis-section--list { margin: 16px; }
      .malis-section--detail { margin: 10px; }
      .malis-section__head {
        display: flex; justify-content: space-between; align-items: center; gap: 10px;
        padding: 11px 16px 9px; border-bottom: 1px solid #ece8e8; flex-wrap: wrap;
      }
      .malis-section__title {
        font-family: 'Roboto Condensed', Roboto, sans-serif;
        font-weight: 700; font-size: 15px; letter-spacing: 0.3px;
      }
      .malis-section__head-actions { display: inline-flex; align-items: center; gap: 8px; }
      .malis-section__body { padding: 12px 16px; }
      .malis-section__body:empty { padding: 0; }
    `,
  ],
})
export class MalisSectionComponent {
  @Input() title = '';
  @Input() variant: 'list' | 'detail' = 'list';
}
