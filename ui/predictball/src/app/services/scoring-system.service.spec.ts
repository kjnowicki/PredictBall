import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ScoringSystemService } from './scoring-system.service';

const BASE = 'https://api.predict-ball.eu';

describe('ScoringSystemService', () => {
  let service: ScoringSystemService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideZonelessChangeDetection(), provideHttpClient(), provideHttpClientTesting()]
    });
    service = TestBed.inject(ScoringSystemService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('getScoringSystem requests the sport-scoped scoring config', () => {
    service.getScoringSystem('basketball').subscribe();

    const req = httpMock.expectOne(`${BASE}/sport/basketball/scoring-system`);
    expect(req.request.method).toBe('GET');
    req.flush({});
  });
});
