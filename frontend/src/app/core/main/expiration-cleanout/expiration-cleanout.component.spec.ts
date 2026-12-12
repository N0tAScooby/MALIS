import { ComponentFixture, TestBed } from '@angular/core/testing';

import { ExpirationCleanoutComponent } from './expiration-cleanout.component';
import {
  MALIS_TEST_IMPORTS,
  MALIS_TEST_PROVIDERS,
} from '../../../testing/test-setup';

describe('ExpirationCleanoutComponent', () => {
  let component: ExpirationCleanoutComponent;
  let fixture: ComponentFixture<ExpirationCleanoutComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [ExpirationCleanoutComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(ExpirationCleanoutComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
