import { ComponentFixture, TestBed } from '@angular/core/testing';
import { OrdersComponent } from './orders.component';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

const authStub = {
  getAdminStatus: () => true,
  getClothesMasterStatus: () => false,
  getAdminRoles: () => ['admin'],
  getClothesMasterRoles: () => [],
  getUserInfo: () => ({ profileid: 1, role: 'admin', firstname: 'A', lastname: 'B' }),
  logout: () => {},
};

describe('OrdersComponent', () => {
  let component: OrdersComponent;
  let fixture: ComponentFixture<OrdersComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [OrdersComponent],
      providers: [
        ...MALIS_TEST_PROVIDERS,
        { provide: AuthService, useValue: authStub },
      ],
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(OrdersComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen und Spalten je Rolle bauen', () => {
    component.ngOnInit();
    expect(component.tableColumns.some(c => c.key === 'organisation')).toBe(true);
  });
});
