 import { useEffect, useState } from 'react'
 import { getKpiList, createKpi } from '../../services/analysis'
 
 export default function KpiManagement() {
   const [kpis, setKpis] = useState<any[]>([])
   const [showForm, setShowForm] = useState(false)
   const [form, setForm] = useState({ line_id: 1, target_period: '', target_value: 0, unit: 'kWh' })
 
   const load = async () => {
     try { const r = await getKpiList(); setKpis(r.data || []) } catch {}
   }
   useEffect(() => { load() }, [])
 
   const handleCreate = async () => {
     await createKpi({ ...form, target_value: Number(form.target_value) })
     setShowForm(false)
     setForm({ line_id: 1, target_period: '', target_value: 0, unit: 'kWh' })
     load()
   }
 
   return (
     <div>
       <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
         <h3>KPI 管理</h3>
         <button onClick={() => setShowForm(!showForm)} style={{ padding: '6px 16px', background: '#1A5276', color: '#fff', border: 'none', borderRadius: 4, cursor: 'pointer' }}>
           新建 KPI
         </button>
       </div>
       {showForm && (
         <div style={{ background: '#fff', padding: 16, borderRadius: 4, marginBottom: 16, display: 'flex', gap: 8 }}>
           <input placeholder="目标月份 (2026-07)" value={form.target_period} onChange={(e) => setForm({ ...form, target_period: e.target.value })}
             style={{ padding: '6px 12px', border: '1px solid #d0d0d0', borderRadius: 4, fontSize: 13 }} />
           <input type="number" placeholder="目标值" value={form.target_value} onChange={(e) => setForm({ ...form, target_value: Number(e.target.value) })}
             style={{ padding: '6px 12px', border: '1px solid #d0d0d0', borderRadius: 4, fontSize: 13 }} />
           <button onClick={handleCreate} style={{ padding: '6px 16px', background: '#27AE60', color: '#fff', border: 'none', borderRadius: 4, cursor: 'pointer' }}>
             保存
           </button>
         </div>
       )}
       <table style={{ width: '100%', borderCollapse: 'collapse', background: '#fff', borderRadius: 4 }}>
         <thead>
           <tr style={{ background: '#f8f9fa', borderBottom: '2px solid #e0e0e0' }}>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>周期</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>目标值</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>实际值</th>
             <th style={{ padding: '10px 12px', textAlign: 'center', fontSize: 13, color: '#666' }}>单位</th>
           </tr>
         </thead>
         <tbody>
           {kpis.map((k) => (
             <tr key={k.id} style={{ borderBottom: '1px solid #f0f0f0' }}>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{k.target_period}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{k.target_value}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{k.actual_value ?? '-'}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'center' }}>{k.unit}</td>
             </tr>
           ))}
         </tbody>
       </table>
     </div>
   )
 }
