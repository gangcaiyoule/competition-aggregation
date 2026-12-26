import { useMemo, useState } from 'react';

type Competition = {
  id: string;
  status: '报名中' | '即将截止' | '线上';
  title: string;
  subtitle: string;
  date: string;
  mode: '线上' | '线下';
  tone: 'plum' | 'paper' | 'lime' | 'sky' | 'coral';
  size: 'feature' | 'standard' | 'compact';
  image?: string;
  action?: 'detail' | 'arrow';
};

const competitions: Competition[] = [
  { id: 'global-dev', status: '报名中', title: '全球开发者\n创新挑战赛', subtitle: '用代码连接未来 · 赢取丰厚奖励', date: '12.20 – 01.15', mode: '线上', tone: 'plum', size: 'feature', image: '/imagegen/code-laptop.png', action: 'detail' },
  { id: 'opensource', status: '即将截止', title: '开源之夏\n黑客松大赛', subtitle: '开源共建 · 创意无限', date: '12.18 截止', mode: '线上', tone: 'paper', size: 'standard', image: '/imagegen/hero-trophy.png', action: 'detail' },
  { id: 'ai-future', status: '报名中', title: 'AI+未来\n开发者大赛', subtitle: '探索 AI，创造未来', date: '12.25 – 01.16', mode: '线上', tone: 'lime', size: 'standard', image: '/imagegen/ai-robot.png', action: 'detail' },
  { id: 'creative-code', status: '线上', title: '创意编程挑战赛', subtitle: '用创意点亮世界', date: '12.28 – 01.08', mode: '线上', tone: 'sky', size: 'compact', image: '/imagegen/code-laptop.png', action: 'arrow' },
  { id: 'algorithm', status: '报名中', title: '高校算法\n邀请赛', subtitle: '算法竞技 · 智启未来', date: '12.20 – 01.05', mode: '线上', tone: 'coral', size: 'compact', image: '/imagegen/checkered-flag.png', action: 'arrow' },
  { id: 'marathon', status: '即将截止', title: '开发者创想马拉松', subtitle: '72小时 · 创造无限可能', date: '12.19 截止', mode: '线上', tone: 'plum', size: 'compact', image: '/imagegen/lightning-burst.png', action: 'detail' },
];

const filters = ['近期赛事', '报名中', '即将截止'];

function Icon({ children, className = '' }: { children: string; className?: string }) {
  return <span className={`material-symbols-outlined ${className}`} aria-hidden="true">{children}</span>;
}

function Brand() {
  return <a className="brand" href="#top" aria-label="赛事雷达首页">
    <span className="brand-mark"><Icon>bolt</Icon></span>
    <span className="brand-name">赛事雷达</span>
  </a>;
}

function Header({ onSearch }: { onSearch: () => void }) {
  return <header className="site-header" id="top">
    <Brand />
    <nav className="main-nav" aria-label="主导航">
      <a className="nav-link active" href="#top">首页</a>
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

function StatusBadge({ status }: { status: Competition['status'] }) {
  const icon = status === '报名中' ? 'fiber_manual_record' : status === '即将截止' ? 'schedule' : 'play_circle';
  return <span className={`status-badge ${status === '报名中' ? 'is-open' : status === '即将截止' ? 'is-ending' : 'is-online'}`}><Icon>{icon}</Icon>{status}</span>;
}

function CompetitionCard({ item }: { item: Competition }) {
  return <article className={`competition-card card-${item.tone} card-${item.size}`}>
    <div className="card-copy">
      <StatusBadge status={item.status} />
      <h2>{item.title.split('\n').map((line) => <span key={line}>{line}</span>)}</h2>
      <p>{item.subtitle}</p>
      <div className="meta-row"><span><Icon>calendar_month</Icon>{item.date}</span><span className="meta-separator">|</span><span><Icon>location_on</Icon>{item.mode}</span></div>
      {item.action === 'detail' ? <button className="card-action">查看详情 <Icon>arrow_forward</Icon></button> : <button className="round-action" aria-label={`查看${item.title.replace('\n', '')}详情`}><Icon>arrow_forward</Icon></button>}
    </div>
    {item.image && <img className="card-image" src={item.image} alt="" />}
    <span className="card-orb orb-one" /><span className="card-orb orb-two" />
  </article>;
}

function App() {
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState('近期赛事');
  const [mode, setMode] = useState('线上');
  const [notice, setNotice] = useState('');
  const visible = useMemo(() => competitions.filter((item) => {
    const matchesQuery = !query || `${item.title}${item.subtitle}`.toLowerCase().includes(query.toLowerCase());
    const matchesFilter = filter === '近期赛事' || item.status === filter;
    const matchesMode = mode === '全部' || item.mode === mode;
    return matchesQuery && matchesFilter && matchesMode;
  }), [filter, mode, query]);

  const submitSearch = () => setNotice(query ? `已为你筛选“${query}”` : '请输入赛事关键词开始搜索');

  return <div className="app-shell">
    <div className="ambient ambient-top" /><div className="ambient ambient-side" />
    <Header onSearch={() => document.querySelector<HTMLInputElement>('.search-bar input')?.focus()} />
    <main>
      <section className="hero" aria-labelledby="hero-title">
        <div className="hero-copy">
          <p className="eyebrow">DEVELOPER COMPETITION RADAR</p>
          <h1 id="hero-title">查找适合你的<br /><em>开发者赛事</em></h1>
          <SearchBar value={query} onChange={setQuery} onSubmit={submitSearch} />
          {notice && <p className="search-notice" role="status">{notice}</p>}
        </div>
        <div className="hero-art" aria-hidden="true"><img src="/imagegen/hero-trophy.png" alt="" /></div>
      </section>
      <section className="toolbar" aria-label="赛事筛选">
        <div className="filter-pills">{filters.map((item) => <button key={item} onClick={() => setFilter(item)} className={`filter-pill ${filter === item ? 'selected' : ''}`}><Icon>{item === '近期赛事' ? 'local_fire_department' : item === '报名中' ? 'fiber_manual_record' : 'schedule'}</Icon>{item}</button>)}</div>
        <label className="mode-select"><span className="sr-only">赛事形式</span><select value={mode} onChange={(event) => setMode(event.target.value)}><option>线上</option><option>线下</option><option>全部</option></select><Icon>expand_more</Icon></label>
      </section>
      <section className="competition-grid" id="competitions" aria-live="polite">
        {visible.length ? visible.map((item) => <CompetitionCard key={item.id} item={item} />) : <div className="empty-state"><Icon>search_off</Icon><h2>暂时没有匹配的赛事</h2><p>换个关键词或筛选条件试试。</p></div>}
      </section>
    </main>
    <footer><span>赛事雷达</span><span>发现机会，连接未来</span></footer>
  </div>;
}

export default App;
