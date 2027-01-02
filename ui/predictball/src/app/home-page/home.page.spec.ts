import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { provideRouter } from '@angular/router';

import { HomePage } from './home.page';

const BASE = 'https://api.predict-ball.eu';

const FOOTBALL_CATALOG = [
  { id: '2001', code: 'PL', name: 'Premier League', sport: 'football', source: { type: 'football-data' } },
  { id: '2002', code: 'DSA', name: 'Bundesliga', sport: 'football', source: { type: 'football-data' } }
];

const BASKETBALL_CATALOG = [
  { id: 'NBA', name: 'NBA', sport: 'basketball', source: { type: 'espn' } }
];

describe('HomePage', () => {
  let component: HomePage;
  let fixture: ComponentFixture<HomePage>;
  let httpMock: HttpTestingController;

  beforeEach(async () => {
    document.cookie = 'userId=1; path=/';
    await TestBed.configureTestingModule({
      imports: [HomePage],
      providers: [
        provideZonelessChangeDetection(),
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([])
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(HomePage);
    component = fixture.componentInstance;
    httpMock = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
  });

  afterEach(() => {
    document.cookie = 'userId=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT';
  });

  function flushCatalogAndDetails(joinedCompIds: (string | number)[]) {
    httpMock.expectOne(`${BASE}/user/1/leagues`).flush({
      competitions: joinedCompIds.map(id => ({ competitionId: id }))
    });
    httpMock.expectOne(`${BASE}/sport/football/competitions`).flush(FOOTBALL_CATALOG);
    httpMock.expectOne(`${BASE}/sport/basketball/competitions`).flush(BASKETBALL_CATALOG);
    httpMock.expectOne(`${BASE}/competition/2001`).flush({
      id: 2001, code: 'PL', name: 'Premier League',
      currentSeason: { currentMatchday: 10, isRetired: false }
    });
    httpMock.expectOne(`${BASE}/competition/2002`).flush({
      id: 2002, code: 'DSA', name: 'Bundesliga',
      currentSeason: { currentMatchday: 5, isRetired: false }
    });
  }

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('loads football and basketball competitions from the sport-scoped catalog endpoints', () => {
    flushCatalogAndDetails([2001]);

    const premierLeague = component.myCompetitionsData.find(c => String(c.id) === '2001');
    expect(premierLeague).toBeTruthy();
    expect(premierLeague!.sport).toBe('football');
    expect(premierLeague!.currentStage).toBe('Matchday 10');

    const bundesliga = component.allCompetitionsData.find(c => String(c.id) === '2002');
    expect(bundesliga).toBeTruthy();
    expect(bundesliga!.sport).toBe('football');

    const nba = component.allCompetitionsData.find(c => String(c.id) === 'NBA');
    expect(nba).toBeTruthy();
    expect(nba!.sport).toBe('basketball');
  });

  it('enriches joined competitions with league score and rank', () => {
    flushCatalogAndDetails([2001]);

    httpMock.expectOne(`${BASE}/competition/2001/league/0`).flush({
      users: [{ userId: 1, points: 10 }, { userId: 2, points: 30 }]
    });

    const premierLeague = component.myCompetitionsData.find(c => String(c.id) === '2001');
    expect(premierLeague!.playersCount).toBe(2);
    expect(premierLeague!.score).toBe(10);
    expect(premierLeague!.globalRank).toBe(2);
  });

  it('marks joined basketball competitions with the basketball sport', () => {
    flushCatalogAndDetails([2001, 'NBA']);

    const joinedNba = component.myCompetitionsData.find(c => String(c.id) === 'NBA');
    expect(joinedNba).toBeTruthy();
    expect(joinedNba!.sport).toBe('basketball');
    expect(component.allCompetitionsData.find(c => String(c.id) === 'NBA')).toBeUndefined();
  });
});
