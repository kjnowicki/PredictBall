import { Component, OnInit, inject, ChangeDetectorRef } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { MatCardModule } from '@angular/material/card';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { MatTabsModule } from '@angular/material/tabs';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatChipsModule } from '@angular/material/chips';
import { MatTooltipModule } from '@angular/material/tooltip';
import { MatDividerModule } from '@angular/material/divider';
import { AdminService, AdminCompetition, SportInfo, StatsSummary, AdminUserDetail, EndpointStat } from '../services/admin.service';
import { CompetitionEntry } from '../models/competition-entry';

// A competition queued in the add modal. Football entries come from the
// Football-Data picker (numeric id); other sports are registered manually
// with a competition code as id.
export interface StagedCompetition {
  id: string;
  name: string;
  sport: string;
  slug?: string;
  emblem?: string;
  areaName?: string;
}

@Component({
  selector: 'app-adminpan',
  standalone: true,
  imports: [
    CommonModule,
    FormsModule,
    RouterLink,
    MatCardModule,
    MatButtonModule,
    MatIconModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule,
    MatTabsModule,
    MatProgressSpinnerModule,
    MatChipsModule,
    MatTooltipModule,
    MatDividerModule
  ],
  templateUrl: './adminpan.component.html',
  styleUrls: ['./adminpan.component.css']
})
export class AdminpanComponent implements OnInit {
  adminService = inject(AdminService);
  private cdr = inject(ChangeDetectorRef);

  // Auth State
  isLoggedIn = false;
  loginUsername = '';
  loginPassword = '';
  loginError = '';
  isLoggingIn = false;
  adminUsername = '';

  // Active Tab
  activeTab: 'competitions' | 'stats' | 'users' = 'competitions';

  // Competitions State
  supportedCompetitions: CompetitionEntry[] = [];
  availableCompetitions: AdminCompetition[] = [];
  isLoadingCompetitions = false;
  showAddModal = false;
  competitionSearch = '';
  selectedCompForDetail: AdminCompetition | null = null;
  compDetailLoading = false;

  // Retire Season Modal
  showRetireModal = false;
  retireCompId = '';
  retireCompName = '';
  retireSeasonId = '';
  retireError = '';
  retireSuccess = '';
  isRetiring = false;

  // Delete Competition Modal
  showDeleteCompModal = false;
  deleteCompId = '';
  deleteCompName = '';
  deleteCompError = '';
  deleteCompSuccess = '';
  isDeletingComp = false;

  // Stats State
  stats: StatsSummary | null = null;
  isLoadingStats = false;
  errorLogSearch = '';

  // Users State
  users: AdminUserDetail[] = [];
  isLoadingUsers = false;
  userSearch = '';

  // Edit User Display Name Modal
  showEditUserModal = false;
  editUserId = 0;
  editUserCurrentName = '';
  editUserNewName = '';
  editUserError = '';
  isSavingUser = false;

  // Delete User Modal
  showDeleteUserModal = false;
  deleteUserId = 0;
  deleteUserDisplayName = '';
  deleteUserError = '';
  isDeletingUser = false;

  ngOnInit(): void {
    this.checkAuth();
  }

  checkAuth(): void {
    this.isLoggedIn = this.adminService.isAuthenticated();
    if (this.isLoggedIn) {
      this.adminUsername = this.adminService.getUsername() || 'admin';
      this.loadAllInitialData();
    }
  }

  onLogin(): void {
    if (!this.loginUsername || !this.loginPassword) {
      this.loginError = 'Please enter both username and password.';
      this.cdr.markForCheck();
      return;
    }
    this.isLoggingIn = true;
    this.loginError = '';

    this.adminService.login(this.loginUsername, this.loginPassword).subscribe({
      next: (res) => {
        this.isLoggingIn = false;
        this.isLoggedIn = true;
        this.adminUsername = res.username;
        this.loadAllInitialData();
        this.cdr.markForCheck();
      },
      error: (err) => {
        this.isLoggingIn = false;
        this.loginError = err.error || 'Authentication failed. Invalid admin credentials.';
        this.cdr.markForCheck();
      }
    });
  }

  onLogout(): void {
    this.adminService.logout();
    this.isLoggedIn = false;
    this.loginUsername = '';
    this.loginPassword = '';
    this.cdr.markForCheck();
  }

  // Preload all tab data once upon login/init
  loadAllInitialData(): void {
    this.loadSupportedCompetitions();
    this.loadAvailableCompetitions();
    this.loadSports();
    this.loadStats();
    this.loadUsers();
  }

  // Tab switching loads previously loaded data without making fresh HTTP requests every time
  setTab(tab: 'competitions' | 'stats' | 'users'): void {
    this.activeTab = tab;
    this.cdr.markForCheck();
  }

  get selectedTabIndex(): number {
    switch (this.activeTab) {
      case 'competitions': return 0;
      case 'stats': return 1;
      case 'users': return 2;
      default: return 0;
    }
  }

  onTabSelected(index: number): void {
    const tabs: ('competitions' | 'stats' | 'users')[] = ['competitions', 'stats', 'users'];
    this.setTab(tabs[index] || 'competitions');
  }

  // Competitions Methods
  loadSupportedCompetitions(): void {
    this.isLoadingCompetitions = true;
    this.cdr.markForCheck();
    this.adminService.getSupportedCompetitions().subscribe({
      next: (data) => {
        this.supportedCompetitions = data || [];
        this.isLoadingCompetitions = false;
        this.cdr.markForCheck();
      },
      error: () => {
        this.isLoadingCompetitions = false;
        this.cdr.markForCheck();
      }
    });
  }

  casualActionMessages: Record<string, string> = {};
  casualActionErrors: Record<string, string> = {};
  casualActionLoading: Record<string, boolean> = {};

  getCompKey(comp: CompetitionEntry): string {
    return (comp.code || comp.id).toString();
  }

  onGenerateCasualMatches(comp: CompetitionEntry): void {
    const key = this.getCompKey(comp);
    this.casualActionMessages[key] = '';
    this.casualActionErrors[key] = '';
    this.casualActionLoading[key] = true;
    this.cdr.markForCheck();

    this.adminService.generateCasualMatches(key).subscribe({
      next: (res) => {
        this.casualActionLoading[key] = false;
        const count = res?.casualMatchIds?.length || 0;
        this.casualActionMessages[key] = `Successfully generated ${count} Matches of the Week for ${comp.name}!`;
        this.cdr.markForCheck();
      },
      error: (err) => {
        this.casualActionLoading[key] = false;
        if (err?.status === 401) {
          this.onLogout();
          this.loginError = 'Admin session expired or invalid. Please log in again.';
        } else {
          this.casualActionErrors[key] = err?.error || 'Failed to generate Match of the Week selection.';
        }
        this.cdr.markForCheck();
      }
    });
  }

  onInitCasualLeague(comp: CompetitionEntry): void {
    const key = this.getCompKey(comp);
    this.casualActionMessages[key] = '';
    this.casualActionErrors[key] = '';
    this.casualActionLoading[key] = true;
    this.cdr.markForCheck();

    this.adminService.initCasualLeague(key).subscribe({
      next: (res) => {
        this.casualActionLoading[key] = false;
        this.casualActionMessages[key] = res?.message || `Global Casual League (C.json) initialized for ${comp.name}!`;
        this.cdr.markForCheck();
      },
      error: (err) => {
        this.casualActionLoading[key] = false;
        if (err?.status === 401) {
          this.onLogout();
          this.loginError = 'Admin session expired or invalid. Please log in again.';
        } else {
          this.casualActionErrors[key] = err?.error || 'Failed to initialize Global Casual League.';
        }
        this.cdr.markForCheck();
      }
    });
  }

  // Sports available for registration (GET /sports)
  sports: SportInfo[] = [];
  addModalSport = 'football';

  // Manual registration form for non-football sports (e.g. basketball)
  basketballCompId = '';
  basketballCompName = '';
  basketballCompSlug = '';
  basketballStagedError = '';

  // Temporary Staging Queue for New Competitions
  stagedCompetitions: StagedCompetition[] = [];
  selectedCompToAdd: AdminCompetition | null = null;
  isSubmittingStaged = false;
  submitStagedError = '';

  loadSports(): void {
    this.adminService.getSports().subscribe({
      next: (data) => {
        this.sports = data || [];
        this.cdr.markForCheck();
      },
      error: () => {
        this.cdr.markForCheck();
      }
    });
  }

  loadAvailableCompetitions(): void {
    this.adminService.getAvailableCompetitions().subscribe({
      next: (res: any) => {
        this.availableCompetitions = Array.isArray(res) ? res : (res.competitions || []);
        this.cdr.markForCheck();
      },
      error: (err) => {
        console.error('Failed to load available competitions', err);
        this.cdr.markForCheck();
      }
    });
  }

  openAddCompetitionModal(): void {
    this.showAddModal = true;
    this.stagedCompetitions = [];
    this.selectedCompToAdd = null;
    this.submitStagedError = '';
    this.addModalSport = 'football';
    this.basketballCompId = '';
    this.basketballCompName = '';
    this.basketballCompSlug = '';
    this.basketballStagedError = '';
    if (this.availableCompetitions.length === 0) {
      this.loadAvailableCompetitions();
    }
    this.cdr.markForCheck();
  }

  closeAddCompetitionModal(): void {
    this.showAddModal = false;
    this.stagedCompetitions = [];
    this.selectedCompToAdd = null;
    this.submitStagedError = '';
    this.basketballStagedError = '';
    this.cdr.markForCheck();
  }

  isCompSupported(comp: AdminCompetition): boolean {
    return this.supportedCompetitions.some(c => String(c.id) === String(comp.id) || (!!c.code && c.code === comp.code));
  }

  unsupportedAvailableCompetitions(): AdminCompetition[] {
    return this.availableCompetitions.filter(c =>
      !this.isCompSupported(c) &&
      !this.stagedCompetitions.some(staged => staged.sport === 'football' && staged.id === String(c.id))
    );
  }

  stageSelectedCompetition(): void {
    if (!this.selectedCompToAdd) return;
    const comp = this.selectedCompToAdd;
    const alreadyStaged = this.stagedCompetitions.some(c => c.sport === 'football' && c.id === String(comp.id));
    if (!alreadyStaged) {
      this.stagedCompetitions.push({
        id: String(comp.id),
        name: comp.name,
        sport: 'football',
        emblem: comp.emblem,
        areaName: comp.area ? comp.area.name : undefined
      });
    }
    this.selectedCompToAdd = null;
    this.cdr.markForCheck();
  }

  stageCompetition(comp: AdminCompetition): void {
    const alreadyStaged = this.stagedCompetitions.some(c => c.sport === 'football' && c.id === String(comp.id));
    if (!alreadyStaged) {
      this.stagedCompetitions.push({
        id: String(comp.id),
        name: comp.name,
        sport: 'football',
        emblem: comp.emblem,
        areaName: comp.area ? comp.area.name : undefined
      });
    }
    this.cdr.markForCheck();
  }

  stageBasketballCompetition(): void {
    const id = this.basketballCompId.trim();
    if (!id) {
      this.basketballStagedError = 'Competition code is required.';
      this.cdr.markForCheck();
      return;
    }
    this.basketballStagedError = '';
    const alreadyStaged = this.stagedCompetitions.some(c => c.sport === this.addModalSport && c.id === id);
    if (!alreadyStaged) {
      this.stagedCompetitions.push({
        id,
        name: this.basketballCompName.trim() || id,
        sport: this.addModalSport,
        slug: this.basketballCompSlug.trim() || id.toLowerCase()
      });
    }
    this.basketballCompId = '';
    this.basketballCompName = '';
    this.basketballCompSlug = '';
    this.cdr.markForCheck();
  }

  removeFromStaging(item: StagedCompetition): void {
    this.stagedCompetitions = this.stagedCompetitions.filter(c => !(c.id === item.id && c.sport === item.sport));
    this.cdr.markForCheck();
  }

  submitStagedCompetitions(): void {
    if (this.stagedCompetitions.length === 0) return;
    this.isSubmittingStaged = true;
    this.submitStagedError = '';
    this.cdr.markForCheck();

    let completedCount = 0;
    const total = this.stagedCompetitions.length;
    let hasError = false;

    this.stagedCompetitions.forEach(comp => {
      this.adminService.addCompetition(comp.id, { sport: comp.sport, name: comp.name, slug: comp.slug }).subscribe({
        next: () => {
          completedCount++;
          if (completedCount === total && !hasError) {
            this.isSubmittingStaged = false;
            this.stagedCompetitions = [];
            this.closeAddCompetitionModal();
            this.loadSupportedCompetitions();
            this.cdr.markForCheck();
          }
        },
        error: (err) => {
          completedCount++;
          hasError = true;
          this.submitStagedError = `Failed to add ${comp.name}: ` + (err.error || err.message);
          if (completedCount === total) {
            this.isSubmittingStaged = false;
            this.loadSupportedCompetitions();
            this.cdr.markForCheck();
          }
        }
      });
    });
  }

  viewCompetitionDetail(comp: CompetitionEntry): void {
    this.compDetailLoading = true;
    // Show a minimal placeholder immediately; the detail fetch replaces it.
    this.selectedCompForDetail = { id: Number(comp.id), name: comp.name, code: comp.code || String(comp.id) };
    this.cdr.markForCheck();

    this.adminService.getCompetitionDetail(comp.id).subscribe({
      next: (detail) => {
        this.selectedCompForDetail = detail;
        this.compDetailLoading = false;
        this.cdr.markForCheck();
      },
      error: () => {
        this.compDetailLoading = false;
        this.cdr.markForCheck();
      }
    });
  }

  closeCompDetail(): void {
    this.selectedCompForDetail = null;
    this.cdr.markForCheck();
  }

  openRetireModal(comp: CompetitionEntry | AdminCompetition, season?: any): void {
    this.retireCompId = String(comp.id);
    this.retireCompName = comp.name;
    let year = '';
    if (season) {
      if (typeof season === 'object' && season.startDate) {
        year = season.startDate.substring(0, 4);
      } else if (typeof season === 'string' || typeof season === 'number') {
        year = String(season);
      }
    }
    this.retireSeasonId = year;
    this.retireError = '';
    this.retireSuccess = '';
    this.showRetireModal = true;
    this.cdr.markForCheck();
  }

  closeRetireModal(): void {
    this.showRetireModal = false;
    this.cdr.markForCheck();
  }

  confirmRetireSeason(): void {
    if (!this.retireSeasonId) {
      this.retireError = 'Season ID is required';
      this.cdr.markForCheck();
      return;
    }
    this.isRetiring = true;
    this.retireError = '';
    this.retireSuccess = '';
    this.cdr.markForCheck();

    this.adminService.retireSeason(this.retireCompId, this.retireSeasonId).subscribe({
      next: (res) => {
        this.isRetiring = false;
        this.retireSuccess = res.message || 'Season retired successfully!';
        this.cdr.markForCheck();
        setTimeout(() => {
          this.closeRetireModal();
          this.loadSupportedCompetitions();
        }, 1200);
      },
      error: (err) => {
        this.isRetiring = false;
        this.retireError = err.error || err.message || 'Failed to retire season.';
        this.cdr.markForCheck();
      }
    });
  }

  openDeleteCompModal(comp: CompetitionEntry): void {
    this.deleteCompId = String(comp.id);
    this.deleteCompName = comp.name;
    this.deleteCompError = '';
    this.deleteCompSuccess = '';
    this.showDeleteCompModal = true;
    this.cdr.markForCheck();
  }

  closeDeleteCompModal(): void {
    this.showDeleteCompModal = false;
    this.cdr.markForCheck();
  }

  confirmDeleteCompetition(): void {
    if (!this.deleteCompId) return;
    this.isDeletingComp = true;
    this.deleteCompError = '';
    this.deleteCompSuccess = '';
    this.cdr.markForCheck();

    this.adminService.deleteCompetition(this.deleteCompId).subscribe({
      next: (res) => {
        this.isDeletingComp = false;
        this.deleteCompSuccess = res.message || 'Competition removed successfully!';
        this.cdr.markForCheck();
        setTimeout(() => {
          this.closeDeleteCompModal();
          if (this.selectedCompForDetail && String(this.selectedCompForDetail.id) === this.deleteCompId) {
            this.closeCompDetail();
          }
          this.loadSupportedCompetitions();
          this.loadAvailableCompetitions();
        }, 1200);
      },
      error: (err) => {
        this.isDeletingComp = false;
        this.deleteCompError = err.error || err.message || 'Failed to remove competition.';
        this.cdr.markForCheck();
      }
    });
  }

  // Stats Methods
  loadStats(): void {
    this.isLoadingStats = true;
    this.cdr.markForCheck();
    this.adminService.getStats().subscribe({
      next: (data) => {
        this.stats = data;
        this.isLoadingStats = false;
        this.cdr.markForCheck();
      },
      error: () => {
        this.isLoadingStats = false;
        this.cdr.markForCheck();
      }
    });
  }

  getAPIEndpointList(): EndpointStat[] {
    if (!this.stats || !this.stats.apiEndpointStats) return [];
    return Object.values(this.stats.apiEndpointStats);
  }

  getHTTPEndpointList(): EndpointStat[] {
    if (!this.stats || !this.stats.httpEndpointStats) return [];
    return Object.values(this.stats.httpEndpointStats);
  }

  filteredErrorLogs(): any[] {
    if (!this.stats || !this.stats.recentErrors) return [];
    if (!this.errorLogSearch) return this.stats.recentErrors;
    const term = this.errorLogSearch.toLowerCase();
    return this.stats.recentErrors.filter(e =>
      e.endpoint.toLowerCase().includes(term) ||
      e.error.toLowerCase().includes(term) ||
      e.method.toLowerCase().includes(term) ||
      String(e.statusCode).includes(term)
    );
  }

  // Users Methods
  loadUsers(): void {
    this.isLoadingUsers = true;
    this.cdr.markForCheck();
    this.adminService.getUsers().subscribe({
      next: (data) => {
        this.users = data || [];
        this.isLoadingUsers = false;
        this.cdr.markForCheck();
      },
      error: () => {
        this.isLoadingUsers = false;
        this.cdr.markForCheck();
      }
    });
  }

  filteredUsers(): AdminUserDetail[] {
    if (!this.userSearch) return this.users;
    const term = this.userSearch.toLowerCase();
    return this.users.filter(u =>
      u.displayName.toLowerCase().includes(term) ||
      u.username.toLowerCase().includes(term) ||
      String(u.id).includes(term)
    );
  }

  openEditUserModal(user: AdminUserDetail): void {
    this.editUserId = user.id;
    this.editUserCurrentName = user.displayName;
    this.editUserNewName = user.displayName;
    this.editUserError = '';
    this.showEditUserModal = true;
    this.cdr.markForCheck();
  }

  closeEditUserModal(): void {
    this.showEditUserModal = false;
    this.cdr.markForCheck();
  }

  saveUserDisplayName(): void {
    if (!this.editUserNewName.trim()) {
      this.editUserError = 'Display name cannot be empty.';
      this.cdr.markForCheck();
      return;
    }
    this.isSavingUser = true;
    this.editUserError = '';
    this.cdr.markForCheck();

    this.adminService.updateDisplayName(this.editUserId, this.editUserNewName).subscribe({
      next: () => {
        this.isSavingUser = false;
        this.closeEditUserModal();
        this.loadUsers();
        this.cdr.markForCheck();
      },
      error: (err) => {
        this.isSavingUser = false;
        this.editUserError = err.error || 'Failed to update display name.';
        this.cdr.markForCheck();
      }
    });
  }

  openDeleteUserModal(user: AdminUserDetail): void {
    this.deleteUserId = user.id;
    this.deleteUserDisplayName = user.displayName;
    this.deleteUserError = '';
    this.showDeleteUserModal = true;
    this.cdr.markForCheck();
  }

  closeDeleteUserModal(): void {
    this.showDeleteUserModal = false;
    this.cdr.markForCheck();
  }

  confirmDeleteUser(): void {
    this.isDeletingUser = true;
    this.deleteUserError = '';
    this.cdr.markForCheck();

    this.adminService.deleteUser(this.deleteUserId).subscribe({
      next: () => {
        this.isDeletingUser = false;
        this.closeDeleteUserModal();
        this.loadUsers();
        this.cdr.markForCheck();
      },
      error: (err) => {
        this.isDeletingUser = false;
        this.deleteUserError = err.error || 'Failed to delete user.';
        this.cdr.markForCheck();
      }
    });
  }

  filteredAvailableCompetitions(): AdminCompetition[] {
    if (!this.availableCompetitions) return [];
    if (!this.competitionSearch) return this.availableCompetitions;
    const term = this.competitionSearch.toLowerCase().trim();
    return this.availableCompetitions.filter(c =>
      (c.name && c.name.toLowerCase().includes(term)) ||
      (c.code && c.code.toLowerCase().includes(term)) ||
      (c.area && c.area.name && c.area.name.toLowerCase().includes(term))
    );
  }
}
