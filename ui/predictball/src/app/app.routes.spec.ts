import { Component, inject, provideZonelessChangeDetection } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router, Routes } from '@angular/router';
import { RouterTestingHarness, RouterTestingModule } from '@angular/router/testing';
import { authGuard, routes } from './app.routes';

@Component({ selector: 'app-home-stub', template: '' })
class HomeStubComponent {}

@Component({ selector: 'app-football-stub', template: '' })
class FootballStubComponent {
  private route = inject(ActivatedRoute);
  get id(): string | null {
    return this.route.snapshot.paramMap.get('id');
  }
}

@Component({ selector: 'app-league-stub', template: '' })
class LeagueStubComponent {
  private route = inject(ActivatedRoute);
  get compId(): string | null {
    return this.route.snapshot.paramMap.get('compId');
  }
  get id(): string | null {
    return this.route.snapshot.paramMap.get('id');
  }
  get season(): string | null {
    return this.route.snapshot.queryParamMap.get('season');
  }
}

describe('app.routes', () => {
  describe('route table', () => {
    const find = (path: string): any => routes.find((r: any) => r.path === path);

    it('moves football pages into the /football subspace', () => {
      const competition = find('football/competition/:id');
      const league = find('football/competition/:compId/league/:id');
      expect(competition).withContext('football/competition/:id').toBeTruthy();
      expect(league).withContext('football/competition/:compId/league/:id').toBeTruthy();
      expect(competition.canActivate).toContain(authGuard);
      expect(league.canActivate).toContain(authGuard);
    });

    it('keeps /basketball and adds basketball leagues under the subspace', () => {
      const page = find('basketball');
      const league = find('basketball/:compId/league/:id');
      expect(page).withContext('basketball').toBeTruthy();
      expect(league).withContext('basketball/:compId/league/:id').toBeTruthy();
      expect(league.canActivate).toContain(authGuard);
      expect(league.data?.sport).withContext('basketball league route sport').toBe('basketball');
    });

    it('keeps sport-agnostic pages at their current paths', () => {
      for (const path of ['home', 'login', 'competitions', 'profile', 'about', 'adminpan']) {
        expect(find(path)).withContext(path).toBeTruthy();
      }
    });

    it('redirects legacy football URLs into the /football subspace', () => {
      const competition = find('competition/:id');
      expect(competition?.redirectTo).toBe('football/competition/:id');
      expect(competition?.pathMatch).toBe('full');

      const league = find('competition/:compId/league/:id');
      expect(league?.redirectTo).toBe('football/competition/:compId/league/:id');
      expect(league?.pathMatch).toBe('full');
    });

    it('keeps the wildcard fallback last', () => {
      expect((routes[routes.length - 1] as any).path).toBe('**');
    });
  });

  describe('navigation behavior', () => {
    let router: Router;
    let harness: RouterTestingHarness;

    beforeEach(async () => {
      const redirects = routes.filter((r: any) => r.redirectTo && r.path !== '**');
      const catchAll = routes.filter((r: any) => r.path === '**');
      const testRoutes: Routes = [
        { path: 'home', component: HomeStubComponent },
        ...redirects,
        { path: 'football/competition/:id', component: FootballStubComponent },
        { path: 'football/competition/:compId/league/:id', component: LeagueStubComponent },
        { path: 'basketball/:compId/league/:id', component: LeagueStubComponent },
        ...catchAll,
      ];

      TestBed.configureTestingModule({
        imports: [RouterTestingModule.withRoutes(testRoutes)],
        providers: [provideZonelessChangeDetection()],
        teardown: { destroyAfterEach: true },
      });
      router = TestBed.inject(Router);
      harness = await RouterTestingHarness.create();
    });

    it('redirects /competition/:id to /football/competition/:id', async () => {
      const component = await harness.navigateByUrl('/competition/2021', FootballStubComponent);
      expect(router.url).toBe('/football/competition/2021');
      expect(component.id).toBe('2021');
    });

    it('redirects legacy league URLs keeping params and query string', async () => {
      const component = await harness.navigateByUrl(
        '/competition/2021/league/5?season=2024',
        LeagueStubComponent
      );
      expect(router.url).toBe('/football/competition/2021/league/5?season=2024');
      expect(component.compId).toBe('2021');
      expect(component.id).toBe('5');
      expect(component.season).toBe('2024');
    });

    it('matches basketball league URLs under the basketball subspace', async () => {
      const component = await harness.navigateByUrl('/basketball/nba/league/5', LeagueStubComponent);
      expect(router.url).toBe('/basketball/nba/league/5');
      expect(component.compId).toBe('nba');
      expect(component.id).toBe('5');
    });

    it('matches football subspace URLs directly', async () => {
      const component = await harness.navigateByUrl('/football/competition/2021', FootballStubComponent);
      expect(router.url).toBe('/football/competition/2021');
      expect(component.id).toBe('2021');
    });
  });
});