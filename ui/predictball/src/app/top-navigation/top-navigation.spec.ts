import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Component, provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { NavigationEnd, provideRouter, Router } from '@angular/router';

import { TopNavigation } from './top-navigation';
import { SportPreferenceService } from '../services/sport-preference.service';

@Component({ template: '' })
class StubComponent {}

const BASE = 'https://api.predict-ball.eu';
const STORAGE_KEY = 'predictball.sport';

describe('TopNavigation', () => {
  let fixture: ComponentFixture<TopNavigation>;
  let component: TopNavigation;
  let httpMock: HttpTestingController;
  let router: Router;
  let sportPreference: SportPreferenceService;

  beforeEach(async () => {
    localStorage.removeItem(STORAGE_KEY);
    await TestBed.configureTestingModule({
      imports: [TopNavigation],
      providers: [
        provideZonelessChangeDetection(),
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([
          { path: 'home', component: StubComponent },
          { path: 'basketball', component: StubComponent },
          { path: 'basketball/:compId/league/:id', component: StubComponent },
          { path: 'football/competition/:id', component: StubComponent },
          { path: '**', redirectTo: 'home' }
        ])
      ]
    }).compileComponents();

    fixture = TestBed.createComponent(TopNavigation);
    component = fixture.componentInstance;
    httpMock = TestBed.inject(HttpTestingController);
    router = TestBed.inject(Router);
    sportPreference = TestBed.inject(SportPreferenceService);
    fixture.detectChanges();

    httpMock.expectOne(`${BASE}/sports`).flush([
      { code: 'basketball', name: 'Basketball' },
      { code: 'football', name: 'Football' }
    ]);
  });

  afterEach(() => {
    localStorage.removeItem(STORAGE_KEY);
  });

  function selectorTrigger(): HTMLElement {
    return fixture.nativeElement.querySelector('[aria-label="Select sport"]') as HTMLElement;
  }

  function waitForNavigationEnd(): Promise<void> {
    return new Promise(resolve => {
      const sub = router.events.subscribe(event => {
        if (event instanceof NavigationEnd) {
          sub.unsubscribe();
          resolve();
        }
      });
    });
  }

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('shows the preferred sport on the selector trigger', () => {
    expect(selectorTrigger().textContent).toContain('Football');
  });

  it('lists registered sports in the dropdown', () => {
    selectorTrigger().click();
    fixture.detectChanges();
    const items = Array.from(document.body.querySelectorAll('.cdk-overlay-pane button'));
    const labels = items.map(item => item.textContent || '');
    expect(labels.some(label => label.includes('Basketball'))).toBeTrue();
    expect(labels.some(label => label.includes('Football'))).toBeTrue();
  });

  it('selecting basketball from the dropdown navigates and persists the choice', async () => {
    selectorTrigger().click();
    fixture.detectChanges();
    const basketballItem = Array.from(document.body.querySelectorAll('.cdk-overlay-pane button'))
      .find(item => item.textContent?.includes('Basketball')) as HTMLButtonElement;

    const navigationEnded = waitForNavigationEnd();
    basketballItem.click();
    await navigationEnded;

    expect(router.url).toBe('/basketball');
    expect(sportPreference.sport()).toBe('basketball');
    expect(localStorage.getItem(STORAGE_KEY)).toBe('basketball');
  });

  it('selecting football navigates to the home page', async () => {
    sportPreference.setSport('basketball');
    await component.selectSport('football');
    expect(router.url).toBe('/home');
    expect(localStorage.getItem(STORAGE_KEY)).toBe('football');
  });

  it('follows navigation to basketball pages', async () => {
    await router.navigate(['/basketball/nba/league/5']);
    expect(sportPreference.sport()).toBe('basketball');
    expect(localStorage.getItem(STORAGE_KEY)).toBe('basketball');
  });

  it('follows navigation to football pages', async () => {
    sportPreference.setSport('basketball');
    await router.navigate(['/football/competition/2001']);
    expect(sportPreference.sport()).toBe('football');
    expect(localStorage.getItem(STORAGE_KEY)).toBe('football');
  });

  it('keeps the preference on sport-neutral navigation', async () => {
    sportPreference.setSport('basketball');
    await router.navigate(['/home']);
    expect(sportPreference.sport()).toBe('basketball');
    expect(localStorage.getItem(STORAGE_KEY)).toBe('basketball');
  });
});
