import { TestBed } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { provideRouter, ActivatedRoute, convertToParamMap } from '@angular/router';
import { of } from 'rxjs';

import { LeaguePage } from './league-page';

function routeProvider(data: Record<string, any> = {}) {
  return {
    provide: ActivatedRoute,
    useValue: {
      paramMap: of(convertToParamMap({ id: '1', compId: '100' })),
      queryParamMap: of(convertToParamMap({})),
      snapshot: {
        paramMap: convertToParamMap({ id: '1', compId: '100' }),
        queryParamMap: convertToParamMap({}),
        data
      },
      parent: {
        snapshot: {
          paramMap: convertToParamMap({ id: '100' })
        }
      }
    }
  };
}

async function createLeaguePage(data: Record<string, any> = {}) {
  await TestBed.configureTestingModule({
    imports: [LeaguePage],
    providers: [
      provideZonelessChangeDetection(),
      provideHttpClient(),
      provideHttpClientTesting(),
      provideRouter([]),
      routeProvider(data)
    ]
  }).compileComponents();

  const fixture = TestBed.createComponent(LeaguePage);
  fixture.detectChanges();
  return { fixture, component: fixture.componentInstance };
}

describe('LeaguePage', () => {
  it('should create', async () => {
    const { component } = await createLeaguePage();
    expect(component).toBeTruthy();
  });

  it('links back to the football competition page by default', async () => {
    const { component } = await createLeaguePage();
    expect(component.competitionLink).toEqual(['/football/competition', '100']);
  });

  it('links back to the basketball page for basketball leagues', async () => {
    const { component } = await createLeaguePage({ sport: 'basketball' });
    expect(component.competitionLink).toEqual(['/basketball']);
  });
});
