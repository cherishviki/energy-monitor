 import { useEffect, useState } from 'react'
 import { getDevices, deleteDevice } from '../../services/device'
 import { formatDateTime } from '../../utils/format'
 import { DEVICE_STATUS } from '../../utils/constants'
 
 export default function DeviceList() {
   const [devices, setDevices] = useState<any[]>([])
   const [loading, setLoading] = useState(true)
 
   const load = async () => {
     setLoading(true)
     try { const r = await getDevices(); setDevices(r.data || []) } catch {}
     setLoading(false)
   }
   useEffect(() => { load() }, [])
 
   if (loading) return <div style={{ padding: 24, textAlign: 'center', color: '#999' }}>加载中...</div>
 
   return (
     <div>
       <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
         <h3>设备管理</h3>
       </div>
       <table style={{ width: '100%', borderCollapse: 'collapse', background: '#fff', borderRadius: 4 }}>
         <thead>
           <tr style={{ background: '#f8f9fa', borderBottom: '2px solid #e0e0e0' }}>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>设备名称</th>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>编码</th>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>协议</th>
             <th style={{ padding: '10px 12px', textAlign: 'center', fontSize: 13, color: '#666' }}>状态</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>采集间隔</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>创建时间</th>
           </tr>
         </thead>
         <tbody>
           {devices.map((d) => (
             <tr key={d.id} style={{ borderBottom: '1px solid #f0f0f0' }}>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{d.device_name}</td>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{d.device_code}</td>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{d.protocol_type}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'center' }}>{DEVICE_STATUS[d.status] || d.status}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{d.collect_interval}s</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{formatDateTime(d.created_at)}</td>
             </tr>
           ))}
         </tbody>
       </table>
     </div>
   )
 }
