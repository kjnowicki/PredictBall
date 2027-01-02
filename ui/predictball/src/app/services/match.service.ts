import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiService } from './api.service';
import { Match, MatchDetails } from '../models';

@Injectable({
  providedIn: 'root'
})
export class MatchService {
  private api = inject(ApiService);

  getMatchSchedule(sport: string, competitionId: string, season?: string): Observable<Match[]> {
    const query = season ? `?season=${encodeURIComponent(season)}` : '';
    return this.api.get<Match[]>(`sport/${sport}/competition/${competitionId}/schedule${query}`);
  }

  getMatchDetails(matchId: string): Observable<MatchDetails> {
    return this.api.get<MatchDetails>(`match-details/${matchId}`);
  }

  getMatch(sport: string, competitionId: string, matchId: string): Observable<Match> {
    return this.api.get<Match>(`sport/${sport}/competition/${competitionId}/match/${matchId}`);
  }
}
