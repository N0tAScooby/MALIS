import { ComponentFixture, TestBed } from '@angular/core/testing';
import { BurdenAccountsComponent } from './burden-accounts.component';
import { NetworkService } from 'src/app/services/network-service/network.service';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

const stubNetwork = {
  getBurdenAccounts: () => ({ subscribe: () => {} }),
} as unknown as NetworkService;

describe('BurdenAccountsComponent', () => {
  let component: BurdenAccountsComponent;
  let fixture: ComponentFixture<BurdenAccountsComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [BurdenAccountsComponent],
      providers: [
        ...MALIS_TEST_PROVIDERS,
        { provide: NetworkService, useValue: stubNetwork },
      ],
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(BurdenAccountsComponent);
    component = fixture.componentInstance;
  });

  it('definiert KST/Name/Löschen als Tabellen-Spalten', () => {
    expect(component.tableColumns[0].key).toBe('kst');
    expect(component.tableColumns[1].key).toBe('name');
    expect(component.tableColumns[2].type).toBe('actions');
  });

  it('leitet create- und delete-Aktionen weiter', () => {
    expect(typeof (component as any).onCellAction).toBe('function');
    expect(typeof (component as any).deleteBurdenAccount).toBe('function');
  });
});
