import { useEffect, useState } from 'react'
 import { getAlerts, confirmAlert, resolveAlert } from '../../services/alert'
 import { formatDateTime, formatNumber } from '../../utils/format'
 import { ALERT_SEVERITY } from '../../utils/constants'
 
 export default function AlertList() {
   const [alerts, setAlerts] = useState<any[]>([])
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const pageSize = 20
  const [loading, setLoading] = useState(true)
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set())
  const [jumpPage, setJumpPage] = useState('')
  const [severityFilter, setSeverityFilter] = useState('')
  const [startDateFilter, setStartDateFilter] = useState('')
  const [endDateFilter, setEndDateFilter] = useState('')
  const [critCount, setCritCount] = useState(0)
  const [warnCount, setWarnCount] = useState(0)
  const [infoCount, setInfoCount] = useState(0)

  const filterBySeverity = (sev: string) => {
    setSeverityFilter(sev)
    setPage(1)
  }

  const load = async () => {
    setLoading(true)
    try {
      const r = await getAlerts(page, pageSize, severityFilter, startDateFilter, endDateFilter)
      setAlerts(r.data?.alerts || [])
      setTotal(r.meta?.total || 0)
      const sc = r.data?.severity_counts || {}
      setCritCount(sc.critical || 0)
      setWarnCount(sc.warning || 0)
      setInfoCount(sc.info || 0)
    } catch {}
    setLoading(false)
  }

  useEffect(() => { load() }, [page, severityFilter, startDateFilter, endDateFilter])

	const sortedAlerts = [...alerts].sort((a: any, b: any) => {
     const order: Record<string, number> = { confirmed: 1, unconfirmed: 0, resolved: 2 }
    return (order[a.status] || 0) - (order[b.status] || 0)
  })
 
  const allSelected = alerts.length > 0 && alerts.every(a => selectedIds.has(a.id))
  const toggleSelect = (id: number) => {
    const next = new Set(selectedIds)
    if (next.has(id)) next.delete(id); else next.add(id)
    setSelectedIds(next)
  }
  const toggleSelectAll = () => {
    if (allSelected) setSelectedIds(new Set())
    else setSelectedIds(new Set(alerts.map(a => a.id)))
  }
  const handleBatchConfirm = async () => {
    await Promise.all(Array.from(selectedIds).map(id => confirmAlert(id)))
    setSelectedIds(new Set()); load()
  }
  const handleBatchResolve = async () => {
    await Promise.all(Array.from(selectedIds).map(id => resolveAlert(id)))
    setSelectedIds(new Set()); load()
  }

  const handleConfirm = async (id: number) => { await confirmAlert(id); load() }
   const handleResolve = async (id: number) => { await resolveAlert(id); load() }
 
   if (loading) return <div style={{ padding: 24, textAlign: 'center', color: 'var(--color-text-muted)' }}>加载中...</div>
 
   return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 'var(--space-md)' }}>
        <h3 className="page-heading" style={{ margin: 0 }}>告警记录</h3>
        <div style={{ display: 'flex', gap: 10 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, padding: '4px 12px', background: '#FEF2F2', borderRadius: 6, fontSize: 13 }}>
            <span style={{ width: 8, height: 8, borderRadius: '50%', background: 'var(--color-danger)' }} />
            <span>严重</span>
            <strong style={{ fontSize: 14, color: 'var(--color-danger)' }}>{critCount}</strong>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, padding: '4px 12px', background: '#FFFBEB', borderRadius: 6, fontSize: 13 }}>
            <span style={{ width: 8, height: 8, borderRadius: '50%', background: 'var(--color-warning)' }} />
            <span>警告</span>
            <strong style={{ fontSize: 14, color: '#D97706' }}>{warnCount}</strong>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, padding: '4px 12px', background: '#EFF6FF', borderRadius: 6, fontSize: 13 }}>
            <span style={{ width: 8, height: 8, borderRadius: '50%', background: 'var(--color-info)' }} />
            <span>提示</span>
            <strong style={{ fontSize: 14, color: '#2563EB' }}>{infoCount}</strong>
          </div>
        </div>
      </div>
      {selectedIds.size > 0 && (
        <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 12, padding: '8px 14px', background: 'var(--color-bg)', borderRadius: 'var(--radius-sm)' }}>
          <span style={{ fontSize: 13, color: 'var(--color-text)' }}>已选择 {selectedIds.size} 条</span>
          <button className="btn-primary" style={{ padding: '4px 14px', fontSize: 12 }} onClick={handleBatchConfirm}>批量确认</button>
          <button className="btn-danger" style={{ padding: '4px 14px', fontSize: 12 }} onClick={handleBatchResolve}>批量解除</button>
        </div>
      )}

             {/* Filter bar */}
  <div style={{ display: 'flex', gap: 8, marginBottom: 12, flexWrap: 'wrap', alignItems: 'center' }}>
        <button onClick={() => filterBySeverity('')}
          className="btn-secondary"
          style={{ padding: '4px 12px', fontSize: 12, background: severityFilter === '' ? 'var(--color-primary)' : '', color: severityFilter === '' ? '#fff' : '' }}>全部</button>
        <button onClick={() => filterBySeverity('critical')}
          className="btn-secondary"
          style={{ padding: '4px 12px', fontSize: 12, background: severityFilter === 'critical' ? 'var(--color-primary)' : '', color: severityFilter === 'critical' ? '#fff' : 'var(--color-danger)' }}>严重</button>
        <button onClick={() => filterBySeverity('warning')}
          className="btn-secondary"
          style={{ padding: '4px 12px', fontSize: 12, background: severityFilter === 'warning' ? 'var(--color-primary)' : '', color: severityFilter === 'warning' ? '#fff' : '#D97706' }}>警告</button>
        <button onClick={() => filterBySeverity('info')}
          className="btn-secondary"
          style={{ padding: '4px 12px', fontSize: 12, background: severityFilter === 'info' ? 'var(--color-primary)' : '', color: severityFilter === 'info' ? '#fff' : '#2563EB' }}>提示</button>
        <input type="date" value={startDateFilter}
          onChange={e => { setStartDateFilter(e.target.value); setPage(1); load() }}
          style={{ padding: '2px 8px', fontSize: 12, border: '1px solid var(--color-border)', borderRadius: 4 }}
          placeholder="开始" />
        <input type="date" value={endDateFilter}
          onChange={e => { setEndDateFilter(e.target.value); setPage(1); load() }}
          style={{ padding: '2px 8px', fontSize: 12, border: '1px solid var(--color-border)', borderRadius: 4 }}
          placeholder="结束" />
        {(severityFilter || startDateFilter || endDateFilter) && (
          <button onClick={() => { setSeverityFilter(''); setStartDateFilter(''); setEndDateFilter(''); setPage(1) }}
            className="btn-danger"
            style={{ padding: '4px 12px', fontSize: 12 }}>清除</button>
        )}
      </div>

       <table className="data-table">
         <thead>
           <tr>
             <th>时间</th>
             <th>消息</th>
             <th style={{ textAlign: 'right' }}>值</th>
             <th style={{ textAlign: 'center' }}>级别</th>
             <th style={{ textAlign: 'center' }}>状态</th>
             <th style={{ textAlign: 'center' }}>操作</th>
           </tr>
         </thead>
         <tbody>
           {sortedAlerts.map((a) => (
             <tr key={a.id}>
               <td>{formatDateTime(a.alert_time)}</td>
               <td>{a.message}</td>
               <td style={{ textAlign: 'right' }}>{formatNumber(a.actual_value)}</td>
               <td style={{ textAlign: 'center' }}><span className={'badge ' + (a.severity === 'critical' ? 'badge--danger' : a.severity === 'warning' ? 'badge--warning' : 'badge--info')}>{ALERT_SEVERITY[a.severity] || a.severity}</span></td>
               <td style={{ textAlign: 'center' }}><span className={'badge ' + (a.status === 'unconfirmed' ? 'badge--warning' : a.status === 'confirmed' ? 'badge--info' : 'badge--success')}>{a.status === 'unconfirmed' ? '未确认' : a.status === 'confirmed' ? '已确认' : '已解决'}</span></td>
               <td style={{ textAlign: 'center' }}>
                {a.status === 'unconfirmed' && <><button onClick={() => handleConfirm(a.id)} className="btn-secondary" style={{ padding: '2px 8px', fontSize: 12 }}>确认</button><button onClick={() => handleResolve(a.id)} className="btn-danger" style={{ padding: '2px 8px', fontSize: 12, marginLeft: 4 }}>解决</button></>}
                {a.status === 'confirmed' && <button onClick={() => handleResolve(a.id)} className="btn-danger" style={{ padding: '2px 8px', fontSize: 12 }}>解决</button>}
               </td>
             </tr>
           ))}
         </tbody>
       </table>
      <div className="pagination">
        <button disabled={page <= 1} onClick={() => setPage(page - 1)}>
          上一页
        </button>
        <span style={{ fontSize: 13, color: 'var(--color-text-secondary)' }}>
          第 {page} / {Math.ceil(total / pageSize) || 1} 页（共 {total} 条）
        </span>
        <input className="form-input" type="number" min={1} max={Math.ceil(total / pageSize) || 1}
          value={jumpPage} onChange={(e) => setJumpPage(e.target.value)}
          placeholder="页号"
          style={{ width: 60, padding: '2px 8px', fontSize: 12, textAlign: 'center' }}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              const p = parseInt(jumpPage)
              if (p >= 1 && p <= Math.ceil(total / pageSize)) { setPage(p); setJumpPage('') }
            }
          }} />
        <button className="btn-secondary" style={{ padding: '2px 10px', fontSize: 12 }}
          onClick={() => {
            const p = parseInt(jumpPage)
            if (p >= 1 && p <= Math.ceil(total / pageSize)) { setPage(p); setJumpPage('') }
          }}>跳转</button>
        <button disabled={page >= Math.ceil(total / pageSize)} onClick={() => setPage(page + 1)}>
          下一页
        </button>
      </div>
     </div>
   )
 }
