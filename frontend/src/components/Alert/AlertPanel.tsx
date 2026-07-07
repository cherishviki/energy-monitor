 interface Alert {
   id: number
   device_id: number
   alert_time: string
   actual_value: number
   message: string
   severity: string
   status: string
 }
 
 interface Props {
   alerts: Alert[]
   onConfirm?: (id: number) => void
   onResolve?: (id: number) => void
 }
 
 export default function AlertPanel({ alerts, onConfirm, onResolve }: Props) {
   const sevColor: Record<string, string> = { info: '#3498DB', warning: '#F39C12', critical: '#E74C3C' }
 
   return (
     <div>
       {alerts.length === 0 ? (
         <div style={{ padding: 24, textAlign: 'center', color: '#999' }}>暂无告警</div>
       ) : (
         alerts.map((a) => (
           <div key={a.id} style={{
             padding: '10px 12px', marginBottom: 8, background: '#fff',
             borderLeft: `4px solid ${sevColor[a.severity] || '#999'}`,
             borderRadius: 4, fontSize: 13,
           }}>
             <div style={{ fontWeight: 600, marginBottom: 4 }}>{a.message}</div>
             <div style={{ color: '#666', fontSize: 12 }}>
               设备 #{a.device_id} | {a.alert_time} | 值: {a.actual_value}
             </div>
             {a.status === 'unconfirmed' && onConfirm && (
               <button onClick={() => onConfirm(a.id)} style={{ marginTop: 6, padding: '2px 8px', fontSize: 12, cursor: 'pointer' }}>
                 确认
               </button>
             )}
           </div>
         ))
       )}
     </div>
   )
 }
