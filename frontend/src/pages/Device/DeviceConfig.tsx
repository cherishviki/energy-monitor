 import { useState } from 'react'
 
 export default function DeviceConfig() {
   const [form, setForm] = useState({
     device_name: '', device_code: '', energy_type_id: 1,
     line_id: 1, protocol_type: 'modbus', protocol_config: '{}',
     collect_interval: 60, location: '',
   })
 
   return (
     <div>
       <h3 style={{ marginBottom: 16 }}>采集配置</h3>
       <div style={{ background: '#fff', borderRadius: 4, padding: 24, maxWidth: 600 }}>
         <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
           {Object.entries(form).map(([key, val]) => (
             <div key={key}>
               <label style={{ display: 'block', fontSize: 12, color: '#666', marginBottom: 4 }}>{key}</label>
               <input value={val as string} onChange={(e) => setForm({ ...form, [key]: e.target.value })}
                 style={{ width: '100%', padding: '6px 10px', border: '1px solid #d0d0d0', borderRadius: 4, fontSize: 13 }} />
             </div>
           ))}
         </div>
         <button style={{ marginTop: 16, padding: '8px 24px', background: '#1A5276', color: '#fff', border: 'none', borderRadius: 4, cursor: 'pointer' }}>
           保存配置
         </button>
       </div>
     </div>
   )
 }
