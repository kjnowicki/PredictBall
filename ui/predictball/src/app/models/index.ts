export type MatchStatus = 'SCHEDULED' | 'LIVE' | 'IN_PLAY' | 'PAUSED' | 'FINISHED' | 'LINEUPS-READY' | 'TIMED';

export interface Player {
  id: number;
  name: string;
  position: string;
  nationality?: string;
}

export interface TeamSquad {
  teamId: number;
  players: Player[];
}

export interface Substitution {
  minute: number;
  teamId: number;
  teamName: string;
  playerOut: Player;
  playerIn: Player;
}

export interface MatchDetails {
  homeScore: number;
  homeLineup: TeamSquad;
  homeBench?: TeamSquad;
  awayScore: number;
  awayLineup: TeamSquad;
  awayBench?: TeamSquad;
  scorers: Player[];
  substitutions?: Substitution[];
  liveHomeScore: number;
  liveAwayScore: number;
  duration?: string;
}

export interface Match {
  id: number;
  sport?: string;
  homeTeamLogo?: string;
  awayTeamLogo?: string;
  matchday: number;
  stage?: string;
  homeTeamId: number;
  awayTeamId: number;
  startTime: string;
  status: MatchStatus;
  matchDetails: MatchDetails;
}

export interface User {
  id: number;
  username: string;
  password?: string;
  displayName: string;
  nameLastChanged: string;
  leagueViewPreferences?: { [leagueId: string]: boolean };
}

export interface PredictionLeague {
  id: number;
  name: string;
  joinCode: string;
  public: boolean;
  userIds?: number[];
  isCasual?: boolean;
}

export interface Prediction {
  id: number;
  userId: number;
  matchId: number;
  homeScore: number;
  awayScore: number;
  scorerId: number;
  winner?: number;
}

export interface ScoringSystem {
  result: number;
  goalDif: number;
  teamGoals: number;
  exactScore: number;
  scorer: number;
  bothScorers: number;
  winnerPoints?: number;
}

export interface Team {
  id: number;
  [key: string]: unknown;
}

export interface UserCompetitionLeagues {
  competitionId: string | number;
  leagueIds: number[];
}

export interface UserLeagues {
  userId: number;
  competitions: UserCompetitionLeagues[];
}
