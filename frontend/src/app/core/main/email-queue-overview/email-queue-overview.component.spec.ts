import { ComponentFixture, TestBed } from '@angular/core/testing';

import { EmailQueueOverviewComponent } from './email-queue-overview.component';
import { MALIS_TEST_IMPORTS, MALIS_TEST_PROVIDERS } from '../../../testing/test-setup';

describe('EmailQueueOverviewComponent', () => {
  let component: EmailQueueOverviewComponent;
  let fixture: ComponentFixture<EmailQueueOverviewComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MALIS_TEST_IMPORTS],
      declarations: [EmailQueueOverviewComponent],
      providers: MALIS_TEST_PROVIDERS,
    })
    .compileComponents();
  });

  beforeEach(() => {
    fixture = TestBed.createComponent(EmailQueueOverviewComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
