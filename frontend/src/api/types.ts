export interface CompetitionItem {
  id: string;
  title: string;
  organizer?: string | null;
  company?: string | null;
  summary: string;
  summary_short?: string | null;
  competition_type: string;
  status: string;
  registration_deadline?: string | null;
  submission_deadline?: string | null;
  official_url?: string | null;
  source_url?: string | null;
  confidence?: number | null;
  first_seen_at: string;
  last_seen_at: string;
  created_at: string;
  updated_at: string;
}
export interface CompetitionListResponse { items: CompetitionItem[]; pagination: { page: number; page_size: number; total: number; total_pages: number }; }
export interface CompetitionFilters { companies: string[]; organizers: string[]; competition_types: { value: string; label: string }[]; statuses: { value: string; label: string }[]; }
export interface ListCompetitionsQuery { keyword?: string; competition_type?: string; status?: string; sort?: string; page?: number; page_size?: number; }
export class ApiError extends Error { constructor(public status: number, public code: string, message: string) { super(message); this.name = 'ApiError'; } }
