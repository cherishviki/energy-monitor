 import { useEffect, useState } from 'react'
 import { getAlertRules, createAlertRule } from '../../services/alert'
 
 export default function AlertRules() {
   const [rules, setRules] = useState<any[]>([])
   const [showForm, setShowForm] = useState(false)
   const [form, setForm] = useState({ rule_name: '', alert_type: 'threshold', severity: 'warning', enabled: true })
 
   const load = async () => {
     try { const r = await getAlertRules(); setRules(r.data || []) } catch {}
   }
   useEffect(() => { load() }, [])
 
   const handleCreate = async () => {
     await createAlertRule({ ...form, condition: '{}' })
     setShowForm(false)
     setForm({ rule_name: '', alert_type: 'threshold', severity: 'warning', enabled: true })
     load()
   }
 
   return (
     <div>
       <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
         <h3>告警规则</h3>
         <button onClick={() => setShowForm(!showForm)} style={{ padding: '6px 16px', background: '#1A5276', color: '#fff', border: 'none', borderRadius: 4, cursor: 'pointer' }}>
           {showForm ? '取消' : '新建规则'}
         </button>
       </div>
 
       {showForm && (
         <div style={{ background: '#fff', padding: 16, borderRadius: 4, marginBottom: 16 }}>
           <input placeholder="规则名称" value={form.rule_name} onChange={(e) => setForm({ ...form, rule_name: e.target.value })}
             style={{ padding: '6px 12px', border: '1px solid #d0d0d0', borderRadius: 4, marginRight: 8, fontSize: 13 }} />
           <select value={form.severity} onChange={(e) => setForm({ ...form, severity: e.target.value })}
             style={{ padding: '6px 12px', border: '1px solid #d0d0d0', borderRadius: 4, marginRight: 8, fontSize: 13 }}>
             <option value="info">信息</option>
             <option value="warning">警告</option>
             <option value="critical">严重</option>
           </select>
           <button onClick={handleCreate} style={{ padding: '6px 16px', background: '#27AE60', color: '#fff', border: 'none', borderRadius: 4, cursor: 'pointer' }}>
             保存
           </button>
         </div>
       )}
 
       <table style={{ width: '100%', borderCollapse: 'collapse', background: '#fff', borderRadius: 4 }}>
         <thead>
           <tr style={{ background: '#f8f9fa', borderBottom: '2px solid #e0e0e0' }}>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>规则名称</th>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>类型</th>
             <th style={{ padding: '10px 12px', textAlign: 'center', fontSize: 13, color: '#666' }}>级别</th>
             <th style={{ padding: '10px 12px', textAlign: 'center', fontSize: 13, color: '#666' }}>启用</th>
           </tr>
         </thead>
         <tbody>
           {rules.map((r) => (
             <tr key={r.id} style={{ borderBottom: '1px solid #f0f0f0' }}>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{r.rule_name}</td>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{r.alert_type}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'center' }}>{r.severity}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'center' }}>{r.enabled ? '是' : '否'}</td>
             </tr>
           ))}
         </tbody>
       </table>
     </div>
   )
 }
