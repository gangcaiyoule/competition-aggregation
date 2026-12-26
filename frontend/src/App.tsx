import { useEffect, useMemo, useRef, useState } from 'react';
import { BrowserRouter, Link, Route, Routes, useNavigate, useParams } from 'react-router-dom';
import { getCompetition, getHomeCompetitions } from './api/client';
import type { CompetitionItem } from './api/types';

const filters = ['近期赛事', '报名中', '即将截止'];
const tones = ['plum', 'paper', 'lime', 'sky', 'coral'] as const;
type Tone = typeof tones[number];

type CompetitionCardData = CompetitionItem & {
  tone: Tone;
  size: 'feature' | 'standard' | 'compact';
  image: string;
  dateLabel: string;
  statusLabel: string;
};

function Icon({ children, className = '' }: { children: string; className?: string }) {
  return <span className={`material-symbols-outlined ${className}`} aria-hidden="true">{children}</span>;
}

function formatDate(value?: string | null) {
  if (!value) return '待定';
  return value.slice(0, 10);
}

function statusLabel(status: string) {
  const labels: Record<string, string> = {
    announced: '已发布',
    registration_open: '报名中',
    submission_open: '提交作品中',
    finished: '已结束',
    unknown: '状态未知',
  };
  return labels[status] || status || '状态未知';
}

function toCard(item: CompetitionItem, index: number): CompetitionCardData {
  const images = ['/imagegen/code-laptop.png', '/imagegen/hero-trophy.png', '/imagegen/ai-robot.png', '/imagegen/code-laptop.png', '/imagegen/checkered-flag.png', '/imagegen/lightning-burst.png'];
  const sizes: CompetitionCardData['size'][] = ['feature', 'standard', 'standard', 'compact', 'compact', 'compact'];
  const date = item.registration_deadline ? formatDate(item.registration_deadline) : '报名时间待定';
  return {
    ...item,
    tone: tones[index % tones.length],
    size: sizes[index % sizes.length],
    image: images[index % images.length],
    dateLabel: date,
    statusLabel: statusLabel(item.status),
  };
}

function Brand() {
  return <Link className="brand" to="/" aria-label="赛事雷达首页">
    <span className="brand-mark"><Icon>bolt</Icon></span>
    <span className="brand-name">赛事雷达</span>
  </Link>;
}

function Header({ onSearch }: { onSearch: () => void }) {
  return <header className="site-header" id="top">
    <Brand />
    <nav className="main-nav" aria-label="主导航">
      <Link className="nav-link active" to="/">首页</Link>
      <a className="nav-link" href="#competitions">赛事库</a>
      <a className="nav-link" href="#community">开发者社区</a>
      <a className="nav-link" href="#profile">我的</a>
    </nav>
    <div className="header-actions">
      <button className="icon-button" aria-label="聚焦搜索" onClick={onSearch}><Icon>search</Icon></button>
      <span className="header-divider" />
      <button className="avatar" aria-label="打开个人资料">EM</button>
    </div>
  </header>;
}

function SearchBar({ value, onChange, onSubmit }: { value: string; onChange: (value: string) => void; onSubmit: () => void }) {
  return <form className="search-bar" onSubmit={(event) => { event.preventDefault(); onSubmit(); }}>
    <Icon>search</Icon>
    <input value={value} onChange={(event) => onChange(event.target.value)} placeholder="搜索赛事名称、方向或主办方..." aria-label="搜索赛事" />
    <button type="submit" className="search-submit">搜索</button>
  </form>;
}

function StatusBadge({ status, label }: { status: string; label: string }) {
  const ending = status === 'announced' || status === 'unknown';
  const icon = status === 'registration_open' ? 'fiber_manual_record' : ending ? 'schedule' : 'play_circle';
  return <span className={`status-badge ${status === 'registration_open' ? 'is-open' : ending ? 'is-ending' : 'is-online'}`}><Icon>{icon}</Icon>{label}</span>;
}

function CardClipPaths() {
  return <svg className="card-clip-paths" width="0" height="0" aria-hidden="true"><defs>
    <clipPath id="card-clip-feature" clipPathUnits="objectBoundingBox"><path d="M .05 0 H .945 Q 1 0 1 .09 V .815 Q 1 .901 .95 .916 C .723 .966 .352 .991 .059 1 Q 0 1 0 .912 V .095 Q 0 0 .05 0 Z" /></clipPath>
    <clipPath id="card-clip-right-slope" clipPathUnits="objectBoundingBox"><path d="M .064 0 H .929 Q 1.003 0 .979 .094 L .802 .902 Q .781 1 .715 1 H .064 Q 0 1 0 .905 V .095 Q 0 0 .064 0 Z" /></clipPath>
    <clipPath id="card-clip-left-slope" clipPathUnits="objectBoundingBox"><path d="M .284 0 H .938 Q 1 0 1 .091 V .886 Q 1 .981 .937 .983 L .063 1 Q -.002 1 .02 .909 L .199 .102 Q .221 0 .284 0 Z" /></clipPath>
    <clipPath id="card-clip-compact" clipPathUnits="objectBoundingBox"><path d="M .098 .044 L .934 0 Q 1 0 .995 .123 L .974 .842 Q .971 .95 .907 .955 L .061 1 Q -.005 1 .005 .878 L .033 .159 Q .039 .049 .098 .044 Z" /></clipPath>
  </defs></svg>;
}

function CompetitionCard({ item }: { item: CompetitionCardData }) {
  return <article className={`competition-card card-${item.tone} card-${item.size}`}>
    <div className="card-visual" aria-hidden="true"><div className="card-surface">
      <svg className="card-waves" viewBox="0 0 100 100" preserveAspectRatio="none"><path className="card-wave-top" d="M 39 0 H 100 V 75 C 88 81 94 53 77 56 C 64 57 58 51 56 36 C 54 20 37 28 39 0 Z" /><path className="card-wave-bottom" d="M 0 85 C 8 70 17 80 27 84 C 41 90 42 78 53 78 C 65 78 67 88 76 83 C 86 77 86 63 100 62 V 100 H 0 Z" /></svg>
      <img className="card-image" src={item.image} alt="" />
    </div></div>
    <div className="card-copy">
      <StatusBadge status={item.status} label={item.statusLabel} />
      <h2>{item.title}</h2>
      <p>{item.summary_short || item.summary.slice(0, 24)}</p>
      <div className="meta-row"><span><Icon>calendar_month</Icon>{item.dateLabel}</span><span className="meta-separator">|</span><span><Icon>emoji_events</Icon>{item.company || item.organizer || '开发者社区'}</span></div>
      <Link className={item.size === 'compact' ? 'round-action' : 'card-action'} to={`/competitions/${item.id}`} aria-label={`查看${item.title}详情`}>{item.size === 'compact' ? <Icon>arrow_forward</Icon> : <>查看详情 <Icon>arrow_forward</Icon></>}</Link>
    </div>
  </article>;
}

function HomePage() {
  const [query, setQuery] = useState('');
  const [appliedQuery, setAppliedQuery] = useState('');
  const [filter, setFilter] = useState('近期赛事');
  const [items, setItems] = useState<CompetitionItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const inputRef = useRef<HTMLInputElement>(null);

  const request = useMemo(() => {
    if (filter === '报名中') return { status: 'registration_open', sort: 'registration_deadline_asc' };
    if (filter === '即将截止') return { sort: 'registration_deadline_asc' };
    return { sort: 'updated_at_desc' };
  }, [filter]);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError('');
    getHomeCompetitions({ keyword: appliedQuery || undefined, ...request }, controller.signal)
      .then((response) => setItems(response.items || []))
      .catch((cause) => { if (!controller.signal.aborted) { setItems([]); setError(cause instanceof Error ? cause.message : '赛事加载失败'); } })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [appliedQuery, request]);

  const submitSearch = () => setAppliedQuery(query.trim());

  return <div className="app-shell">
    <div className="ambient ambient-top" /><div className="ambient ambient-side" />
    <Header onSearch={() => inputRef.current?.focus()} />
    <main>
      <section className="hero" aria-labelledby="hero-title"><div className="hero-copy">
        <p className="eyebrow">DEVELOPER COMPETITION RADAR</p>
        <h1 id="hero-title">查找适合你的<br /><em>开发者赛事</em></h1>
        <div ref={(element) => { const input = element?.querySelector('input'); if (input) inputRef.current = input; }}><SearchBar value={query} onChange={setQuery} onSubmit={submitSearch} /></div>
      </div><div className="hero-art" aria-hidden="true"><img src="/imagegen/hero-trophy.png" alt="" /></div></section>
      <section className="toolbar" aria-label="赛事筛选"><div className="filter-pills">{filters.map((item) => <button key={item} onClick={() => setFilter(item)} className={`filter-pill ${filter === item ? 'selected' : ''}`}><Icon>{item === '近期赛事' ? 'local_fire_department' : item === '报名中' ? 'fiber_manual_record' : 'schedule'}</Icon>{item}</button>)}</div><label className="mode-select"><span className="sr-only">赛事形式</span><select value="线上" disabled><option>线上</option></select><Icon>expand_more</Icon></label></section>
      <CardClipPaths />
      <section className={items.length >= 6 ? 'competition-grid competition-grid--featured' : 'competition-grid'} id="competitions" aria-live="polite">
        {loading ? <div className="empty-state"><Icon>progress_activity</Icon><h2>正在加载赛事</h2><p>正在从后端读取最新赛事数据。</p></div> : error ? <div className="empty-state"><Icon>cloud_off</Icon><h2>赛事加载失败</h2><p>{error}</p></div> : items.length ? items.map((item, index) => <CompetitionCard key={item.id} item={toCard(item, index)} />) : <div className="empty-state"><Icon>search_off</Icon><h2>暂时没有匹配的赛事</h2><p>换个关键词或筛选条件试试。</p></div>}
      </section>
    </main><footer><span>赛事雷达</span><span>发现机会，连接未来</span></footer>
  </div>;
}

function CompetitionDetailPage() {
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const [item, setItem] = useState<CompetitionItem | null>(null);
  const [error, setError] = useState('');
  useEffect(() => { const controller = new AbortController(); getCompetition(id, controller.signal).then(setItem).catch((cause) => { if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : '赛事加载失败'); }); return () => controller.abort(); }, [id]);
  return <div className="app-shell"><div className="ambient ambient-top" /><div className="ambient ambient-side" /><Header onSearch={() => navigate('/')} /><main className="detail-page"><button className="card-action" onClick={() => navigate(-1)}><Icon>arrow_back</Icon>返回赛事</button>{error ? <div className="empty-state"><Icon>cloud_off</Icon><h2>赛事加载失败</h2><p>{error}</p></div> : !item ? <div className="empty-state"><Icon>progress_activity</Icon><h2>正在加载赛事</h2></div> : <article className="detail-content"><StatusBadge status={item.status} label={statusLabel(item.status)} /><h1>{item.title}</h1><p>{item.organizer || item.company || '开发者社区'}</p><div className="detail-meta"><span>报名截止：{formatDate(item.registration_deadline)}</span><span>作品提交截止：{formatDate(item.submission_deadline)}</span></div><h2>赛事简介</h2><p>{item.summary || "暂无赛事简介"}</p><div className="detail-actions">{item.official_url && <a className="card-action" href={item.official_url} target="_blank" rel="noreferrer">前往官方报名 <Icon>open_in_new</Icon></a>}{item.source_url && <a className="card-action" href={item.source_url} target="_blank" rel="noreferrer">查看来源</a>}</div></article>}</main><footer><span>赛事雷达</span><span>发现机会，连接未来</span></footer></div>;
}

export default function App() {
  return <BrowserRouter><Routes><Route path="/" element={<HomePage />} /><Route path="/competitions/:id" element={<CompetitionDetailPage />} /><Route path="*" element={<HomePage />} /></Routes></BrowserRouter>;
}
