import { ComponentFixture, TestBed } from '@angular/core/testing';
import { createBurdenAccountDialogComponent } from './create-burden-account-dialog';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

describe('createBurdenAccountDialogComponent', () => {
  let component: createBurdenAccountDialogComponent;
  let fixture: ComponentFixture<createBurdenAccountDialogComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [createBurdenAccountDialogComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(createBurdenAccountDialogComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen', () => {
    expect(component).toBeTruthy();
  });
});
