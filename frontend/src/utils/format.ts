export const STATUS_LABELS:Record<string,string>={announced:'已发布',registration_open:'报名中',submission_open:'提交作品中',finished:'已结束',unknown:'状态未知'};
export const TYPE_LABELS:Record<string,string>={hackathon:'黑客松',ai_challenge:'AI 挑战赛',developer_contest:'开发者大赛',innovation_competition:'创新类比赛',other:'其他'};
export function statusLabel(v:string){return STATUS_LABELS[v]||v||'状态未知'}
export function typeLabel(v:string){return TYPE_LABELS[v]||v||'其他'}
export function formatDate(v?:string|null){if(!v)return '—';const m=/^(\d{4})-(\d{2})-(\d{2})/.exec(v);return m?`${m[1]}-${m[2]}-${m[3]}`:new Intl.DateTimeFormat('zh-CN',{year:'numeric',month:'2-digit',day:'2-digit'}).format(new Date(v));}
export function daysUntil(v?:string|null){if(!v)return null;const d=new Date(v);if(Number.isNaN(d.getTime()))return null;const now=new Date();const a=new Date(now.getFullYear(),now.getMonth(),now.getDate()).getTime();const b=new Date(d.getFullYear(),d.getMonth(),d.getDate()).getTime();return Math.round((b-a)/86400000)}
