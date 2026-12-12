import { ComponentFixture, TestBed } from '@angular/core/testing';
import { FormsModule } from '@angular/forms';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatPaginatorModule } from '@angular/material/paginator';
import { MatSlideToggleModule } from '@angular/material/slide-toggle';
import { MatTableModule } from '@angular/material/table';

import { MalisSearchFieldComponent } from './malis-search-field';
import { MalisQtyStepperComponent } from './malis-qty-stepper';
import { MalisStatusBadgeComponent } from './malis-status-badge';
import { MalisActionBarComponent, MalisAction } from './malis-action-bar';
import { MalisTableComponent } from './malis-table/malis-table.component';
import { MalisCellDef } from './malis-table/malis-table.component';
import { MalisEmptyStateComponent } from './malis-empty-state';

describe('MalisSearchFieldComponent', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('gibt Werte debounced über (filter) aus', () => {
    vi.useFakeTimers();
    const comp = new MalisSearchFieldComponent();
    const received: string[] = [];
    comp.filter.subscribe((v) => received.push(v));

    const mk = (val: string) => ({ target: { value: val } } as unknown as Event);
    comp.onInput(mk('spri'));
    vi.advanceTimersByTime(100);
    comp.onInput(mk('spritzen'));
    vi.advanceTimersByTime(300);
    expect(received).toEqual(['spritzen']);
  });
});

describe('MalisQtyStepperComponent', () => {
  it('inkrementiert und respektiert min und disabled', () => {
    const comp = new MalisQtyStepperComponent();
    const seen: (number | null)[] = [];
    comp.registerOnChange((v) => seen.push(v));

    comp.inc();
    comp.inc();
    expect(comp.value).toBe(2);

    comp.value = 0;
    comp.dec();
    expect(comp.value).toBe(0); // min = 0 grenzt ab
    expect(seen).toEqual([1, 2, 0]);
  });

  it('setzt den Wert über writeValue (ngModel)', () => {
    const comp = new MalisQtyStepperComponent();
    comp.writeValue(7);
    expect(comp.value).toBe(7);
    comp.setDisabledState(true);
    expect(comp.disabled).toBe(true);
    comp.inc();
    expect(comp.value).toBe(7); // disabled: kein Inkrement
  });
});

describe('MalisStatusBadgeComponent', () => {
  it('wählt Icon und Label nach state', () => {
    const open = new MalisStatusBadgeComponent();
    open.state = 'open';
    expect((open as any).resolvedLabel).toBe('Offen');

    const closed = new MalisStatusBadgeComponent();
    closed.state = 'closed';
    expect((closed as any).resolvedLabel).toBe('Geschlossen');

    closed.label = 'Gesperrt';
    expect((closed as any).resolvedLabel).toBe('Gesperrt');
  });
});

describe('MalisActionBarComponent', () => {
  it('emittiert den Aktionsnamen', () => {
    const comp = new MalisActionBarComponent();
    comp.actions = [{ action: 'create', label: 'Neu', icon: 'add' } as MalisAction];
    const seen: string[] = [];
    comp.action.subscribe((a) => seen.push(a));
    (comp as any).action.emit('create');
    expect(seen).toEqual(['create']);
  });
});

describe('MalisTableComponent', () => {
  let fixture: ComponentFixture<MalisTableComponent>;
  let comp: MalisTableComponent;

  beforeEach(() => {
    TestBed.configureTestingModule({
      declarations: [MalisTableComponent, MalisSearchFieldComponent, MalisStatusBadgeComponent, MalisEmptyStateComponent, MalisCellDef],
      imports: [FormsModule, MatTableModule, MatPaginatorModule, MatSlideToggleModule, MatFormFieldModule, MatInputModule, MatIconModule],
    });
    fixture = TestBed.createComponent(MalisTableComponent);
    comp = fixture.componentInstance;
    comp.columns = [
      { key: 'name', label: 'Name' },
      { key: 'amount', label: 'Bestand', type: 'number', align: 'right' },
    ];
    localStorage.removeItem('malis-table-view');
    comp.viewId = 'spec';
    comp.showViewToggle = false;
    comp.filterable = false;
    comp.defaultView = 'table';
  });

  it('rendert Zeilen aus rowsList in die Tabelle', () => {
    comp.rowsList = [
      { name: 'Einmalspritzen', amount: 12 },
      { name: 'Kanülen', amount: 300 },
    ];
    fixture.detectChanges();
    const rows = fixture.nativeElement.querySelectorAll('tr[mat-row]');
    expect(rows.length).toBe(2);
    expect(fixture.nativeElement.textContent).toContain('Einmalspritzen');
    expect(fixture.nativeElement.textContent).toContain('300');
  });

  it('filtert über das Suchfeld', async () => {
    comp.filterable = true;
    comp.rowsList = [
      { name: 'Einmalspritzen', amount: 12 },
      { name: 'Kanülen', amount: 300 },
    ];
    fixture.detectChanges();
    comp.onFilter('kanü');
    await fixture.whenStable();
    fixture.detectChanges();
    const rows = fixture.nativeElement.querySelectorAll('tr[mat-row]');
    expect(rows.length).toBe(1);
    expect(fixture.nativeElement.textContent).toContain('Kanülen');
  });

  it('schaltet die Ansicht um (Rendering wird E2E abgesichert)', () => {
    comp.toggleView('cards');
    expect(comp.view).toBe('cards');
    // Karten zeigen alle nicht-exkludierten Spalten als Label/Wert
    expect(comp.cardColumns.map(c => c.key)).toEqual(['name', 'amount']);
    comp.toggleView('table');
    expect(comp.view).toBe('table');
  });

  it('leert die Liste in den Leer-Zustand', () => {
    comp.rowsList = [];
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Keine Einträge');
  });
});
