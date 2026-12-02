import { useEffect, useState, useRef } from 'react'
import { getAnomalyDetection, getRecommendations, getEfficiencyScores, getForecast, sendCopilotMessage } from '../../services/ai'
import { Brain, AlertTriangle, Lightbulb, TrendingUp, Gauge, Zap, Send, Loader2, Sparkles } from 'lucide-react'

export default function AIInsights() {
  const [anomaly, setAnomaly] = useState<any>(null)
  const [recs, setRecs] = useState<any[]>([])
  const [efficiency, setEfficiency] = useState<any[]>([])
  const [forecast, setForecast] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [chatMessages, setChatMessages] = useState<{role: string; content: string}[]>([
    {role: 'assistant', content: '您好！我是能耗分析助手。您可以问我关于能耗数据、告警情况、能效评分或节能建议的问题。\n- "这周电费怎么这么高？"\n- "有什么节能建议？"\n- "哪个产线效率最低？"'}
  ])
  const [chatInput, setChatInput] = useState('')
  const [chatLoading, setChatLoading] = useState(false)
  const [forecastPage, setForecastPage] = useState(1)
  const chatEndRef = useRef<HTMLDivElement>(null)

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

  useEffect(() => { chatEndRef.current?.scrollIntoView({ behavior: 'smooth' }) }, [chatMessages])

  const handleChatSubmit = async () => {
    const msg = chatInput.trim()
    if (!msg || chatLoading) return
    setChatInput('')
    setChatMessages(prev => [...prev, { role: 'user', content: msg }])
    setChatLoading(true)
    try {
      const res = await sendCopilotMessage(msg)
      const data = res?.data?.response
      if (data) {
        const reply = [data.intro, data.body, data.suggestion].filter(Boolean).join('\n\n')
        setChatMessages(prev => [...prev, { role: 'assistant', content: reply }])
      } else {
        setChatMessages(prev => [...prev, { role: 'assistant', content: '抱歉，暂时无法分析您的问题，请稍后再试。' }])
      }
    } catch {
      setChatMessages(prev => [...prev, { role: 'assistant', content: '网络连接异常，请检查网络后重试。' }])
    }
    setChatLoading(false)
  }

  const sevBadge = (s: string) => s === 'critical' ? 'badge--danger' : s === 'warning' ? 'badge--warning' : 'badge--info'
  const impactColor = (i: string) => i === 'high' ? 'var(--color-danger)' : i === 'medium' ? 'var(--color-warning)' : 'var(--color-success)'

  const renderContent = (text: string) => {
    const lines = text.split('\n')
    return lines.map((line, i) => {
      const clean = line.replace(/\*\*/g, '').replace(/\*:\*/g, ':')
      if (line.startsWith('**') && line.endsWith('**')) {
        return <div key={i} style={{ fontWeight: 600, fontSize: 14, marginBottom: 6, marginTop: i > 0 ? 10 : 0 }}>{clean}</div>
      }
      if (line.startsWith('- ')) {
        return <div key={i} style={{ paddingLeft: 8, fontSize: 13, marginBottom: 3, color: 'var(--color-text)' }}>{'\u2022'} {line.substring(2)}</div>
      }
      if (line.match(/^\d+\.\s/)) {
        return <div key={i} style={{ paddingLeft: 8, fontSize: 13, marginBottom: 4, color: 'var(--color-text)' }}>{line}</div>
      }
      if (line.trim() === '') return <div key={i} style={{ height: 6 }} />
      return <div key={i} style={{ fontSize: 13, marginBottom: 2, color: 'var(--color-text)', lineHeight: 1.6 }}>{line}</div>
    })
  }

  if (loading) return <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: 300 }}><div style={{ width: 24, height: 24, border: '3px solid var(--color-border)', borderTopColor: 'var(--color-accent)', borderRadius: '50%', animation: 'spin 0.6s linear infinite' }} /></div>

  return (
    <div>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 'var(--space-lg)' }}>
        <Brain size={22} color="var(--color-accent)" />
        <h3 className="page-heading" style={{ margin: 0 }}>AI 智能分析</h3>
      </div>

      {/* Copilot Chat */}
      <div className="card" style={{ marginBottom: 'var(--space-lg)' }}>
        <div className="card-header">
          <h4><Sparkles size={16} style={{ marginRight: 6, color: 'var(--color-accent)' }} />AI 能耗分析助手</h4>
        </div>
        <div style={{ padding: 0 }}>
          <div style={{ height: 320, overflowY: 'auto', padding: '16px 20px', display: 'flex', flexDirection: 'column', gap: 12 }}>
            {chatMessages.map((m, i) => (
              <div key={i} style={{
                display: 'flex', gap: 10, alignItems: 'flex-start',
                flexDirection: m.role === 'user' ? 'row-reverse' as const : 'row',
              }}>
                <div style={{
                  width: 30, height: 30, borderRadius: '50%', flexShrink: 0,
                  display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: 12, fontWeight: 600,
                  background: m.role === 'user' ? 'var(--color-accent)' : 'var(--color-primary)',
                  color: '#fff',
                }}>
                  {m.role === 'user' ? '我' : 'AI'}
                </div>
                <div style={{
                  maxWidth: '80%', padding: '10px 14px', borderRadius: 10,
                  background: m.role === 'user' ? 'var(--color-accent)' : 'var(--color-bg)',
                  color: m.role === 'user' ? '#fff' : 'var(--color-text)',
                  fontSize: 13, lineHeight: 1.6,
                }}>
                  {renderContent(m.content)}
                </div>
              </div>
            ))}
            {chatLoading && (
              <div style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
                <div style={{ width: 30, height: 30, borderRadius: '50%', display: 'flex', alignItems: 'center', justifyContent: 'center', background: 'var(--color-primary)', color: '#fff', fontSize: 12, fontWeight: 600 }}>AI</div>
                <div style={{ padding: '10px 14px', borderRadius: 10, background: 'var(--color-bg)', display: 'flex', alignItems: 'center', gap: 6 }}>
                  <Loader2 size={16} style={{ animation: 'spin 0.6s linear infinite' }} />
                  <span style={{ fontSize: 13, color: 'var(--color-text-muted)' }}>分析中...</span>
                </div>
              </div>
            )}
            <div ref={chatEndRef} />
          </div>
          <div style={{ display: 'flex', gap: 8, padding: '12px 20px', borderTop: '1px solid var(--color-border-light)' }}>
            <input
              value={chatInput}
              onChange={(e) => setChatInput(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && handleChatSubmit()}
              placeholder="输入您的问题，例如：为什么电费这么高？"
              className="form-input"
              style={{ flex: 1 }}
              disabled={chatLoading}
            />
            <button onClick={handleChatSubmit} disabled={chatLoading || !chatInput.trim()} className="btn-primary" style={{ padding: '8px 16px', display: 'flex', alignItems: 'center', gap: 6 }}>
              {chatLoading ? <Loader2 size={16} style={{ animation: 'spin 0.6s linear infinite' }} /> : <Send size={16} />}
              发送
            </button>
          </div>
        </div>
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

      {/* Efficiency Scores & Forecast */}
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
        <div className="card">
          <div className="card-header"><h4><TrendingUp size={16} style={{ marginRight: 6 }} />未来 24h 预测</h4></div>
          <div className="card-body">
{(() => {
              const totalPages = Math.max(1, Math.ceil(forecast.length / 8))
              const start = (forecastPage - 1) * 8
              const pageData = forecast.slice(start, start + 8)
              return forecast.length === 0 ? <div className="empty-state"><p>暂无数据</p></div> : (
                <>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                    {pageData.map((f: any, i: number) => (
                      <div key={i} style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12 }}>
                        <span style={{ width: 40, fontFamily: 'var(--font-mono)', color: 'var(--color-text-muted)' }}>{f.hour}</span>
                        <div style={{ flex: 1, height: 12, borderRadius: 2, overflow: 'hidden' }}>
                          <div style={{ width: (f.value / Math.max(...forecast.map((v) => v.value))) * 100 + '%', height: '100%', background: f.is_peak ? 'var(--color-warning)' : 'var(--color-accent)', borderRadius: 2, opacity: 0.7 }} />
                        </div>
                        <span style={{ width: 60, fontFamily: 'var(--font-mono)', textAlign: 'right', color: 'var(--color-text-secondary)' }}>{f.value.toFixed(0)}</span>
                      </div>
                    ))}
                  </div>
                  {forecast.length > 8 && (
                    <div className="pagination" style={{ marginTop: 8, padding: 0 }}>
                      <button onClick={() => setForecastPage(Math.max(1, forecastPage - 1))}
                        disabled={forecastPage <= 1}
                        style={{ padding: '2px 10px', fontSize: 11 }}>上一页</button>
                      <span style={{ fontSize: 11, color: 'var(--color-text-muted)' }}>{forecastPage}/{totalPages}</span>
                      <button onClick={() => setForecastPage(Math.min(totalPages, forecastPage + 1))}
                        disabled={forecastPage >= totalPages}
                        style={{ padding: '2px 10px', fontSize: 11 }}>下一页</button>
                    </div>
                  )}
                </>
              )
            })()}
          </div>
        </div>
      </div>
    </div>
  )
}
