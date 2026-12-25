import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { getCompetition } from '../api/client';
import type { CompetitionItem } from '../api/types';
import { AppShell, Icon } from '../components/AppShell';
import { formatDate, statusLabel, typeLabel } from '../utils/format';

export function CompetitionDetailPage(){
  const { id='' } = useParams();
  const [item,setItem] = useState<CompetitionItem|null>(null);
  const [error,setError] = useState('');
  useEffect(()=>{ getCompetition(id).then(setItem).catch(e=>setError(e instanceof Error?e.message:'加载失败')); },[id]);
  return <AppShell><div className="detail-page"><Link className="back" to="/"><Icon name="arrow_back"/>返回赛事列表</Link>
    {error ? <div className="state error"><Icon name="error"/>{error}</div> : !item ? <div className="state"><m3e-loading-indicator/>加载中…</div> :
      <m3e-card variant="filled" class="detail-card"><div className="detail-card-inner">
        <div className="detail-kicker"><span className="status-chip open">{statusLabel(item.status)}</span><span>{typeLabel(item.competition_type)}</span></div>
        <h1>{item.title}</h1>
        <p className="detail-organizer">{item.organizer||item.company||'开发者社区'}</p>
        <div className="date-grid"><div><span>报名截止</span><strong>{formatDate(item.registration_deadline)}</strong></div><div><span>作品提交截止</span><strong>{formatDate(item.submission_deadline)}</strong></div></div>
        <h2>赛事简介</h2><p className="detail-summary">{item.summary||'暂无赛事简介。'}</p><m3e-divider/>
        <div className="detail-actions">{item.official_url&&<m3e-button variant="filled" href={item.official_url} target="_blank">前往官方报名 <Icon name="open_in_new"/></m3e-button>}{item.source_url&&<m3e-button variant="outlined" href={item.source_url} target="_blank">查看来源</m3e-button>}</div>
      </div></m3e-card>}
  </div></AppShell>;
}
