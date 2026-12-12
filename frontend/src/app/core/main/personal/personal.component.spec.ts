import { ComponentFixture, TestBed } from '@angular/core/testing';
import { HttpTestingController } from '@angular/common/http/testing';
import { of } from 'rxjs';

import { PersonalComponent } from './personal.component';
import {
  MALIS_TEST_IMPORTS,
  MALIS_TEST_PROVIDERS,
} from '../../../testing/test-setup';
import { AuthService } from 'src/app/services/auth-service/auth.service';
import { MessageService } from 'src/app/services/message-service/message.service';

describe('PersonalComponent', () => {
  let component: PersonalComponent;
  let fixture: ComponentFixture<PersonalComponent>;
  let http: HttpTestingController;
  let auth: AuthService;
  let message: MessageService;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [PersonalComponent],
      providers: MALIS_TEST_PROVIDERS,
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
    auth = TestBed.inject(AuthService);
    message = TestBed.inject(MessageService);
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(PersonalComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  function confirmDeletion() {
    vi.spyOn(message, 'showAlert').mockReturnValueOnce(
      of({ cancelled: false, payload: { value: 1 } })
    );
    component.confirmDeleteAccount();
    return http.expectOne(
      r =>
        r.method === 'DELETE' &&
        r.url.endsWith('/api/v1/user/me') &&
        r.withCredentials
    );
  }

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('beendet nach erfolgreicher Kontolöschung die Sitzung', () => {
    const end = vi.spyOn(auth, 'endSession').mockImplementation(() => {});
    confirmDeletion().flush('ok');
    expect(end).toHaveBeenCalled();
  });

  it('zeigt einen Hinweis, wenn der letzte Admin sein Konto löschen will', () => {
    const end = vi.spyOn(auth, 'endSession');
    const req = confirmDeletion();
    const alert = vi
      .spyOn(message, 'showAlert')
      .mockReturnValue(of({ cancelled: true }));
    req.flush('last_admin', { status: 409, statusText: 'Conflict' });
    expect(end).not.toHaveBeenCalled();
    expect(alert.mock.lastCall?.[0].message).toContain('letzte Administrator');
  });

  it('löscht nichts, wenn der Dialog abgebrochen wird', () => {
    vi.spyOn(message, 'showAlert').mockReturnValueOnce(of({ cancelled: true }));
    component.confirmDeleteAccount();
    http.expectNone(r => r.url.endsWith('/api/v1/user/me'));
  });
});
