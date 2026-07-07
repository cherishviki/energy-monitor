 export default function Benchmark() {
   const benchmarks = [
     { indicator: '单位产品综合能耗', company: 0.85, industry: 0.72, unit: 'tce/t' },
     { indicator: '万元产值能耗', company: 0.62, industry: 0.55, unit: 'tce/万元' },
     { indicator: '电耗占比', company: 0.45, industry: 0.40, unit: '%' },
   ]
 
   return (
     <div>
       <h3 style={{ marginBottom: 16 }}>标杆对标</h3>
       <table style={{ width: '100%', borderCollapse: 'collapse', background: '#fff', borderRadius: 4 }}>
         <thead>
           <tr style={{ background: '#f8f9fa', borderBottom: '2px solid #e0e0e0' }}>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>指标</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>企业值</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>行业标杆</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>差距</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>单位</th>
           </tr>
         </thead>
         <tbody>
           {benchmarks.map((b, i) => {
             const gap = ((b.company - b.industry) / b.industry * 100).toFixed(1)
             return (
               <tr key={i} style={{ borderBottom: '1px solid #f0f0f0' }}>
                 <td style={{ padding: '8px 12px', fontSize: 13 }}>{b.indicator}</td>
                 <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{b.company}</td>
                 <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{b.industry}</td>
                 <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right', color: Number(gap) > 0 ? '#E74C3C' : '#27AE60' }}>
                   +{gap}%
                 </td>
                 <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{b.unit}</td>
               </tr>
             )
           })}
         </tbody>
       </table>
     </div>
   )
 }
