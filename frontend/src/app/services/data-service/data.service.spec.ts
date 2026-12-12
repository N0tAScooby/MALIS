import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';

import { DataService } from './data.service';

describe('DataService', () => {
  let service: DataService;
  let http: HttpTestingController;

  beforeEach(() => {
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(DataService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('hält Bestellungen nur im Speicher', () => {
    service.setOrders([{ orderid: 3, isclosed: false } as any]);
    service.setOrderState(3, true);
    expect(service.getOrder(3)?.isclosed).toBe(true);
    expect(localStorage.length).toBe(0);
    service.clear();
    expect(service.getOrders()).toBeNull();
  });

  it('lädt eine Bestellung nach einem Reload vom Backend nach', async () => {
    const pending = service.ensureOrder(5, { admin: true });
    http
      .expectOne(r => r.url.endsWith('/api/v1/purchases'))
      .flush([{ orderid: 5 }]);
    expect((await pending)?.orderid).toBe(5);
    // danach aus dem Speicher
    expect((await service.ensureOrder(5, { admin: true }))?.orderid).toBe(5);
  });
});
