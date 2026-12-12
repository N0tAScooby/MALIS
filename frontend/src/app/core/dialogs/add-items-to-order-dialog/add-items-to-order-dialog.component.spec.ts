import { ComponentFixture, TestBed } from '@angular/core/testing';
import { AddItemToOrderComponent } from './add-items-to-order-dialog.component';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

describe('AddItemToOrderComponent', () => {
  let component: AddItemToOrderComponent;
  let fixture: ComponentFixture<AddItemToOrderComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [AddItemToOrderComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(AddItemToOrderComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen', () => {
    expect(component).toBeTruthy();
  });
});
