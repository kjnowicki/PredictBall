import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { provideRouter } from '@angular/router';

import { CompetitionsPage } from './competitions-page';

const BASE = 'https://api.predict-ball.eu';

const FOOTBALL_CATALOG = [
  { id: '2001', code: 'PL', name: 'Premier League', sport: 'football', source: { type: 'football-data' } },
  { id: '2002', code: 'DSA', name: 'Bundesliga', sport: 'football', source: { type: 'football-data' } }
];

const BASKETBALL_CATALOG = [
  { id: 'NBA', name: 'NBA', sport: 'basketball', source: { type: 'espn' } }
];

const FOOTBALL_MATCH = {
  id: 501, matchday: 10, stage: 'regular_season',
  homeTeamId: 1, awayTeamId: 2,
  startTime: '2026-12-13T15:00:00Z', status: 'SCHEDULED',
  matchDetails: { homeTeam: {}, awayTeam: {} }
};

const BASKETBALL_GAME = {
  id: 901, gameDay: '2026-12-13', startTime: '2026-12-13T23:00:00Z', status: 'SCHEDULED',
  homeTeam: { id: 10, name: 'Lakers', shortName: 'LAL', abbreviation: 'LAL', logo: '' },
  awayTeam: { id: 20, name: 'Celtics', shortName: 'BOS', abbreviation: 'BOS', logo: '' },
  homeScore: 0, awayScore: 0
};

describe('CompetitionsPage', () => {
  let component: CompetitionsPage;
  let fixture: ComponentFixture<CompetitionsPage>;
  let httpMock: HttpTestingController;

  beforeEach(async () => {
    document.cookie = 'userId=1; path=/';
    await TestBed.configureTestingModule({
      imports: [CompetitionsPage],
      providers: [
        provideZonelessChangeDetection(),
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([])
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(CompetitionsPage);
    component = fixture.componentInstance;
    httpMock = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
  });

  afterEach(() => {
    document.cookie = 'userId=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT';
  });

  function flushInitial(joinedCompIds: (string | number)[]) {
    httpMock.expectOne(`${BASE}/sport/football/scoring-system`).flush({ winnerPoints: 10 });
    httpMock.expectOne(`${BASE}/user/1/leagues`).flush({
      competitions: joinedCompIds.map(id => ({ competitionId: id }))
    });
    httpMock.expectOne(`${BASE}/user/1`).flush({ leagueViewPreferences: {} });
    httpMock.expectOne(`${BASE}/sport/football/competitions`).flush(FOOTBALL_CATALOG);
    httpMock.expectOne(`${BASE}/sport/basketball/competitions`).flush(BASKETBALL_CATALOG);
  }

  function flushJoinedPipelines() {
    httpMock.expectOne(`${BASE}/sport/football/competition/PL/schedule`).flush([FOOTBALL_MATCH]);
    httpMock.expectOne(`${BASE}/user/1/competition/2001/powerups`).flush({ season: '2026', matchdays: [] });
    httpMock.expectOne(`${BASE}/competition/2001/casual-matches`).flush({ casualMatchIds: [], byMatchday: {} });
    httpMock.expectOne(`${BASE}/user/1/competition/2001/predictions`).flush([]);
    httpMock.expectOne(`${BASE}/sport/basketball/competition/NBA/games`).flush({
      competitionId: 'NBA',
      gameDays: [{ gameDay: '2026-12-13', games: [BASKETBALL_GAME] }]
    });
    httpMock.expectOne(`${BASE}/user/1/competition/NBA/predictions`).flush([]);
  }

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('loads joined competitions from the sport-scoped catalogs', () => {
    flushInitial([2001, 'NBA']);
    flushJoinedPipelines();

    expect(component.loading).toBeFalse();
    expect(component.joinedCompetitions.map(c => String(c.id))).toEqual(['2001', 'NBA']);
    expect(component.selectedCompIds).toEqual(['2001', 'NBA']);
  });

  it('builds football tiles and basketball tiles from their own sport pipelines', () => {
    flushInitial([2001, 'NBA']);
    flushJoinedPipelines();

    expect(component.tiles.length).toBe(1);
    expect(component.tiles[0].competitionName).toBe('Premier League');
    expect(String(component.tiles[0].competition.id)).toBe('2001');
    expect(component.tiles[0].competitionCode).toBe('PL');

    expect(component.basketballTiles.length).toBe(1);
    expect(component.basketballTiles[0].competitionId).toBe('NBA');
    expect(component.basketballTiles[0].competitionName).toBe('NBA');
  });

  it('shows an empty calendar when the user has joined no competitions', () => {
    flushInitial([]);

    expect(component.tiles).toEqual([]);
    expect(component.basketballTiles).toEqual([]);
    expect(component.joinedCompetitions).toEqual([]);
    expect(component.loading).toBeFalse();
  });
});
