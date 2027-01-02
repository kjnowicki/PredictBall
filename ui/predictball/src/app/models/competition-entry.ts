// One row of the unified competition catalog (GET /sport/{code}/competitions).
// Mirrors the backend models.CompetitionEntry contract.
export interface CompetitionSource {
  type: string;
  slug?: string;
}

export interface CompetitionEntry {
  id: string;
  code?: string;
  name: string;
  sport: string;
  source: CompetitionSource;
}
