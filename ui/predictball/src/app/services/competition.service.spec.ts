import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { CompetitionService } from './competition.service';
import { CompetitionEntry } from '../models/competition-entry';

const BASE = 'https://api.predict-ball.eu';

describe('CompetitionService', () => {
  let service: CompetitionService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideZonelessChangeDetection(), provideHttpClient(), provideHttpClientTesting()]
    });
    service = TestBed.inject(CompetitionService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('getSportCompetitions requests the sport-scoped catalog endpoint', () => {
    const entries: CompetitionEntry[] = [
      { id: '2001', code: 'DSA', name: 'Bundesliga', sport: 'football', source: { type: 'football-data' } },
      { id: '2021', code: 'DSA1', name: 'Premier League', sport: 'football', source: { type: 'football-data' } }
    ];

    let result: CompetitionEntry[] | undefined;
    service.getSportCompetitions('football').subscribe(res => (result = res));

    const req = httpMock.expectOne(`${BASE}/sport/football/competitions`);
    expect(req.request.method).toBe('GET');
    req.flush(entries);

    expect(result).toEqual(entries);
  });

  it('getCompetition requests the kept per-competition detail endpoint', () => {
    service.getCompetition('2001').subscribe();

    const req = httpMock.expectOne(`${BASE}/competition/2001`);
    expect(req.request.method).toBe('GET');
    req.flush({ id: 2001, name: 'Bundesliga', code: 'DSA', type: 'LEAGUE', emblem: '' });
  });
});
