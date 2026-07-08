 import { useEffect, useState } from 'react'
 import { getAlerts, confirmAlert, resolveAlert } from '../../services/alert'
 import { formatDateTime, formatNumber } from '../../utils/format'
 import { ALERT_SEVERITY } from '../../utils/constants'
 
 export default function AlertList() {
   const [alerts, setAlerts] = useState<any[]>([])
   const [loading, setLoading] = useState(true)
 
   const load = async () => {
     setLoading(true)
     try { const r = await getAlerts(); setAlerts(r.data || []) } catch {}
     setLoading(false)
   }
 
   useEffect(() => { load() }, [])
 
   const handleConfirm = async (id: number) => { await confirmAlert(id); load() }
   const handleResolve = async (id: number) => { await resolveAlert(id); load() }
 
   if (loading) return <div style={{ padding: 24, textAlign: 'center', color: 'var(--color-text-muted)' }}>加载中...</div>
 
   return (
     <div>
       <h3 className="page-heading">告警记录</h3>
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
           {alerts.map((a) => (
             <tr key={a.id}>
               <td>{formatDateTime(a.alert_time)}</td>
               <td>{a.message}</td>
               <td style={{ textAlign: 'right' }}>{formatNumber(a.actual_value)}</td>
               <td style={{ textAlign: 'center' }}>{ALERT_SEVERITY[a.severity] || a.severity}</td>
               <td style={{ textAlign: 'center' }}>{a.status}</td>
               <td style={{ textAlign: 'center' }}>
                 {a.status === 'unconfirmed' && <button onClick={() => handleConfirm(a.id)} className="btn-secondary" style={{ padding: '2px 8px', fontSize: 12 }}>确认</button>}
                 <button onClick={() => handleResolve(a.id)} className="btn-danger" style={{ padding: '2px 8px', fontSize: 12 }}>解决</button>
               </td>
             </tr>
           ))}
         </tbody>
       </table>
     </div>
   )
 }
