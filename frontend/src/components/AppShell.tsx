import { Link, useLocation } from 'react-router-dom';
import type { ReactNode } from 'react';

export function Icon({name}:{name:string}){return <span className="material-symbols-outlined" aria-hidden="true">{name}</span>}
export function AppShell({children}:{children:ReactNode}){const loc=useLocation();return <div className="app-shell"><m3e-theme id="m3e-theme" color="#6750A4" variant="expressive" scheme="light" motion="expressive" density="0"/><header className="topbar"><Link to="/" className="brand"><span className="brand-mark"><Icon name="bolt"/></span><span>赛事雷达</span></Link><nav className="nav"><Link className={loc.pathname==='/'?'active':''} to="/"><Icon name="home"/>首页</Link><Link className={loc.pathname.startsWith('/competitions')?'active':''} to="/"><Icon name="calendar_month"/>赛事库</Link><Link className={loc.pathname.startsWith('/organizers')?'active':''} to="/organizers"><Icon name="groups"/>开发者社区</Link><Link to="/" className="nav-personal"><Icon name="person"/>我的</Link></nav><m3e-icon-button aria-label="切换主题" class="theme-toggle"><Icon name="dark_mode"/></m3e-icon-button></header><main>{children}</main><footer>赛事时间、奖金、资格与报名状态可能变化，请在报名或引用前核对主办方官方页面。</footer></div>}

