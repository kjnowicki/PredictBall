export interface BasketballCompetition {
  id: string;
  name: string;
  sport: string;
}

export interface BasketballTeam {
  id: number;
  name: string;
  shortName: string;
  abbreviation: string;
  logo: string;
}

export interface BasketballGame {
  id: number;
  gameDay: string;
  startTime: string;
  status: string;
  homeTeam: BasketballTeam;
  awayTeam: BasketballTeam;
  homeScore: number;
  awayScore: number;
}

export interface BasketballGameDay {
  gameDay: string;
  games: BasketballGame[];
}

export interface BasketballGamesResponse {
  competitionId: string;
  gameDays: BasketballGameDay[];
}
