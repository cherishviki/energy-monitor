 import { useState } from 'react'
 import DateRangePicker from '../../components/Common/DateRangePicker'
 import EnergyLineChart from '../../components/Charts/EnergyLineChart'
 
 export default function TrendAnalysis() {
   const [start, setStart] = useState('2026-01-01')
   const [end, setEnd] = useState('2026-12-31')
 
   const mockTrend = Array.from({ length: 12 }, (_, i) => ({
     time: `${2026}-${String(i + 1).padStart(2, '0')}`,
     value: Math.round(800 + Math.random() * 400),
   }))
 
   return (
     <div>
       <h3 className="page-heading">趋势分析</h3>
       <div style={{ marginBottom: 16 }}>
         <DateRangePicker start={start} end={end} onChange={(s, e) => { setStart(s); setEnd(e) }} />
       </div>
       <div style={{ background: 'var(--color-surface)', padding: 'var(--space-lg)' }}>
         <EnergyLineChart data={mockTrend} title="月度能耗趋势" unit="kWh" />
       </div>
     </div>
   )
 }
