import { Component, Inject, inject, Output, EventEmitter, ViewChild, OnInit, signal, computed } from '@angular/core';
import { RouterLink, RouterLinkActive, Router, NavigationEnd } from '@angular/router';
import { DOCUMENT } from '@angular/common';
import { MatTabsModule } from '@angular/material/tabs';
import { MatIconModule } from '@angular/material/icon';
import { MatButtonModule } from '@angular/material/button';
import { MatMenuModule } from '@angular/material/menu';
import { MatSidenavModule, MatSidenav } from '@angular/material/sidenav';
import { MatListModule } from '@angular/material/list';
import { MatToolbarModule } from '@angular/material/toolbar';
import { BreakpointObserver } from '@angular/cdk/layout';
import { map, filter, catchError } from 'rxjs/operators';
import { of } from 'rxjs';
import { toSignal, takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { UserService } from '../services/user.service';
import { AdminService, SportInfo } from '../services/admin.service';
import { environment } from '../../environments/environment';
import { SportPreferenceService } from '../services/sport-preference.service';

@Component({
  selector: 'app-top-navigation',
  imports: [
    RouterLink,
    RouterLinkActive,
    MatTabsModule,
    MatIconModule,
    MatButtonModule,
    MatMenuModule,
    MatSidenavModule,
    MatListModule,
    MatToolbarModule
  ],
  templateUrl: './top-navigation.html',
  styleUrl: './top-navigation.css',
})
export class TopNavigation implements OnInit {
  private breakpointObserver = inject(BreakpointObserver);
  private userService = inject(UserService);
  private sportPreference = inject(SportPreferenceService);
  private adminService = inject(AdminService);

  sports = signal<SportInfo[]>([]);

  sportLabel = computed(() => {
    const code = this.sportPreference.sport();
    const match = this.sports().find(s => s.code === code);
    return match ? match.name : code.charAt(0).toUpperCase() + code.slice(1);
  });

  sportIcon = computed(() => this.iconFor(this.sportPreference.sport()));

  isMobile = toSignal(
    this.breakpointObserver.observe('(max-width: 719.98px)').pipe(
      map(result => result.matches)
    ),
    { initialValue: false }
  );

  toolbarHeight = 56; // Standard Material toolbar height on mobile

  @Output() sidenavOpenedChange = new EventEmitter<boolean>();
  @ViewChild('sidenav') sidenav?: MatSidenav;

  constructor(
    private router: Router,
    @Inject(DOCUMENT) private document: Document
  ) {
    // Deep links: sync the stored preference with the URL the app booted on,
    // then keep following subsequent sport-page navigations.
    this.sportPreference.syncFromUrl(this.router.url);
    this.router.events.pipe(
      filter((event): event is NavigationEnd => event instanceof NavigationEnd),
      takeUntilDestroyed()
    ).subscribe(event => this.sportPreference.syncFromUrl(event.url));
  }

  ngOnInit(): void {
    this.adminService.getSports().pipe(
      catchError(() => of([] as SportInfo[]))
    ).subscribe(sports => this.sports.set(sports));
  }

  selectSport(code: string): Promise<boolean> {
    this.sportPreference.setSport(code);
    this.sidenav?.close();
    return this.router.navigate(code === 'basketball' ? ['/basketball'] : ['/home']);
  }

  iconFor(code: string): string {
    if (code === 'basketball') return 'sports_basketball';
    if (code === 'football') return 'sports_soccer';
    return 'sports';
  }

  logout() {
    this.userService.logout().subscribe({
      next: () => {
        this.clearCookiesAndRedirect();
      },
      error: (err) => {
        console.error('Logout API failed, performing fallback local logout', err);
        this.clearCookiesAndRedirect();
      }
    });
  }

  private clearCookiesAndRedirect() {
    const secure = environment.production ? '; secure' : '';
    this.document.cookie = `isAuthenticated=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT; SameSite=Lax${secure}`;
    this.document.cookie = `userId=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT; SameSite=Lax${secure}`;
    this.router.navigate(['/login']);
  }

  closeSidenav() {
    this.sidenav?.close();
  }
}
