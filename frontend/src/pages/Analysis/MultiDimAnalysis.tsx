 import { useState } from 'react'
 import DateRangePicker from '../../components/Common/DateRangePicker'
 import EnergyBarChart from '../../components/Charts/EnergyBarChart'
 
 export default function MultiDimAnalysis() {
   const [start, setStart] = useState('2026-01-01')
   const [end, setEnd] = useState('2026-12-31')
 
   const mockData = [
     { name: '产线A', value: 1280 },
     { name: '产线B', value: 960 },
     { name: '产线C', value: 1420 },
     { name: '产线D', value: 750 },
   ]
 
   return (
     <div>
       <h3 style={{ marginBottom: 16 }}>多维度分析</h3>
       <div style={{ marginBottom: 16 }}>
         <DateRangePicker start={start} end={end} onChange={(s, e) => { setStart(s); setEnd(e) }} />
       </div>
       <div style={{ background: '#fff', borderRadius: 4, padding: 16 }}>
         <EnergyBarChart data={mockData} title="各产线能耗对比" color="#1A5276" />
       </div>
     </div>
   )
 }
