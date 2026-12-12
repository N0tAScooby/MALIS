import { ComponentFixture, TestBed } from '@angular/core/testing';
import { CreateOrderDialogComponent } from './create-order-dialog.component';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

describe('CreateOrderDialogComponent', () => {
  let component: CreateOrderDialogComponent;
  let fixture: ComponentFixture<CreateOrderDialogComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [CreateOrderDialogComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(CreateOrderDialogComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen', () => {
    expect(component).toBeTruthy();
  });
});
