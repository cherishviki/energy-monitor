 import { useEffect, useState } from 'react'
 import EnergyPieChart from '../../components/Charts/EnergyPieChart'
 import EnergyBarChart from '../../components/Charts/EnergyBarChart'
 import { getEnergySummary, getEnergyTypes } from '../../services/energy'
 import { getActiveAlerts } from '../../services/alert'
 import AlertPanel from '../../components/Alert/AlertPanel'
 import type { EnergyType } from '../../types/energy'
 import { ENERGY_LABELS, ENERGY_COLORS } from '../../utils/constants'
 
 export default function EnergyDashboard() {
   const [summary, setSummary] = useState<{ energy_type: string; total_value: number; unit: string }[]>([])
   const [types, setTypes] = useState<EnergyType[]>([])
   const [alerts, setAlerts] = useState([])
 
   useEffect(() => {
     getEnergySummary().then((r) => setSummary(r.data || []))
     getEnergyTypes().then((r) => setTypes(r.data || []))
     getActiveAlerts().then((r) => setAlerts(r.data || []))
   }, [])
 
   const total = summary.reduce((s, item) => s + item.total_value, 0)
   const pieData = summary.map((s) => ({
     name: ENERGY_LABELS[s.energy_type] || s.energy_type,
     value: s.total_value,
   }))
   const barData = summary.map((s) => ({
     name: ENERGY_LABELS[s.energy_type] || s.energy_type,
     value: s.total_value,
   }))
 
   return (
     <div>
       <h3 style={{ marginBottom: 16 }}>能耗总览看板</h3>
       <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, marginBottom: 20 }}>
         <StatCard title="总能耗" value={total.toFixed(2)} />
         <StatCard title="监测设备" value={types.length.toString()} />
         <StatCard title="活跃告警" value={alerts.length.toString()} color={alerts.length > 0 ? '#E74C3C' : '#27AE60'} />
         <StatCard title="能源类型" value={summary.length.toString()} />
       </div>
       <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 20 }}>
         <div style={{ background: '#fff', borderRadius: 4, padding: 16 }}>
           <EnergyPieChart data={pieData} title="能耗分布" />
         </div>
         <div style={{ background: '#fff', borderRadius: 4, padding: 16 }}>
           <EnergyBarChart data={barData} title="能耗对比" />
         </div>
       </div>
       <div style={{ background: '#fff', borderRadius: 4, padding: 16 }}>
         <h4 style={{ marginBottom: 12, fontSize: 14 }}>近期告警</h4>
         <AlertPanel alerts={alerts} />
       </div>
     </div>
   )
 }
 
 function StatCard({ title, value, color }: { title: string; value: string; color?: string }) {
   return (
     <div style={{ background: '#fff', borderRadius: 4, padding: '16px 20px', borderLeft: `4px solid ${color || '#1A5276'}` }}>
       <div style={{ fontSize: 12, color: '#999', marginBottom: 4 }}>{title}</div>
       <div style={{ fontSize: 22, fontWeight: 700, color: color || '#1A5276' }}>{value}</div>
     </div>
   )
 }
