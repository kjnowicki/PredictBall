import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiService } from './api.service';
import { ScoringSystem } from '../models';

@Injectable({
  providedIn: 'root'
})
export class ScoringSystemService {
  private api = inject(ApiService);

  getScoringSystem(sport: string): Observable<ScoringSystem> {
    return this.api.get<ScoringSystem>(`sport/${sport}/scoring-system`);
  }
}
