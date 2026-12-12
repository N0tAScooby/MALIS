import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ExpirationDialogComponent } from './expiration-dialog.component';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

describe('ExpirationDialogComponent', () => {
  let component: ExpirationDialogComponent;
  let fixture: ComponentFixture<ExpirationDialogComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [ExpirationDialogComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(ExpirationDialogComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen', () => {
    expect(component).toBeTruthy();
  });
});
