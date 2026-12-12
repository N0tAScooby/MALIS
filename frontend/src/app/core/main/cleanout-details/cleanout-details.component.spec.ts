import { ComponentFixture, TestBed } from '@angular/core/testing';
import { CleanoutDetailsComponent } from './cleanout-details.component';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

describe('CleanoutDetailsComponent', () => {
  let component: CleanoutDetailsComponent;
  let fixture: ComponentFixture<CleanoutDetailsComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [CleanoutDetailsComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(CleanoutDetailsComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen', () => {
    expect(component).toBeTruthy();
  });
});
