import { ComponentFixture, TestBed } from '@angular/core/testing';

import { CreateExpirationCleanoutComponent } from './create-expiration-cleanout';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

describe('CreateExpirationCleanoutComponent', () => {
  let component: CreateExpirationCleanoutComponent;
  let fixture: ComponentFixture<CreateExpirationCleanoutComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [CreateExpirationCleanoutComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(CreateExpirationCleanoutComponent);
    component = fixture.componentInstance;
  });

  it('sollte sich erstellen lassen', () => {
    expect(component).toBeTruthy();
  });
});
