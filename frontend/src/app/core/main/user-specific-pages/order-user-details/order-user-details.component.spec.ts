import { ComponentFixture, TestBed } from '@angular/core/testing';
import { OrderUserDetailsComponent } from './order-user-details.component';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../../testing/test-setup';

describe('OrderUserDetailsComponent', () => {
  let component: OrderUserDetailsComponent;
  let fixture: ComponentFixture<OrderUserDetailsComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [OrderUserDetailsComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(OrderUserDetailsComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen', () => {
    expect(component).toBeTruthy();
  });
});
