import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiService } from './api.service';
import { BasketballCompetition, BasketballGamesResponse } from '../models/basketball';

@Injectable({
  providedIn: 'root'
})
export class BasketballService {
  private api = inject(ApiService);

  getCompetitions(): Observable<BasketballCompetition[]> {
    return this.api.get<BasketballCompetition[]>('sport/basketball/competitions');
  }

  getGames(competitionId: string): Observable<BasketballGamesResponse> {
    return this.api.get<BasketballGamesResponse>(`sport/basketball/competition/${competitionId}/games`);
  }
}
