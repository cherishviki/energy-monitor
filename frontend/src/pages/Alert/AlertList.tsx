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
 
   if (loading) return <div style={{ padding: 24, textAlign: 'center', color: '#999' }}>加载中...</div>
 
   return (
     <div>
       <h3 style={{ marginBottom: 16 }}>告警记录</h3>
       <table style={{ width: '100%', borderCollapse: 'collapse', background: '#fff', borderRadius: 4 }}>
         <thead>
           <tr style={{ background: '#f8f9fa', borderBottom: '2px solid #e0e0e0' }}>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>时间</th>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>消息</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>值</th>
             <th style={{ padding: '10px 12px', textAlign: 'center', fontSize: 13, color: '#666' }}>级别</th>
             <th style={{ padding: '10px 12px', textAlign: 'center', fontSize: 13, color: '#666' }}>状态</th>
             <th style={{ padding: '10px 12px', textAlign: 'center', fontSize: 13, color: '#666' }}>操作</th>
           </tr>
         </thead>
         <tbody>
           {alerts.map((a) => (
             <tr key={a.id} style={{ borderBottom: '1px solid #f0f0f0' }}>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{formatDateTime(a.alert_time)}</td>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{a.message}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{formatNumber(a.actual_value)}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'center' }}>{ALERT_SEVERITY[a.severity] || a.severity}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'center' }}>{a.status}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'center' }}>
                 {a.status === 'unconfirmed' && <button onClick={() => handleConfirm(a.id)} style={{ marginRight: 4, padding: '2px 8px', cursor: 'pointer' }}>确认</button>}
                 <button onClick={() => handleResolve(a.id)} style={{ padding: '2px 8px', cursor: 'pointer' }}>解决</button>
               </td>
             </tr>
           ))}
         </tbody>
       </table>
     </div>
   )
 }
