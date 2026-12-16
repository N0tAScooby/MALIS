import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatTableModule } from '@angular/material/table';
import { MatCardModule } from '@angular/material/card';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { provideHttpClientTesting } from '@angular/common/http/testing';

import { UserLinkingComponent } from './user-linking.component';
import { RoleLabelPipe, TPipe } from 'src/app/i18n/i18n';
import { MessageService } from 'src/app/services/message-service/message.service';
import {
  provideHttpClient,
  withInterceptorsFromDi,
  withXhr,
} from '@angular/common/http';

describe('UserLinkingComponent', () => {
  let component: UserLinkingComponent;
  let fixture: ComponentFixture<UserLinkingComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      declarations: [UserLinkingComponent],
      imports: [
        MatTableModule,
        MatCardModule,
        MatButtonModule,
        MatIconModule,
        TPipe,
        RoleLabelPipe,
      ],
      providers: [
        MessageService,
        provideHttpClient(withXhr(), withInterceptorsFromDi()),
        provideHttpClientTesting(),
      ],
    }).compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(UserLinkingComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
