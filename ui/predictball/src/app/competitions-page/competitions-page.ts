import { Component, OnInit, OnDestroy, inject, ChangeDetectorRef, PLATFORM_ID } from '@angular/core';
import { CommonModule, DOCUMENT, isPlatformBrowser } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, RouterModule } from '@angular/router';
import { MatCardModule } from '@angular/material/card';
import { MatIconModule } from '@angular/material/icon';
import { MatButtonModule } from '@angular/material/button';
import { MatTooltipModule } from '@angular/material/tooltip';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatSelectModule } from '@angular/material/select';
import { CompetitionService } from '../services/competition.service';
import { MatchService } from '../services/match.service';
import { PredictionService } from '../services/prediction.service';
import { PredictionLeagueService } from '../services/prediction-league.service';
import { ScoringSystemService } from '../services/scoring-system.service';
import { UserService } from '../services/user.service';
import { BasketballService } from '../services/basketball.service';
import { CompetitionEntry } from '../models/competition-entry';
import { BasketballCompetition, BasketballGame } from '../models/basketball';
import { Match } from '../models';
import { PredictionTileComponent } from '../prediction-tile-component/prediction.tile.component';
import { forkJoin, of } from 'rxjs';
import { catchError, map, switchMap } from 'rxjs/operators';

export interface JoinedMatchTile {
  match: Match;
  competition: CompetitionEntry;
  competitionName: string;
  competitionCode: string;
  prediction?: any;
  availablePowerups?: any;
  powerupsData?: any;
  isMatchOfTheWeek: boolean;
  rawSelectedMatchdayMatchesCount: number;
}

export interface BasketballTile {
  game: BasketballGame;
  competitionId: string;
  competitionName: string;
  prediction?: any;
}

@Component({
  selector: 'app-competitions-page',
  imports: [
    CommonModule,
    FormsModule,
    RouterModule,
    MatCardModule,
    MatIconModule,
    MatButtonModule,
    MatTooltipModule,
    MatFormFieldModule,
    MatSelectModule,
    PredictionTileComponent
  ],
  templateUrl: './competitions-page.html',
  styleUrl: './competitions-page.css',
})
export class CompetitionsPage implements OnInit, OnDestroy {
  tiles: JoinedMatchTile[] = [];
  basketballTiles: BasketballTile[] = [];
  joinedCompetitions: { id: string | number; name: string; code: string }[] = [];
  selectedCompIds: string[] = [];

  futureDaysToShow = 3;
  loading = true;
  scoringSystem: any = null;
  basketballScoringSystem: any = null;

  currentTime: Date = new Date();
  timeZoneString: string = '';
  private timeInterval: any;

  private competitionService = inject(CompetitionService);
  private matchService = inject(MatchService);
  private predictionService = inject(PredictionService);
  private leagueService = inject(PredictionLeagueService);
  private scoringSystemService = inject(ScoringSystemService);
  private userService = inject(UserService);
  private basketballService = inject(BasketballService);
  private document = inject(DOCUMENT);
  private cdr = inject(ChangeDetectorRef);
  private router = inject(Router);
  private platformId = inject(PLATFORM_ID);
  private userId: string | null = null;

  ngOnInit() {
    const offset = -new Date().getTimezoneOffset();
    const sign = offset >= 0 ? '+' : '-';
    const absOffset = Math.abs(offset);
    const hours = Math.floor(absOffset / 60);
    const minutes = absOffset % 60;
    this.timeZoneString = offset === 0 ? 'UTC' : `UTC${sign}${hours}${minutes > 0 ? ':' + minutes.toString().padStart(2, '0') : ''}`;

    if (isPlatformBrowser(this.platformId)) {
      this.timeInterval = setInterval(() => {
        this.currentTime = new Date();
        this.cdr.detectChanges();
      }, 1000);

      const cookies = this.document.cookie.split(';');
      for (const cookie of cookies) {
        const [key, value] = cookie.split('=', 2).map(c => c.trim());
        if (key === 'userId') {
          this.userId = value ? decodeURIComponent(value).replace(/^"|"$/g, '') : null;
          break;
        }
      }
    }

    if (!this.userId) {
      console.warn('User is not authenticated.');
      this.loading = false;
      return;
    }

    this.scoringSystemService.getScoringSystem('football').subscribe({
      next: sys => {
        this.scoringSystem = sys;
      },
      error: err => console.error('Error fetching football scoring system:', err)
    });

    this.scoringSystemService.getScoringSystem('basketball').subscribe({
      next: sys => {
        this.basketballScoringSystem = sys;
      },
      error: err => console.error('Error fetching basketball scoring system:', err)
    });

    this.loadJoinedCalendar();
  }

  ngOnDestroy(): void {
    if (this.timeInterval) {
      clearInterval(this.timeInterval);
    }
  }

  loadJoinedCalendar() {
    if (!this.userId) return;

    forkJoin({
      userLeagues: this.userService.getYourLeagues(this.userId).pipe(catchError(() => of(null))),
      user: this.userService.getUser(this.userId).pipe(catchError(() => of(null))),
      footballEntries: this.competitionService.getSportCompetitions('football').pipe(catchError(() => of([] as CompetitionEntry[]))),
      basketballComps: this.basketballService.getCompetitions().pipe(catchError(() => of([] as BasketballCompetition[])))
    }).subscribe({
      next: ({ userLeagues, user, footballEntries, basketballComps }) => {
      const userPrefs = user?.leagueViewPreferences || {};
      const myCompIds = new Set((userLeagues?.competitions || []).map(c => c.competitionId.toString()));
      if (myCompIds.size === 0) {
        this.tiles = [];
        this.basketballTiles = [];
        this.joinedCompetitions = [];
        this.selectedCompIds = [];
        this.loading = false;
        this.cdr.detectChanges();
        return;
      }

      // Membership in each sport's catalog decides the sport, not the id shape.
      const joinedComps = footballEntries.filter(c => myCompIds.has(c.id.toString()));
      const joinedBasketballComps = (basketballComps || []).filter(c => myCompIds.has(c.id.toString()));

      if (joinedComps.length === 0 && joinedBasketballComps.length === 0) {
        this.tiles = [];
        this.basketballTiles = [];
        this.joinedCompetitions = [];
        this.selectedCompIds = [];
        this.loading = false;
        this.cdr.detectChanges();
        return;
      }

      this.joinedCompetitions = [
        ...joinedComps.map(c => ({ id: c.id, name: c.name, code: c.code ?? String(c.id) })),
        ...joinedBasketballComps.map(c => ({ id: c.id, name: c.name, code: c.id }))
      ];
      this.selectedCompIds = this.joinedCompetitions.map(c => c.id.toString());

      const compRequests = joinedComps.map(comp => {
        return forkJoin({
          comp: of(comp),
          matches: this.matchService.getMatchSchedule('football', comp.code ?? String(comp.id)).pipe(
            catchError(() => of([] as Match[])),
            map(res => Array.isArray(res) ? res : [])
          ),
          powerups: this.competitionService.getPowerups(this.userId!, comp.id.toString()).pipe(
            catchError(() => of({ season: '2024', matchdays: [] }))
          ),
          casualData: this.leagueService.getCasualMatches(comp.id).pipe(
            catchError(() => of({ casualMatchIds: [], byMatchday: {} }))
          )
        }).pipe(
          switchMap(({ comp, matches, powerups, casualData }: { comp: CompetitionEntry, matches: Match[], powerups: any, casualData: any }) => {
            if (matches.length === 0) {
              return of({ comp, matches, predictions: {}, powerups, casualMatchIds: new Set<number>() });
            }
            const matchIds = matches.map((m: Match) => m.id);
            return this.competitionService.getPredictions(this.userId!, comp.id.toString(), matchIds).pipe(
              catchError(() => of([])),
              map(preds => {
                const predictionsMap: { [matchId: number]: any } = {};
                if (Array.isArray(preds)) {
                  preds.forEach((p: any) => predictionsMap[p.matchId] = p);
                }
                return {
                  comp,
                  matches,
                  predictions: predictionsMap,
                  powerups: powerups || { season: '2024', matchdays: [] },
                  casualMatchIds: new Set(casualData?.casualMatchIds || [])
                };
              })
            );
          })
        );
      });

      const basketballRequests = joinedBasketballComps.map(comp => {
        return this.basketballService.getGames(comp.id).pipe(
          catchError(() => of(null)),
          switchMap(res => {
            const gameDays = res?.gameDays || [];
            const matchIds = gameDays.flatMap((d: any) => d.games.map((g: any) => g.id));
            if (matchIds.length === 0) {
              return of({ comp, gameDays: [] as any[], predictions: [] as any[] });
            }
            return this.competitionService.getPredictions(this.userId!, comp.id, matchIds).pipe(
              catchError(() => of([] as any[])),
              map(predictions => ({ comp, gameDays, predictions: Array.isArray(predictions) ? predictions : [] }))
            );
          })
        );
      });

      forkJoin({
        football: compRequests.length > 0 ? forkJoin(compRequests) : of([]),
        basketball: basketballRequests.length > 0 ? forkJoin(basketballRequests) : of([])
      }).subscribe(({ football, basketball }) => {
        const allTiles: JoinedMatchTile[] = [];

        football.forEach(({ comp, matches, predictions, powerups, casualMatchIds }: any) => {
          const powerupsData = powerups && powerups.matchdays ? powerups : { season: '2024', matchdays: [] };
          const pref = userPrefs[comp.id.toString()] ?? (comp.code ? userPrefs[comp.code] : undefined);
          const viewOnlyCasual = pref !== undefined ? !!pref : false;

          matches.forEach((match: Match) => {
            if (match.homeTeamId === 0 || match.awayTeamId === 0) {
              return;
            }

            const isMotw = casualMatchIds.has(match.id);
            if (viewOnlyCasual && !isMotw) {
              return;
            }

            const matchdayKey = match.matchday > 0 ? match.matchday : match.stage;
            let mdPowerups = powerupsData.matchdays.find((m: any) => m.matchdayNumber === matchdayKey);
            if (!mdPowerups) {
              mdPowerups = { matchdayNumber: matchdayKey, doubleScorerMatchId: 0, doubleScorerId: 0, tripleScoreMatchId: 0, reversalMatchId: 0 };
              powerupsData.matchdays.push(mdPowerups);
            }

            const groupMatchesCount = matches.filter((m: Match) => (m.matchday > 0 ? m.matchday : m.stage) === matchdayKey).length;

            allTiles.push({
              match,
              competition: comp,
              competitionName: comp.name,
              competitionCode: comp.code ?? String(comp.id),
              prediction: predictions[match.id],
              availablePowerups: mdPowerups,
              powerupsData,
              isMatchOfTheWeek: isMotw,
              rawSelectedMatchdayMatchesCount: groupMatchesCount
            });
          });
        });

        const bbTiles: BasketballTile[] = [];
        basketball.forEach(({ comp, gameDays, predictions }: any) => {
          const predictionsMap: { [matchId: number]: any } = {};
          (predictions || []).forEach((p: any) => { predictionsMap[p.matchId] = p; });
          (gameDays || []).forEach((day: any) => {
            (day.games || []).forEach((game: BasketballGame) => {
              bbTiles.push({
                game,
                competitionId: comp.id,
                competitionName: comp.name,
                prediction: predictionsMap[game.id]
              });
            });
          });
        });

        allTiles.sort((a, b) => new Date(a.match.startTime).getTime() - new Date(b.match.startTime).getTime());
        bbTiles.sort((a, b) => new Date(a.game.startTime).getTime() - new Date(b.game.startTime).getTime());

        this.tiles = allTiles;
        this.basketballTiles = bbTiles;
        this.loading = false;
        this.cdr.detectChanges();
      });
      },
      error: (err) => {
        console.error('Error loading calendar:', err);
        this.loading = false;
        this.cdr.detectChanges();
      }
    });
  }

  get dateRangeString(): string {
    const now = new Date();
    const yesterday = new Date(now);
    yesterday.setDate(yesterday.getDate() - 1);
    yesterday.setHours(0, 0, 0, 0);

    const futureLimit = new Date(now);
    futureLimit.setDate(futureLimit.getDate() + this.futureDaysToShow);
    futureLimit.setHours(23, 59, 59, 999);

    const formatOpts: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'short' };
    const startStr = yesterday.toLocaleDateString('en-GB', formatOpts);
    const endStr = futureLimit.toLocaleDateString('en-GB', formatOpts);
    const yearStr = futureLimit.getFullYear();

    return `${startStr} – ${endStr} ${yearStr}`;
  }

  get visibleTiles(): JoinedMatchTile[] {
    const now = new Date();
    const yesterday = new Date(now);
    yesterday.setDate(yesterday.getDate() - 1);
    yesterday.setHours(0, 0, 0, 0);

    const futureLimit = new Date(now);
    futureLimit.setDate(futureLimit.getDate() + this.futureDaysToShow);
    futureLimit.setHours(23, 59, 59, 999);

    const compFiltered = this.tiles.filter(t =>
      this.selectedCompIds.length === 0 || this.selectedCompIds.includes(t.competition.id.toString())
    );

    return compFiltered.filter(t => {
      const mTime = new Date(t.match.startTime);
      return mTime >= yesterday && mTime <= futureLimit;
    });
  }

  get visibleBasketballTiles(): BasketballTile[] {
    const now = new Date();
    const yesterday = new Date(now);
    yesterday.setDate(yesterday.getDate() - 1);
    yesterday.setHours(0, 0, 0, 0);

    const futureLimit = new Date(now);
    futureLimit.setDate(futureLimit.getDate() + this.futureDaysToShow);
    futureLimit.setHours(23, 59, 59, 999);

    return this.basketballTiles
      .filter(t => this.selectedCompIds.length === 0 || this.selectedCompIds.includes(t.competitionId))
      .filter(t => {
        const gTime = new Date(t.game.startTime);
        return gTime >= yesterday && gTime <= futureLimit;
      });
  }

  get hasMoreMatches(): boolean {
    const now = new Date();
    const futureLimit = new Date(now);
    futureLimit.setDate(futureLimit.getDate() + this.futureDaysToShow);
    futureLimit.setHours(23, 59, 59, 999);

    const compFiltered = this.tiles.filter(t =>
      this.selectedCompIds.length === 0 || this.selectedCompIds.includes(t.competition.id.toString())
    );

    const bbFiltered = this.basketballTiles.filter(t =>
      this.selectedCompIds.length === 0 || this.selectedCompIds.includes(t.competitionId)
    );

    return compFiltered.some(t => new Date(t.match.startTime) > futureLimit)
      || bbFiltered.some(t => new Date(t.game.startTime) > futureLimit);
  }

  get winnerPoints(): number {
    return this.basketballScoringSystem?.winnerPoints ?? this.basketballScoringSystem?.result ?? 0;
  }

  isFinishedGame(game: BasketballGame): boolean {
    return game.status === 'FINISHED';
  }

  isLiveGame(game: BasketballGame): boolean {
    return game.status === 'LIVE';
  }

  isGameLocked(game: BasketballGame): boolean {
    return game.status !== 'SCHEDULED' || new Date(game.startTime).getTime() <= Date.now();
  }

  actualWinnerOf(game: BasketballGame): number {
    if (game.homeScore > game.awayScore) return game.homeTeam.id;
    if (game.awayScore > game.homeScore) return game.awayTeam.id;
    return 0;
  }

  predictedWinnerOf(tile: BasketballTile): number {
    return tile.prediction ? tile.prediction.winner || 0 : 0;
  }

  wasPickCorrect(tile: BasketballTile): boolean {
    const winner = this.predictedWinnerOf(tile);
    return winner !== 0 && winner === this.actualWinnerOf(tile.game);
  }

  pickWinner(tile: BasketballTile, teamId: number): void {
    if (!this.userId || this.isGameLocked(tile.game)) return;

    this.competitionService.savePrediction(this.userId, tile.competitionId, tile.game.id, {
      userId: parseInt(this.userId, 10),
      matchId: tile.game.id,
      winner: teamId
    }).subscribe({
      next: saved => {
        tile.prediction = { ...(tile.prediction || {}), ...(saved || {}), matchId: tile.game.id };
        this.cdr.detectChanges();
      },
      error: err => console.error('Error saving basketball prediction:', err)
    });
  }

  loadMore() {
    this.futureDaysToShow += 7;
    this.cdr.detectChanges();
  }

  onCompFilterChange() {
    this.cdr.detectChanges();
  }

  onPredictionChanged(tile: JoinedMatchTile, predictionData: any) {
    if (!this.userId || !tile.competition || !tile.competition.id) return;

    const matchId = tile.match.id;
    const matchdayKey = tile.match.matchday > 0 ? tile.match.matchday : tile.match.stage;

    let targetMatchdayPowerups = tile.powerupsData?.matchdays?.find((m: any) => m.matchdayNumber === matchdayKey);
    if (!targetMatchdayPowerups && tile.powerupsData) {
      targetMatchdayPowerups = { matchdayNumber: matchdayKey, doubleScorerMatchId: 0, doubleScorerId: 0, tripleScoreMatchId: 0, reversalMatchId: 0 };
      tile.powerupsData.matchdays.push(targetMatchdayPowerups);
    }

    const oldPrediction = tile.prediction;
    let oldPowerup = null;
    if (targetMatchdayPowerups) {
      if (targetMatchdayPowerups.doubleScorerMatchId === matchId) oldPowerup = 'doubleScorer';
      else if (targetMatchdayPowerups.tripleScoreMatchId === matchId) oldPowerup = 'tripleScore';
      else if (targetMatchdayPowerups.reversalMatchId === matchId) oldPowerup = 'reversal';
    }
    const newPowerup = predictionData.powerup;
    const newDoubleScorerId = predictionData.doubleScorerId || 0;

    const powerupChanged = oldPowerup !== newPowerup;
    const doubleScorerChanged = newPowerup === 'doubleScorer' && targetMatchdayPowerups && targetMatchdayPowerups.doubleScorerId !== newDoubleScorerId;

    if (powerupChanged || doubleScorerChanged) {
      const updatedPowerups = { ...targetMatchdayPowerups };

      if (powerupChanged) {
        if (oldPowerup === 'doubleScorer') { updatedPowerups.doubleScorerMatchId = 0; updatedPowerups.doubleScorerId = 0; }
        if (oldPowerup === 'tripleScore') updatedPowerups.tripleScoreMatchId = 0;
        if (oldPowerup === 'reversal') updatedPowerups.reversalMatchId = 0;

        if (newPowerup === 'doubleScorer') { updatedPowerups.doubleScorerMatchId = matchId; updatedPowerups.doubleScorerId = newDoubleScorerId; }
        if (newPowerup === 'tripleScore') updatedPowerups.tripleScoreMatchId = matchId;
        if (newPowerup === 'reversal') updatedPowerups.reversalMatchId = matchId;
      } else if (doubleScorerChanged) {
        updatedPowerups.doubleScorerId = newDoubleScorerId;
      }

      tile.availablePowerups = updatedPowerups;
      if (tile.powerupsData && tile.powerupsData.matchdays) {
        const mdIndex = tile.powerupsData.matchdays.findIndex((m: any) => m.matchdayNumber === matchdayKey);
        if (mdIndex > -1) {
          tile.powerupsData.matchdays[mdIndex] = updatedPowerups;
        }
      }

      this.competitionService.savePowerups(this.userId, tile.competition.id.toString(), tile.powerupsData).subscribe({
        error: err => console.error('Failed to save powerups:', err)
      });
    }

    const prediction = {
      ...oldPrediction,
      matchId: matchId,
      userId: parseInt(this.userId, 10),
      homeScore: predictionData.homeScore,
      awayScore: predictionData.awayScore,
      scorerId: predictionData.scorerId,
      powerup: predictionData.powerup,
      doubleScorerId: predictionData.doubleScorerId
    };

    this.competitionService.savePrediction(this.userId, tile.competition.id.toString(), matchId, prediction).subscribe({
      next: (saved) => {
        if (saved) {
          saved.powerup = prediction.powerup;
          tile.prediction = saved;
        } else {
          tile.prediction = prediction;
        }
        this.cdr.detectChanges();
      },
      error: err => console.error('Error saving prediction:', err)
    });
  }
}
