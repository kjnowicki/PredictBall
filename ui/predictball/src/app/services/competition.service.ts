import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiService } from './api.service';
import { Competition } from '../models/competition';
import { CompetitionEntry } from '../models/competition-entry';

@Injectable({
  providedIn: 'root'
})
export class CompetitionService {
  private api = inject(ApiService);

  getCompetition(competitionCode: string): Observable<Competition> {
    return this.api.get<Competition>(`competition/${competitionCode}`);
  }

  getSportCompetitions(sport: string): Observable<CompetitionEntry[]> {
    return this.api.get<CompetitionEntry[]>(`sport/${sport}/competitions`);
  }

  getAllCompetitions(): Observable<Competition[]> {
    return this.api.get<Competition[]>('competitions');
  }

  getPredictions(userId: string, compId: string, matchIds: number[]): Observable<any[]> {
    return this.api.post<any[]>(`user/${userId}/competition/${compId}/predictions`, { matchIds });
  }

  savePrediction(userId: string, compId: string, matchId: number, prediction: any): Observable<any> {
    return this.api.put<any>(`user/${userId}/competition/${compId}/prediction/${matchId}`, prediction);
  }

  getPowerups(userId: string, compId: string): Observable<any> {
    return this.api.get<any>(`user/${userId}/competition/${compId}/powerups`);
  }

  savePowerups(userId: string, compId: string, data: any): Observable<any> {
    return this.api.put<any>(`user/${userId}/competition/${compId}/powerups`, data);
  }
}