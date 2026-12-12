import { ComponentFixture, TestBed } from '@angular/core/testing';
import { NewClothesOrderComponent } from './new-clothes-order.component';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../../testing/test-setup';

describe('NewClothesOrderComponent', () => {
  let component: NewClothesOrderComponent;
  let fixture: ComponentFixture<NewClothesOrderComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [NewClothesOrderComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(NewClothesOrderComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen', () => {
    expect(component).toBeTruthy();
  });
});
