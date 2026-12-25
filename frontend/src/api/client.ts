import { ApiError } from './types';
import type { CompetitionFilters, CompetitionItem, CompetitionListResponse, ListCompetitionsQuery } from './types';
async function request<T>(path:string, signal?:AbortSignal):Promise<T>{ const r=await fetch(path,{headers:{Accept:'application/json'},signal}); if(!r.ok){let message=`请求失败（HTTP ${r.status}）`,code=`http_${r.status}`; try{const b=await r.json();message=b?.error?.message||message;code=b?.error?.code||code;}catch{} throw new ApiError(r.status,code,message);} return r.json() as Promise<T>; }
export function listCompetitions(query:ListCompetitionsQuery,signal?:AbortSignal){const p=new URLSearchParams();Object.entries(query).forEach(([k,v])=>{if(v!==undefined&&v!==null&&v!=='')p.set(k,String(v));});const q=p.toString();return request<CompetitionListResponse>(`/api/competitions${q?`?${q}`:''}`,signal);}
export function getCompetition(id:string,signal?:AbortSignal){return request<CompetitionItem>(`/api/competitions/${encodeURIComponent(id)}`,signal);}
export function getCompetitionFilters(signal?:AbortSignal){return request<CompetitionFilters>('/api/competitions/filters',signal);}
