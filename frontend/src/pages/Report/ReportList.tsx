 import { useEffect, useState } from 'react'
 import { getReports, generateReport } from '../../services/report'
 import { formatDateTime } from '../../utils/format'
 
 export default function ReportList() {
   const [reports, setReports] = useState<any[]>([])
   const [showForm, setShowForm] = useState(false)
   const [form, setForm] = useState({ report_name: '', report_type: 'monthly', period_start: '', period_end: '', file_format: 'pdf' })
 
   const load = async () => {
     try { const r = await getReports(); setReports(r.data || []) } catch {}
   }
   useEffect(() => { load() }, [])
 
   const handleGenerate = async () => {
     await generateReport(form)
     setShowForm(false)
     setForm({ report_name: '', report_type: 'monthly', period_start: '', period_end: '', file_format: 'pdf' })
     load()
   }
 
   return (
     <div>
       <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
         <h3>报告管理</h3>
         <button onClick={() => setShowForm(!showForm)} style={{ padding: '6px 16px', background: '#1A5276', color: '#fff', border: 'none', borderRadius: 4, cursor: 'pointer' }}>
           {showForm ? '取消' : '生成报告'}
         </button>
       </div>
 
       {showForm && (
         <div style={{ background: '#fff', padding: 16, borderRadius: 4, marginBottom: 16, display: 'flex', gap: 8, flexWrap: 'wrap' }}>
           <input placeholder="报告名称" value={form.report_name} onChange={(e) => setForm({ ...form, report_name: e.target.value })}
             style={{ padding: '6px 12px', border: '1px solid #d0d0d0', borderRadius: 4, fontSize: 13 }} />
           <input type="date" value={form.period_start} onChange={(e) => setForm({ ...form, period_start: e.target.value })}
             style={{ padding: '6px 12px', border: '1px solid #d0d0d0', borderRadius: 4, fontSize: 13 }} />
           <input type="date" value={form.period_end} onChange={(e) => setForm({ ...form, period_end: e.target.value })}
             style={{ padding: '6px 12px', border: '1px solid #d0d0d0', borderRadius: 4, fontSize: 13 }} />
           <select value={form.file_format} onChange={(e) => setForm({ ...form, file_format: e.target.value })}
             style={{ padding: '6px 12px', border: '1px solid #d0d0d0', borderRadius: 4, fontSize: 13 }}>
             <option value="pdf">PDF</option>
             <option value="docx">Word</option>
           </select>
           <button onClick={handleGenerate} style={{ padding: '6px 16px', background: '#27AE60', color: '#fff', border: 'none', borderRadius: 4, cursor: 'pointer' }}>
             生成
           </button>
         </div>
       )}
 
       <table style={{ width: '100%', borderCollapse: 'collapse', background: '#fff', borderRadius: 4 }}>
         <thead>
           <tr style={{ background: '#f8f9fa', borderBottom: '2px solid #e0e0e0' }}>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>报告名称</th>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>类型</th>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>期间</th>
             <th style={{ padding: '10px 12px', textAlign: 'center', fontSize: 13, color: '#666' }}>状态</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>生成时间</th>
           </tr>
         </thead>
         <tbody>
           {reports.map((r) => (
             <tr key={r.id} style={{ borderBottom: '1px solid #f0f0f0' }}>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{r.report_name}</td>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{r.report_type}</td>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{r.period_start} ~ {r.period_end}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'center' }}>{r.status}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{formatDateTime(r.created_at)}</td>
             </tr>
           ))}
         </tbody>
       </table>
     </div>
   )
 }
