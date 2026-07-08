import { useEffect, useState } from 'react'
import { getAnomalyDetection, getRecommendations, getEfficiencyScores, getForecast } from '../../services/ai'
import { Brain, AlertTriangle, Lightbulb, TrendingUp, Gauge, Zap } from 'lucide-react'

export default function AIInsights() {
  const [anomaly, setAnomaly] = useState<any>(null)
  const [recs, setRecs] = useState<any[]>([])
  const [efficiency, setEfficiency] = useState<any[]>([])
  const [forecast, setForecast] = useState<any[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const load = async () => {
      try {
        const [ar, rr, er, fr] = await Promise.all([
          getAnomalyDetection(), getRecommendations(), getEfficiencyScores(), getForecast()
        ])
        setAnomaly(ar.data)
        setRecs(rr.data?.recommendations || [])
        setEfficiency(er.data?.lines || [])
        setForecast(fr.data?.forecast || [])
      } catch {}
      setLoading(false)
    }
    load()
    const interval = setInterval(load, 60000)
    return () => clearInterval(interval)
  }, [])

  const sevBadge = (s: string) => s === 'critical' ? 'badge--danger' : s === 'warning' ? 'badge--warning' : 'badge--info'
  const impactColor = (i: string) => i === 'high' ? 'var(--color-danger)' : i === 'medium' ? 'var(--color-warning)' : 'var(--color-success)'

  if (loading) return <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: 300 }}><div style={{ width: 24, height: 24, border: '3px solid var(--color-border)', borderTopColor: 'var(--color-accent)', borderRadius: '50%', animation: 'spin 0.6s linear infinite' }} /></div>

  return (
    <div>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 'var(--space-lg)' }}>
        <Brain size={22} color="var(--color-accent)" />
        <h3 className="page-heading" style={{ margin: 0 }}>AI 智能分析</h3>
      </div>

      {/* Anomaly Detection */}
      <div className="card" style={{ marginBottom: 'var(--space-lg)' }}>
        <div className="card-header">
          <h4><AlertTriangle size={16} style={{ marginRight: 6 }} />异常检测</h4>
          <span className={'badge ' + (anomaly?.status === 'normal' ? 'badge--success' : 'badge--warning')}>
            {anomaly?.status === 'normal' ? '正常' : '有异常'}
          </span>
        </div>
        <div className="card-body" style={{ paddingBottom: anomaly?.anomalies?.length ? 16 : 12 }}>
          {!anomaly?.anomalies?.length ? (
            <div className="empty-state"><p>{anomaly?.message || '暂无数据'}</p></div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {anomaly.anomalies.map((a: any, i: number) => (
                <div key={i} style={{ display: 'flex', alignItems: 'flex-start', gap: 10, padding: '10px 12px', background: 'var(--color-bg)', borderRadius: 6 }}>
                  <span className={'badge ' + sevBadge(a.severity)} style={{ flexShrink: 0, marginTop: 1 }}>{a.severity}</span>
                  <div style={{ flex: 1, minWidth: 0 }}>
                    <div style={{ fontSize: 13, color: 'var(--color-text)' }}>{a.message}</div>
                    {a.current > 0 && <div style={{ fontSize: 12, color: 'var(--color-text-muted)', marginTop: 2 }}>
                      当前: <strong>{a.current.toFixed(1)}</strong> / 预期: {a.expected.toFixed(1)}
                    </div>}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Recommendations */}
      <div className="card" style={{ marginBottom: 'var(--space-lg)' }}>
        <div className="card-header">
          <h4><Lightbulb size={16} style={{ marginRight: 6 }} />节能建议</h4>
        </div>
        <div className="card-body">
          {recs.length === 0 ? <div className="empty-state"><p>暂无建议</p></div> : (
            <div style={{ display: 'grid', gap: 10 }}>
              {recs.map((r: any) => (
                <div key={r.id} style={{ display: 'flex', gap: 12, padding: '12px 14px', background: 'var(--color-bg)', borderRadius: 6, alignItems: 'flex-start' }}>
                  <div style={{ flexShrink: 0, width: 36, height: 36, borderRadius: 8, background: impactColor(r.impact) + '20', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                    <Zap size={16} color={impactColor(r.impact)} />
                  </div>
                  <div style={{ flex: 1 }}>
                    <div style={{ fontSize: 13, fontWeight: 600, color: 'var(--color-text)', marginBottom: 4 }}>{r.title}</div>
                    <div style={{ fontSize: 12, color: 'var(--color-text-secondary)', lineHeight: 1.5 }}>{r.description}</div>
                  </div>
                  <span className={'badge ' + (r.impact === 'high' ? 'badge--danger' : r.impact === 'medium' ? 'badge--warning' : 'badge--info')} style={{ flexShrink: 0, marginTop: 2 }}>
                    {r.impact === 'high' ? '高优先级' : r.impact === 'medium' ? '中优先级' : '低优先级'}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Efficiency Scores */}
      <div className="grid-2" style={{ marginBottom: 'var(--space-lg)' }}>
        <div className="card">
          <div className="card-header"><h4><Gauge size={16} style={{ marginRight: 6 }} />产线能效评分</h4></div>
          <div className="card-body">
            {efficiency.length === 0 ? <div className="empty-state"><p>暂无数据</p></div> : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                {efficiency.map((e: any, i: number) => (
                  <div key={i} style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                    <div style={{ flex: 1, fontSize: 13 }}>{e.line_name}</div>
                    <div style={{ width: 120, height: 8, background: 'var(--color-border)', borderRadius: 4, position: 'relative', overflow: 'hidden' }}>
                      <div style={{ width: e.score + '%', height: '100%', background: e.score >= 90 ? 'var(--color-success)' : e.score >= 75 ? 'var(--color-accent)' : e.score >= 60 ? 'var(--color-warning)' : 'var(--color-danger)', borderRadius: 4, transition: 'width 0.5s ease' }} />
                    </div>
                    <span className={'badge ' + (e.grade === 'A' ? 'badge--success' : e.grade === 'B' ? 'badge--info' : e.grade === 'C' ? 'badge--warning' : 'badge--danger')} style={{ width: 36, textAlign: 'center' }}>{e.grade}</span>
                    <span style={{ fontSize: 12, fontFamily: 'var(--font-mono)', color: 'var(--color-text-muted)', width: 40, textAlign: 'right' }}>{e.score.toFixed(0)}</span>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* Forecast */}
        <div className="card">
          <div className="card-header"><h4><TrendingUp size={16} style={{ marginRight: 6 }} />未来 24h 预测</h4></div>
          <div className="card-body">
            {forecast.length === 0 ? <div className="empty-state"><p>暂无数据</p></div> : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                {forecast.slice(0, 12).map((f: any, i: number) => (
                  <div key={i} style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12 }}>
                    <span style={{ width: 40, fontFamily: 'var(--font-mono)', color: 'var(--color-text-muted)' }}>{f.hour}</span>
                    <div style={{ flex: 1, height: 12, background: f.is_peak ? 'var(--color-bg)' : '#F0FDF4', borderRadius: 2, position: 'relative', overflow: 'hidden' }}>
                      <div style={{ width: Math.max(10, (f.value / (forecast[0]?.value || 1)) * 100) + '%', height: '100%', background: f.is_peak ? 'var(--color-warning)' : 'var(--color-accent)', borderRadius: 2, opacity: 0.7 }} />
                    </div>
                    <span style={{ width: 60, fontFamily: 'var(--font-mono)', textAlign: 'right', color: 'var(--color-text-secondary)' }}>{f.value.toFixed(0)}</span>
                  </div>
                ))}
                {forecast.length > 12 && (
                  <div style={{ textAlign: 'center', fontSize: 12, color: 'var(--color-text-muted)', marginTop: 4 }}>...共 24 小时</div>
                )}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
