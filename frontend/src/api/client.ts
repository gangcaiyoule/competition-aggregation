import { ApiError } from './types';
import type { CompetitionFilters, CompetitionItem, CompetitionListResponse, ListCompetitionsQuery } from './types';
async function request<T>(path: string, signal?: AbortSignal): Promise<T> {
  const response = await fetch(path, { headers: { Accept: 'application/json' }, signal });
  if (!response.ok) {
    let message = `请求失败（HTTP ${response.status}）`;
    let code = `http_${response.status}`;
    try { const body = await response.json(); message = body?.error?.message || message; code = body?.error?.code || code; } catch { /* keep the status message */ }
    throw new ApiError(response.status, code, message);
  }
  return response.json() as Promise<T>;
}
export function getHomeCompetitions(query: ListCompetitionsQuery = {}, signal?: AbortSignal) { const params = new URLSearchParams(); Object.entries(query).forEach(([key, value]) => { if (value !== undefined && value !== null && value !== "") params.set(key, String(value)); }); const suffix = params.toString(); return request<CompetitionListResponse>(`/api/competitions/home${suffix ? `?${suffix}` : ""}`, signal); }
export function listCompetitions(query: ListCompetitionsQuery, signal?: AbortSignal) { const params = new URLSearchParams(); Object.entries(query).forEach(([key, value]) => { if (value !== undefined && value !== null && value !== '') params.set(key, String(value)); }); const suffix = params.toString(); return request<CompetitionListResponse>(`/api/competitions${suffix ? `?${suffix}` : ''}`, signal); }
export function getCompetition(id: string, signal?: AbortSignal) { return request<CompetitionItem>(`/api/competitions/${encodeURIComponent(id)}`, signal); }
export function getCompetitionFilters(signal?: AbortSignal) { return request<CompetitionFilters>('/api/competitions/filters', signal); }
