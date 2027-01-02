import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { BasketballService } from './basketball.service';

const BASE = 'https://api.predict-ball.eu';

describe('BasketballService', () => {
  let service: BasketballService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideZonelessChangeDetection(), provideHttpClient(), provideHttpClientTesting()]
    });
    service = TestBed.inject(BasketballService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('getCompetitions requests the sport-scoped basketball catalog', () => {
    service.getCompetitions().subscribe();

    const req = httpMock.expectOne(`${BASE}/sport/basketball/competitions`);
    expect(req.request.method).toBe('GET');
    req.flush([{ id: 'nba', name: 'NBA', sport: 'basketball' }]);
  });

  it('getGames requests the sport-scoped basketball games endpoint', () => {
    service.getGames('nba').subscribe();

    const req = httpMock.expectOne(`${BASE}/sport/basketball/competition/nba/games`);
    expect(req.request.method).toBe('GET');
    req.flush({ competitionId: 'nba', gameDays: [] });
  });
});
