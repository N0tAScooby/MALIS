import {
  AfterContentInit,
  AfterViewInit,
  ChangeDetectionStrategy,
  Component,
  ContentChildren,
  Directive,
  EventEmitter,
  Input,
  OnChanges,
  Output,
  QueryList,
  SimpleChanges,
  TemplateRef,
  ViewChild,
} from '@angular/core';
import { MatPaginator } from '@angular/material/paginator';
import { MatTableDataSource } from '@angular/material/table';
import { MalisSearchFieldComponent } from '../malis-search-field';
import { MalisAction } from '../malis-action-bar';
import { MalisBadgeState } from '../malis-status-badge';
import { t } from 'src/app/i18n/i18n';

@Directive({ selector: '[malisCell]', standalone: false })
export class MalisCellDef {
  @Input('malisCell') name!: string;
  constructor(public template: TemplateRef<any>) {}
}

export type MalisColumnType =
  | 'text'
  | 'date'
  | 'currency'
  | 'number'
  | 'img'
  | 'icon'
  | 'badge'
  | 'toggle'
  | 'stepper'
  | 'actions'
  | 'template';

export interface MalisTableColumn {
  key: string;
  label: string;
  type?: MalisColumnType;
  width?: string;
  align?: 'left' | 'right' | 'center';
  /** Eigener Wert-Zugriff (Standard: row[key]). */
  get?: (row: any) => any;
  /** type 'icon': Abbildung Wert → Icon-Name; fehlt der Eintrag, wird der Wert als Icon-Name gerendert. */
  iconMap?: Record<string, string>;
  /** type 'badge': bestimmt open/closed pro Zeile. */
  badgeState?: (row: any) => MalisBadgeState;
  /** type 'stepper': Minimum (Standard 0). */
  min?: number;
  /** type 'actions': Buttons pro Zeile; `action` wird über cellAction gemeldet. */
  actions?: MalisAction[];
  /** Nicht in der Karten-Ansicht zeigen (stepper/toggle/actions werden ohnehin nur als Aktion gezeigt). */
  excludeCards?: boolean;
}

export interface MalisCellEvent {
  action: string;
  /** Bei Bar-Aktionen (ohne Zeilen-Kontext) undefined. */
  row?: any;
  value?: number | boolean;
}

/** localStorage-Schlüssel der seitenübergreifenden Tabellen/Karten-Wahl. */
export const MALIS_TABLE_VIEW_KEY = 'malis-table-view';

/**
 * Datentabelle mit eingebautem Suchfeld, Paginator, Leere-Zustand und
 * umschaltbarer Ansicht (Tabelle ⇄ Karten, gleiche Spalten-Definition).
 * Ersetzt 21 Tabellen-Setups, 8 applyFilter-Kopien und 6 handgebaute mobileListen.
 */
@Component({
  selector: 'malis-table',
  standalone: false,
  changeDetection: ChangeDetectionStrategy.Default,
  templateUrl: './malis-table.component.html',
  styleUrls: ['./malis-table.component.scss'],
})
export class MalisTableComponent implements AfterContentInit, AfterViewInit, OnChanges {
  @Input() columns: MalisTableColumn[] = [];
  rows: any[] = [];
  @Input() set rowsList(value: any[]) {
    this.rows = value ?? [];
    this.applyRows();
  }

  @Input() title = '';
  @Input() filterable = false;
  @Input() searchPlaceholder = t('common.searchTable');
  @Input() pageSizeOptions: number[] = [10, 20, 50];
  @Input() pageSize = 10;
  @Input() emptyText = t('common.noEntries');
  @Input() emptyHint = '';

  /** 'auto' = Tabelle ab 769px, Karten darunter; beides jederzeit umschaltbar. */
  @Input() defaultView: 'auto' | 'table' | 'cards' = 'auto';
  /** Kennung der Liste (die Tabellen/Karten-Wahl gilt seitenübergreifend). */
  @Input() viewId = '';
  @Input() showViewToggle = true;
  /** Icon links auf der Karte: String enthielt '.svg'/'/' → Bild, sonst mat-icon-Name. */
  @Input() cardIcon?: (row: any) => string;

  @Output() rowClick = new EventEmitter<any>();
  @Output() cellAction = new EventEmitter<MalisCellEvent>();

  @ContentChildren(MalisCellDef) cellDefs!: QueryList<MalisCellDef>;
  @ViewChild(MalisSearchFieldComponent) searchField?: MalisSearchFieldComponent;
  @ViewChild(MatPaginator) paginator?: MatPaginator;

  view: 'table' | 'cards' = 'table';
  displayed: string[] = [];
  private cellMap = new Map<string, TemplateRef<any>>();
  private _ds = new MatTableDataSource<any>([]);

  get dataSource(): MatTableDataSource<any> {
    return this._ds;
  }

  ngAfterContentInit(): void {
    this.cellMap = new Map(
      this.cellDefs.map((d) => [d.name, d.template])
    );
    this.cellDefs.changes.subscribe((defs: QueryList<MalisCellDef>) => {
      this.cellMap = new Map(defs.map((d) => [d.name, d.template]));
    });
  }

  ngAfterViewInit(): void {
    this.adoptPaginator();
  }

  ngOnChanges(_changes: SimpleChanges): void {
    this.adoptPaginator();
    this.computeDisplayed();
  }

  private computeDisplayed(): void {
    this.displayed = this.columns.map((c) => c.key);
  }

  private applyRows(): void {
    this._ds = new MatTableDataSource<any>(this.rows);
    this.computeDisplayed();
    this.adoptPaginator();
  }

  private adoptPaginator(): void {
    if (this.paginator && this._ds.paginator !== this.paginator) {
      this._ds.paginator = this.paginator;
      this._ds.paginator.pageSize = this.pageSize;
    }
  }

  onFilter(value: string): void {
    this._ds.filter = value.trim().toLowerCase();
  }

  ngOnInit(): void {
    this.view = this.viewPreferred();
  }

  onRow(row: any): void {
    if (this.hasRowClick) {
      this.rowClick.emit(row);
    }
  }

  get hasRowClick(): boolean {
    return this.rowClick.observers.length > 0;
  }

  onToggle(row: any, col: MalisTableColumn, checked: boolean): void {
    this.cellAction.emit({ action: 'toggle:' + col.key, row, value: checked });
  }

  onStepper(row: any, col: MalisTableColumn, value: number): void {
    this.cellAction.emit({ action: 'stepper:' + col.key, row, value });
  }

  onCellButton(action: string, row: any): void {
    this.cellAction.emit({ action, row });
  }

  cellValue(row: any, col: MalisTableColumn): any {
    const v = col.get ? col.get(row) : row?.[col.key];
    return v === undefined || v === null ? '' : v;
  }

  iconFor(row: any, col: MalisTableColumn): string {
    const v = String(this.cellValue(row, col));
    return col.iconMap?.[v] ?? v;
  }

  isImgIcon(v: string): boolean {
    return v.includes('/') || v.includes('.svg');
  }

  badgeOf(row: any, col: MalisTableColumn): MalisBadgeState {
    if (col.badgeState) {
      return col.badgeState(row);
    }
    const v = this.cellValue(row, col);
    if (typeof v === 'boolean') {
      return v ? 'closed' : 'open';
    }
    return v === 'closed' || v === 'gesperrt' ? 'closed' : 'open';
  }

  /** Karte: Spalten ohne actions/stepper/toggle (außer explizit includeCards). */
  get cardColumns(): MalisTableColumn[] {
    return this.columns.filter(
      (c) =>
        !c.excludeCards &&
        c.type !== 'actions' &&
        c.type !== 'stepper' &&
        c.type !== 'toggle'
    );
  }

  get actionsColumn(): MalisTableColumn | undefined {
    return this.columns.find((c) => c.type === 'actions');
  }

  cardIconOf(row: any): string | null {
    return this.cardIcon ? this.cardIcon(row) : null;
  }

  emptyTpl: TemplateRef<any> | null = null;

  asideIcon(): string {
    return this.actionsColumn?.actions?.[0]?.icon ?? 'chevron_right';
  }

  onCardAside(row: any): void {
    const act = this.actionsColumn?.actions?.[0];
    this.cellAction.emit({ action: act?.action ?? 'aside', row });
  }

  toggleView(v: 'table' | 'cards'): void {
    this.view = v;
    try {
      // Eine gemeinsame Einstellung für alle Listen: wer auf einer Seite
      // Karten wählt, bekommt auf allen Seiten Karten.
      localStorage.setItem(MALIS_TABLE_VIEW_KEY, v);
    } catch (_e) {
      /* private window etc. — Auswahl einfach nicht persistieren */
    }
  }

  private viewPreferred(): 'table' | 'cards' {
    try {
      const saved = localStorage.getItem(MALIS_TABLE_VIEW_KEY);
      if (saved === 'table' || saved === 'cards') {
        return saved;
      }
    } catch (_e) {
      /* ignore */
    }
    if (this.defaultView === 'table' || this.defaultView === 'cards') {
      return this.defaultView;
    }
    try {
      return window.matchMedia('(max-width: 768px)').matches
        ? 'cards'
        : 'table';
    } catch (_e) {
      return 'table';
    }
  }
}
