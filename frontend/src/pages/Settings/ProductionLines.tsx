 import { useEffect, useState } from 'react'
 import { getProductionLines, getProductionTeams } from '../../services/analysis'
 
 export default function ProductionLines() {
   const [lines, setLines] = useState<any[]>([])
   const [teams, setTeams] = useState<any[]>([])
 
   useEffect(() => {
     getProductionLines().then((r) => setLines(r.data || [])).catch(() => {})
     getProductionTeams().then((r) => setTeams(r.data || [])).catch(() => {})
   }, [])
 
   return (
     <div>
       <h3 style={{ marginBottom: 16 }}>产线班组管理</h3>
       <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
         <div style={{ background: '#fff', borderRadius: 4, padding: 16 }}>
           <h4 style={{ marginBottom: 12, fontSize: 14 }}>产线列表</h4>
           {lines.map((l) => (
             <div key={l.id} style={{ padding: '8px 0', borderBottom: '1px solid #f0f0f0', fontSize: 13 }}>
               {l.line_name} ({l.line_code})
             </div>
           ))}
         </div>
         <div style={{ background: '#fff', borderRadius: 4, padding: 16 }}>
           <h4 style={{ marginBottom: 12, fontSize: 14 }}>班组列表</h4>
           {teams.map((t) => (
             <div key={t.id} style={{ padding: '8px 0', borderBottom: '1px solid #f0f0f0', fontSize: 13 }}>
               {t.team_name} ({t.team_code})
             </div>
           ))}
         </div>
       </div>
     </div>
   )
 }
