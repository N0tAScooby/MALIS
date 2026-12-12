import { TestBed } from '@angular/core/testing';

import { OrderCanDeactivateGuard } from './order-can-deactivate.guard';

describe('OrderCanDeactivateGuard', () => {
  let guard: OrderCanDeactivateGuard;

  beforeEach(() => {
    TestBed.configureTestingModule({});
    guard = TestBed.inject(OrderCanDeactivateGuard);
  });

  it('should be created', () => {
    expect(guard).toBeTruthy();
  });
});
