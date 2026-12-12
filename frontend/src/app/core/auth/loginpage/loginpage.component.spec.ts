import { ComponentFixture, TestBed } from '@angular/core/testing';
import { LoginpageComponent } from './loginpage.component';
import { LoginComponent } from '../login/login.component';
import { RegisterComponent } from '../register/register.component';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

describe('LoginpageComponent', () => {
  let component: LoginpageComponent;
  let fixture: ComponentFixture<LoginpageComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [LoginpageComponent, LoginComponent, RegisterComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(LoginpageComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('sollte sich erstellen lassen und query-Params lesen', () => {
    expect(component).toBeTruthy();
    expect(typeof component.profileMissing).toBe('boolean');
  });
});
