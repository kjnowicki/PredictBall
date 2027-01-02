import { Injectable, signal } from '@angular/core';

const STORAGE_KEY = 'predictball.sport';

export const DEFAULT_SPORT = 'football';

@Injectable({
  providedIn: 'root'
})
export class SportPreferenceService {
  private readonly sportSignal = signal<string>(this.loadStoredSport());

  readonly sport = this.sportSignal.asReadonly();

  setSport(sport: string): void {
    this.sportSignal.set(sport);
    this.storeSport(sport);
  }

  syncFromUrl(url: string): void {
    const sport = this.sportFromUrl(url);
    if (sport && sport !== this.sportSignal()) {
      this.setSport(sport);
    }
  }

  // Sport pages are keyed by their URL prefix; sport-neutral pages keep the
  // stored preference untouched.
  sportFromUrl(url: string): string | null {
    const path = url.split('?')[0].split('#')[0];
    if (path === '/basketball' || path.startsWith('/basketball/')) return 'basketball';
    if (path === '/football' || path.startsWith('/football/')) return 'football';
    return null;
  }

  private loadStoredSport(): string {
    if (typeof localStorage !== 'undefined') {
      return localStorage.getItem(STORAGE_KEY) || DEFAULT_SPORT;
    }
    return DEFAULT_SPORT;
  }

  private storeSport(sport: string): void {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(STORAGE_KEY, sport);
    }
  }
}
