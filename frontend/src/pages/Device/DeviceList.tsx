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
 
   if (loading) return <div style={{ padding: 24, textAlign: 'center', color: 'var(--color-text-muted)' }}>加载中...</div>
 
   return (
     <div>
       <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
         <h3>设备管理</h3>
       </div>
       <table className="data-table">
         <thead>
           <tr>
             <th>设备名称</th>
             <th>编码</th>
             <th>协议</th>
             <th style={{ textAlign: 'center' }}>状态</th>
             <th style={{ textAlign: 'right' }}>采集间隔</th>
             <th style={{ textAlign: 'right' }}>创建时间</th>
           </tr>
         </thead>
         <tbody>
           {devices.map((d) => (
             <tr key={d.id}>
               <td>{d.device_name}</td>
               <td>{d.device_code}</td>
               <td>{d.protocol_type}</td>
               <td style={{ textAlign: 'center' }}>{DEVICE_STATUS[d.status] || d.status}</td>
               <td style={{ textAlign: 'right' }}>{d.collect_interval}s</td>
               <td style={{ textAlign: 'right' }}>{formatDateTime(d.created_at)}</td>
             </tr>
           ))}
         </tbody>
       </table>
     </div>
   )
 }
