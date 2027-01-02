import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { AdminService } from './admin.service';
import { CompetitionEntry } from '../models/competition-entry';

const BASE = 'https://api.predict-ball.eu';

describe('AdminService competition catalog', () => {
  let service: AdminService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideZonelessChangeDetection(), provideHttpClient(), provideHttpClientTesting()]
    });
    service = TestBed.inject(AdminService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('getSupportedCompetitions composes the catalog across all registered sports', () => {
    const footballEntry: CompetitionEntry = { id: '2001', code: 'DSA', name: 'Bundesliga', sport: 'football', source: { type: 'football-data' } };
    const basketballEntry: CompetitionEntry = { id: 'nba', name: 'NBA', sport: 'basketball', source: { type: 'espn', slug: 'nba' } };

    let result: CompetitionEntry[] | undefined;
    service.getSupportedCompetitions().subscribe(res => (result = res));

    const sportsReq = httpMock.expectOne(`${BASE}/sports`);
    expect(sportsReq.request.method).toBe('GET');
    sportsReq.flush([{ code: 'football', name: 'Football' }, { code: 'basketball', name: 'Basketball' }]);

    const footballReq = httpMock.expectOne(`${BASE}/sport/football/competitions`);
    expect(footballReq.request.method).toBe('GET');
    footballReq.flush([footballEntry]);

    const basketballReq = httpMock.expectOne(`${BASE}/sport/basketball/competitions`);
    expect(basketballReq.request.method).toBe('GET');
    basketballReq.flush([basketballEntry]);

    expect(result).toEqual([footballEntry, basketballEntry]);
  });

  it('getSupportedCompetitions emits an empty list when no sports are registered', () => {
    let result: CompetitionEntry[] | undefined;
    service.getSupportedCompetitions().subscribe(res => (result = res));

    const sportsReq = httpMock.expectOne(`${BASE}/sports`);
    sportsReq.flush([]);

    expect(result).toEqual([]);
  });
});
