import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Activity, Monitor, Bell, Zap, AlertTriangle, ChevronRight } from 'lucide-react'
import EnergyPieChart from '../../components/Charts/EnergyPieChart'
import EnergyBarChart from '../../components/Charts/EnergyBarChart'
import { getEnergySummary, getEnergyTypes } from '../../services/energy'
import { getActiveAlerts } from '../../services/alert'
import AlertPanel from '../../components/Alert/AlertPanel'
import StatCard from '../../components/Common/StatCard'
import { ENERGY_LABELS } from '../../utils/constants'

export default function EnergyDashboard() {
  const [summary, setSummary] = useState<{ energy_type: string; total_value: number; unit: string }[]>([])
  const [types, setTypes] = useState<any[]>([])
  const [alerts, setAlerts] = useState<any[]>([])
  const [alertTotal, setAlertTotal] = useState(0)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const load = async () => {
      try {
        const [sr, tr, ar] = await Promise.all([
          getEnergySummary(), getEnergyTypes(), getActiveAlerts()
        ])
        setSummary(sr.data || [])
        setTypes(tr.data || [])
        const alertData = ar.data
        setAlerts(Array.isArray(alertData) ? alertData : (alertData?.alerts || []))
        setAlertTotal(Array.isArray(alertData) ? alertData.length : (alertData?.total || 0))
      } catch {}
      setLoading(false)
    }
    load()
    const interval = setInterval(load, 30000)
    return () => clearInterval(interval)
  }, [])

  const total = summary.reduce((s, i) => s + i.total_value, 0)
  const totalUnit = summary.length > 0 ? summary[0].unit : 'kWh'
  const pieData = summary.map((s) => ({
    name: ENERGY_LABELS[s.energy_type] || s.energy_type,
    value: s.total_value,
  }))
  const barData = summary.map((s) => ({
    name: ENERGY_LABELS[s.energy_type] || s.energy_type,
    value: s.total_value,
  }))

  const navigate = useNavigate()
  const alertCount = alertTotal
  const displayCount = alertCount > 99 ? '99+' : String(alertCount)
  const hasAlerts = alertCount > 0
  const alertChange = hasAlerts
    ? { value: displayCount + ' 条未处理', positive: false }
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
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 'var(--space-lg)' }}>
        <h3 className="page-heading" style={{ margin: 0 }}>能耗总览看板</h3>
        <span style={{ fontSize: 12, color: 'var(--color-text-muted)', display: 'flex', alignItems: 'center', gap: 6 }}>
          <span style={{ width: 6, height: 6, borderRadius: '50%', background: 'var(--color-success)', display: 'inline-block', animation: 'pulse-glow 2s ease-in-out infinite' }} />
          实时更新（30秒）
        </span>
      </div>

      <div className="grid-4" style={{ marginBottom: 'var(--space-lg)' }}>
        <StatCard icon={<Zap size={20} />} label="总能耗" value={`${total.toFixed(1)} ${totalUnit}`} color="var(--color-primary)" />
        <StatCard icon={<Monitor size={20} />} label="监测设备" value={types.length.toString()} color="var(--color-info)" />
        <StatCard icon={<Bell size={20} />} label="活跃告警" value={displayCount} color={hasAlerts ? 'var(--color-danger)' : 'var(--color-success)'} change={alertChange} onClick={() => navigate('/alert')} />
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
          <h4><span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}><AlertTriangle size={16} color="var(--color-primary)" />近期告警</span></h4>
          {hasAlerts && <span className="badge badge--warning">{displayCount} 条</span>}
        </div>
        <div className="card-body" style={{ paddingBottom: 0 }}>
          <AlertPanel alerts={alerts.slice(0, 5)} />
          {alerts.length > 5 && (
            <div style={{ textAlign: "center", borderTop: "1px solid var(--color-border-light)" }}>
              <a href="/alert"
                style={{ display: "inline-flex", alignItems: "center", gap: 4, padding: "8px 16px", fontSize: 12, color: "var(--color-primary)", textDecoration: "none", fontWeight: 500 }}>
                查看全部 {displayCount} 条 <ChevronRight size={14} />
              </a>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
