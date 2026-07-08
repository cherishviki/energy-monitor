import { useEffect, useState } from 'react'
import { Activity, Monitor, Bell, Zap, AlertTriangle } from 'lucide-react'
import EnergyPieChart from '../../components/Charts/EnergyPieChart'
import EnergyBarChart from '../../components/Charts/EnergyBarChart'
import { getEnergySummary, getEnergyTypes } from '../../services/energy'
import { getActiveAlerts } from '../../services/alert'
import AlertPanel from '../../components/Alert/AlertPanel'
import StatCard from '../../components/Common/StatCard'
import type { EnergyType } from '../../types/energy'
import { ENERGY_LABELS, ENERGY_COLORS } from '../../utils/constants'

export default function EnergyDashboard() {
  const [summary, setSummary] = useState<{ energy_type: string; total_value: number; unit: string }[]>([])
  const [types, setTypes] = useState<EnergyType[]>([])
  const [alerts, setAlerts] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Promise.all([
      getEnergySummary().then((r) => setSummary(r.data || [])),
      getEnergyTypes().then((r) => setTypes(r.data || [])),
      getActiveAlerts().then((r) => setAlerts(r.data || [])),
    ]).finally(() => setLoading(false))
  }, [])

  const total = summary.reduce((s, i) => s + i.total_value, 0)
  const pieData = summary.map((s) => ({
    name: ENERGY_LABELS[s.energy_type] || s.energy_type,
    value: s.total_value,
  }))
  const barData = summary.map((s) => ({
    name: ENERGY_LABELS[s.energy_type] || s.energy_type,
    value: s.total_value,
  }))

  const hasAlerts = alerts.length > 0
  const alertChange = hasAlerts
    ? { value: alerts.length + ' 条未处理', positive: false }
    : { value: '全部已处理', positive: true }

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: 300 }}>
        <div style={{ width: 24, height: 24, border: '3px solid var(--color-border)', borderTopColor: 'var(--color-accent)', borderRadius: '50%', animation: 'spin 0.6s linear infinite' }} />
      </div>
    )
  }

  return (
    <div>
      <div className="grid-4" style={{ marginBottom: 'var(--space-lg)' }}>
        <StatCard icon={<Zap size={20} />} label="总能耗" value={total.toFixed(2)} color="var(--color-primary)" />
        <StatCard icon={<Monitor size={20} />} label="监测设备" value={types.length.toString()} color="var(--color-info)" change={{ value: '12 在线', positive: true }} />
        <StatCard icon={<Bell size={20} />} label="活跃告警" value={alerts.length.toString()} color={hasAlerts ? 'var(--color-danger)' : 'var(--color-success)'} change={alertChange} />
        <StatCard icon={<Activity size={20} />} label="能源类型" value={summary.length.toString()} color="var(--color-accent)" />
      </div>

      <div className="grid-2" style={{ marginBottom: 'var(--space-lg)' }}>
        <div className="card">
          <div className="card-header"><h4>能耗分布</h4></div>
          <div className="card-body"><EnergyPieChart data={pieData} /></div>
        </div>
        <div className="card">
          <div className="card-header"><h4>能耗对比</h4></div>
          <div className="card-body"><EnergyBarChart data={barData} /></div>
        </div>
      </div>

      <div className="card">
        <div className="card-header">
          <h4><span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}><AlertTriangle size={16} color="var(--color-warning)" />近期告警</span></h4>
          {hasAlerts && <span className="badge badge--warning">{alerts.length} 条</span>}
        </div>
        <div className="card-body"><AlertPanel alerts={alerts} /></div>
      </div>
    </div>
  )
}
