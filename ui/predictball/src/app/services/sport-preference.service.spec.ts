import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { SportPreferenceService } from './sport-preference.service';

const STORAGE_KEY = 'predictball.sport';

describe('SportPreferenceService', () => {
  beforeEach(() => {
    localStorage.removeItem(STORAGE_KEY);
  });

  afterEach(() => {
    localStorage.removeItem(STORAGE_KEY);
  });

  function createService(): SportPreferenceService {
    TestBed.configureTestingModule({
      providers: [provideZonelessChangeDetection()]
    });
    return TestBed.inject(SportPreferenceService);
  }

  it('defaults to football when nothing is stored', () => {
    const service = createService();
    expect(service.sport()).toBe('football');
  });

  it('restores the sport stored in localStorage', () => {
    localStorage.setItem(STORAGE_KEY, 'basketball');
    const service = createService();
    expect(service.sport()).toBe('basketball');
  });

  it('setSport updates the signal and persists to localStorage', () => {
    const service = createService();
    service.setSport('basketball');
    expect(service.sport()).toBe('basketball');
    expect(localStorage.getItem(STORAGE_KEY)).toBe('basketball');
  });

  describe('sportFromUrl', () => {
    let service: SportPreferenceService;

    beforeEach(() => {
      service = createService();
    });

    it('maps basketball pages to basketball', () => {
      expect(service.sportFromUrl('/basketball')).toBe('basketball');
      expect(service.sportFromUrl('/basketball/nba/league/5')).toBe('basketball');
      expect(service.sportFromUrl('/basketball?foo=1')).toBe('basketball');
    });

    it('maps football pages to football', () => {
      expect(service.sportFromUrl('/football')).toBe('football');
      expect(service.sportFromUrl('/football/competition/2001')).toBe('football');
      expect(service.sportFromUrl('/football/competition/2001/league/9')).toBe('football');
    });

    it('returns null for sport-neutral pages', () => {
      expect(service.sportFromUrl('/home')).toBeNull();
      expect(service.sportFromUrl('/competitions')).toBeNull();
      expect(service.sportFromUrl('/profile')).toBeNull();
      expect(service.sportFromUrl('/about')).toBeNull();
    });
  });

  describe('syncFromUrl', () => {
    let service: SportPreferenceService;

    beforeEach(() => {
      service = createService();
    });

    it('updates and persists the preference when landing on a basketball page', () => {
      service.syncFromUrl('/basketball/nba/league/5');
      expect(service.sport()).toBe('basketball');
      expect(localStorage.getItem(STORAGE_KEY)).toBe('basketball');
    });

    it('updates the preference when landing on a football page', () => {
      service.setSport('basketball');
      service.syncFromUrl('/football/competition/2001');
      expect(service.sport()).toBe('football');
      expect(localStorage.getItem(STORAGE_KEY)).toBe('football');
    });

    it('keeps the current preference on sport-neutral pages', () => {
      service.setSport('basketball');
      service.syncFromUrl('/home');
      expect(service.sport()).toBe('basketball');
      expect(localStorage.getItem(STORAGE_KEY)).toBe('basketball');
    });
  });
});
