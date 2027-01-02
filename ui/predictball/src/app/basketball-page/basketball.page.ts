import { Component, OnInit, OnDestroy, ChangeDetectorRef, inject, PLATFORM_ID } from '@angular/core';
import { CommonModule, DOCUMENT, DatePipe, isPlatformBrowser } from '@angular/common';
import { Router, RouterModule } from '@angular/router';
import { MatCardModule } from '@angular/material/card';
import { MatListModule } from '@angular/material/list';
import { MatTabsModule } from '@angular/material/tabs';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatSelectModule } from '@angular/material/select';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { FormsModule } from '@angular/forms';
import { interval, Subscription } from 'rxjs';
import { BasketballService } from '../services/basketball.service';
import { CompetitionService } from '../services/competition.service';
import { PredictionLeagueService } from '../services/prediction-league.service';
import { ScoringSystemService } from '../services/scoring-system.service';
import { BasketballCompetition, BasketballGame, BasketballGameDay } from '../models/basketball';
import { ScoringSystem } from '../models';

@Component({
  selector: 'app-basketball-page',
  imports: [
    CommonModule,
    DatePipe,
    MatCardModule,
    MatListModule,
    MatTabsModule,
    MatButtonModule,
    MatIconModule,
    MatSelectModule,
    MatFormFieldModule,
    MatInputModule,
    FormsModule,
    RouterModule
  ],
  templateUrl: './basketball.page.html',
  styleUrl: './basketball.page.css',
})
export class BasketballPage implements OnInit, OnDestroy {
  competitions: BasketballCompetition[] = [];
  selectedCompetition: string = '';
  gameDays: BasketballGameDay[] = [];
  predictions: Record<number, any> = {};
  winnerPoints: number = 0;

  yourLeagues: any[] = [];
  joinCode: string = '';
  newLeagueName: string = '';
  isCreatingLeague: boolean = false;
  isJoiningGlobal: boolean = false;

  userId: string | null = null;
  loading: boolean = true;
  loadError: string = '';
  leagueError: string = '';
  saveError: string = '';

  private refreshSub: Subscription | null = null;

  private document = inject(DOCUMENT);
  private platformId = inject(PLATFORM_ID);
  private router = inject(Router);
  private basketballService = inject(BasketballService);
  private competitionService = inject(CompetitionService);
  private predictionLeagueService = inject(PredictionLeagueService);
  private scoringSystemService = inject(ScoringSystemService);
  private cdr = inject(ChangeDetectorRef);

  ngOnInit(): void {
    if (isPlatformBrowser(this.platformId)) {
      const cookies = this.document.cookie.split(';');
      for (const cookie of cookies) {
        const [key, value] = cookie.split('=', 2).map(c => c.trim());
        if (key === 'userId') {
          this.userId = value ? decodeURIComponent(value).replace(/^"|"$/g, '') : null;
          break;
        }
      }
    }

    this.scoringSystemService.getScoringSystem('basketball').subscribe({
      next: (sys: ScoringSystem) => {
        this.winnerPoints = sys.winnerPoints ?? sys.result ?? 0;
        this.cdr.detectChanges();
      },
      error: () => {}
    });

    this.basketballService.getCompetitions().subscribe({
      next: comps => {
        this.competitions = Array.isArray(comps) ? comps : [];
        if (this.competitions.length > 0) {
          this.selectedCompetition = this.competitions[0].id;
          this.loadGames();
          this.loadLeagues();
        } else {
          this.loading = false;
          this.cdr.detectChanges();
        }
      },
      error: err => {
        console.error('Error loading basketball competitions:', err);
        this.loading = false;
        this.loadError = 'Unable to load basketball competitions.';
        this.cdr.detectChanges();
      }
    });

    if (isPlatformBrowser(this.platformId)) {
      this.refreshSub = interval(60000).subscribe(() => this.loadGames(true));
    }
  }

  ngOnDestroy(): void {
    if (this.refreshSub) {
      this.refreshSub.unsubscribe();
    }
  }

  onCompetitionChange(): void {
    this.gameDays = [];
    this.predictions = {};
    this.loadGames();
    this.loadLeagues();
  }

  loadGames(silent: boolean = false): void {
    if (!this.selectedCompetition) return;
    if (!silent) {
      this.loading = true;
      this.loadError = '';
    }
    this.basketballService.getGames(this.selectedCompetition).subscribe({
      next: res => {
        this.gameDays = res.gameDays || [];
        this.loading = false;
        this.loadPredictions();
        this.cdr.detectChanges();
      },
      error: err => {
        console.error('Error loading basketball games:', err);
        this.loading = false;
        if (!silent) {
          this.loadError = 'Unable to load games for this league right now.';
        }
        this.cdr.detectChanges();
      }
    });
  }

  loadPredictions(): void {
    if (!this.userId) return;
    const matchIds: number[] = [];
    for (const day of this.gameDays) {
      for (const g of day.games) {
        matchIds.push(g.id);
      }
    }
    if (matchIds.length === 0) return;
    this.competitionService.getPredictions(this.userId, this.selectedCompetition, matchIds).subscribe({
      next: preds => {
        this.predictions = {};
        if (preds && Array.isArray(preds)) {
          for (const p of preds) {
            this.predictions[p.matchId] = p;
          }
        }
        this.cdr.detectChanges();
      },
      error: err => console.error('Error loading predictions:', err)
    });
  }

  isFinished(game: BasketballGame): boolean {
    return game.status === 'FINISHED';
  }

  isLive(game: BasketballGame): boolean {
    return game.status === 'LIVE';
  }

  isLocked(game: BasketballGame): boolean {
    return game.status !== 'SCHEDULED' || new Date(game.startTime).getTime() <= Date.now();
  }

  actualWinner(game: BasketballGame): number {
    if (game.homeScore > game.awayScore) return game.homeTeam.id;
    if (game.awayScore > game.homeScore) return game.awayTeam.id;
    return 0;
  }

  predictedWinner(game: BasketballGame): number {
    const p = this.predictions[game.id];
    return p ? p.winner || 0 : 0;
  }

  wasCorrect(game: BasketballGame): boolean {
    const winner = this.predictedWinner(game);
    return winner !== 0 && winner === this.actualWinner(game);
  }

  pickWinner(game: BasketballGame, teamId: number): void {
    if (!this.userId || this.isLocked(game)) return;
    this.saveError = '';
    this.competitionService.savePrediction(this.userId, this.selectedCompetition, game.id, {
      userId: parseInt(this.userId, 10),
      matchId: game.id,
      winner: teamId
    }).subscribe({
      next: saved => {
        this.predictions[game.id] = { ...this.predictions[game.id], ...saved, matchId: game.id };
        this.cdr.detectChanges();
      },
      error: err => {
        console.error('Error saving prediction:', err);
        this.saveError = 'Failed to save your pick. The game may have started.';
        this.cdr.detectChanges();
      }
    });
  }

  formatGameDay(day: string): string {
    // gameDay is a US Eastern calendar date; parse as UTC noon to avoid shifting.
    const d = new Date(day + 'T12:00:00Z');
    return d.toLocaleDateString(undefined, { weekday: 'short', month: 'short', day: 'numeric', timeZone: 'UTC' });
  }

  isToday(day: string): boolean {
    const now = new Date();
    const today = new Date(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()));
    const [y, m, d] = day.split('-').map(Number);
    return today.getUTCFullYear() === y && today.getUTCMonth() === m - 1 && today.getUTCDate() === d;
  }

  leaguePath(leagueId: any): any[] {
    return ['/basketball', this.selectedCompetition, 'league', leagueId];
  }

  // --- Leagues ---

  loadLeagues(): void {
    if (!this.userId || !this.selectedCompetition) return;
    this.predictionLeagueService.getCompetitionLeagues(this.selectedCompetition, this.userId).subscribe({
      next: res => {
        this.leagueError = '';
        this.yourLeagues = res.yourLeagues || [];
        this.cdr.detectChanges();
      },
      error: err => {
        console.error('Error loading leagues:', err);
        this.yourLeagues = [];
        this.cdr.detectChanges();
      }
    });
  }

  joinGlobalLeague(): void {
    if (!this.userId || !this.selectedCompetition) return;
    this.isJoiningGlobal = true;
    this.predictionLeagueService.joinGlobalLeague(this.selectedCompetition, this.userId).subscribe({
      next: () => {
        this.isJoiningGlobal = false;
        this.loadLeagues();
        this.cdr.detectChanges();
      },
      error: err => {
        console.error('Error joining global league:', err);
        this.isJoiningGlobal = false;
        this.cdr.detectChanges();
      }
    });
  }

  joinByCode(): void {
    if (!this.joinCode.trim() || !this.userId || !this.selectedCompetition) return;
    this.predictionLeagueService.joinLeagueByCode(this.selectedCompetition, this.userId, this.joinCode.trim()).subscribe({
      next: () => {
        this.joinCode = '';
        this.loadLeagues();
        this.cdr.detectChanges();
      },
      error: err => {
        console.error('Error joining league by code:', err);
        this.cdr.detectChanges();
      }
    });
  }

  createLeague(): void {
    if (!this.newLeagueName.trim() || !this.userId || !this.selectedCompetition) return;
    this.isCreatingLeague = true;
    this.predictionLeagueService.createPredictionLeague(this.selectedCompetition, this.userId, this.newLeagueName.trim()).subscribe({
      next: newLeague => {
        this.isCreatingLeague = false;
        this.newLeagueName = '';
        this.router.navigate(this.leaguePath(newLeague.id)).catch(err => console.error('Navigation error:', err));
      },
      error: () => {
        this.isCreatingLeague = false;
        this.cdr.detectChanges();
      }
    });
  }
}
