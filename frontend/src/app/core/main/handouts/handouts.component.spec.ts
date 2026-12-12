import { ComponentFixture, TestBed } from '@angular/core/testing';
import { HandoutsComponent } from './handouts.component';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

describe('HandoutsComponent', () => {
  let component: HandoutsComponent;
  let fixture: ComponentFixture<HandoutsComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [HandoutsComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(HandoutsComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen', () => {
    expect(component).toBeTruthy();
  });
});
