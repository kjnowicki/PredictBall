import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { MatchService } from './match.service';

const BASE = 'https://api.predict-ball.eu';

describe('MatchService', () => {
  let service: MatchService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideZonelessChangeDetection(), provideHttpClient(), provideHttpClientTesting()]
    });
    service = TestBed.inject(MatchService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('getMatchSchedule requests the sport-scoped schedule endpoint', () => {
    service.getMatchSchedule('football', '2001').subscribe();

    const req = httpMock.expectOne(`${BASE}/sport/football/competition/2001/schedule`);
    expect(req.request.method).toBe('GET');
    req.flush([]);
  });

  it('getMatchSchedule appends the season query when provided', () => {
    service.getMatchSchedule('football', '2001', '2024').subscribe();

    const req = httpMock.expectOne(`${BASE}/sport/football/competition/2001/schedule?season=2024`);
    expect(req.request.method).toBe('GET');
    req.flush([]);
  });

  it('getMatch requests the sport-scoped match endpoint', () => {
    service.getMatch('football', '2001', '42').subscribe();

    const req = httpMock.expectOne(`${BASE}/sport/football/competition/2001/match/42`);
    expect(req.request.method).toBe('GET');
    req.flush({});
  });

  it('getMatchDetails keeps the shared endpoint', () => {
    service.getMatchDetails('42').subscribe();

    const req = httpMock.expectOne(`${BASE}/match-details/42`);
    expect(req.request.method).toBe('GET');
    req.flush({});
  });
});
