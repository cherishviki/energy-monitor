import { useEffect, useState } from 'react'
import { getKpiList, createKpi, getProductionLines } from '../../services/analysis'
import { getEnergyTypes } from '../../services/energy'
import { formatDateTime } from '../../utils/format'
import { Plus, Gauge } from 'lucide-react'

export default function KpiManagement() {
  const [kpis, setKpis] = useState<any[]>([])
  const [lines, setLines] = useState<any[]>([])
  const [energyTypes, setEnergyTypes] = useState<any[]>([])
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({ line_id: 1, energy_type_id: 1, target_period: '', target_value: 0, unit: 'kWh' })
  const [msg, setMsg] = useState('')

  const loadAll = async () => {
    try { const r = await getKpiList(); setKpis(r.data || []) } catch {}
    try { const r = await getProductionLines(); setLines(r.data || []) } catch {}
    try { const r = await getEnergyTypes(); setEnergyTypes(r.data || []) } catch {}
  }
  useEffect(() => { loadAll() }, [])

  const handleCreate = async () => {
    if (!form.target_period) { setMsg('请选择目标月份'); return }
    if (!form.target_value) { setMsg('请填写目标值'); return }
    try {
      await createKpi({ ...form, target_value: Number(form.target_value) })
      setShowForm(false)
      setForm({ line_id: lines[0]?.id || 1, energy_type_id: 1, target_period: '', target_value: 0, unit: 'kWh' })
      setMsg('')
      const r = await getKpiList()
      setKpis(r.data || [])
    } catch { setMsg('创建失败') }
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 'var(--space-lg)' }}>
        <h3 className="page-heading" style={{ margin: 0 }}>KPI 管理</h3>
        <button onClick={() => setShowForm(!showForm)} className="btn-primary">
          <Plus size={16} /> {showForm ? '取消' : '新建 KPI'}
        </button>
      </div>
      {msg && <div style={{ padding: '8px 14px', marginBottom: 12, background: '#FEF3C7', borderRadius: 6, fontSize: 13, color: '#92400E' }}>{msg}</div>}

      {showForm && (
        <div className="card" style={{ marginBottom: 'var(--space-lg)' }}>
          <div className="card-body" style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 12, alignItems: 'flex-end' }}>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">产线</label>
              <select className="form-input" value={form.line_id}
                onChange={(e) => setForm({ ...form, line_id: Number(e.target.value) })}>
                {lines.map((l: any) => <option key={l.id} value={l.id}>{l.line_name}</option>)}
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">能源类型</label>
              <select className="form-input" value={form.energy_type_id}
                onChange={(e) => setForm({ ...form, energy_type_id: Number(e.target.value) })}>
                {energyTypes.map((et: any) => <option key={et.id} value={et.id}>{et.type_name}</option>)}
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">单位</label>
              <select className="form-input" value={form.unit}
                onChange={(e) => setForm({ ...form, unit: e.target.value })}>
                {energyTypes.map((et: any) => <option key={et.id} value={et.unit}>{et.unit}</option>)}
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">目标月份</label>
              <input type="month" className="form-input" value={form.target_period}
                onChange={(e) => setForm({ ...form, target_period: e.target.value })}
                placeholder="例如: 2026-08" />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">目标值</label>
              <input type="number" className="form-input" value={form.target_value}
                onChange={(e) => setForm({ ...form, target_value: Number(e.target.value) })}
                placeholder="例如: 150000" />
            </div>
            <button className="btn-primary" onClick={handleCreate} style={{ height: 36 }}>
              <Gauge size={16} /> 保存 KPI
            </button>
          </div>
        </div>
      )}

      <div className="card">
        <div className="card-body" style={{ padding: 0 }}>
          <table className="data-table">
            <thead><tr><th>产线</th><th>能源类型</th><th>目标月份</th><th style={{ textAlign: 'right' }}>目标值</th><th style={{ textAlign: 'right' }}>实际值</th><th>单位</th></tr></thead>
            <tbody>
              {kpis.length === 0 ? (
                <tr><td colSpan={6} style={{ textAlign: 'center', padding: 32, color: 'var(--color-text-muted)' }}>暂无 KPI 数据</td></tr>
              ) : kpis.map((k: any) => (
                <tr key={k.id}>
                  <td>产线 #{k.line_id}</td>
                  <td>类型 #{k.energy_type_id}</td>
                  <td style={{ fontFamily: 'var(--font-mono)', fontSize: 12 }}>{k.target_period}</td>
                  <td style={{ textAlign: 'right', fontFamily: 'var(--font-mono)' }}>{k.target_value}</td>
                  <td style={{ textAlign: 'right', fontFamily: 'var(--font-mono)' }}>{k.actual_value ?? '-'}</td>
                  <td>{k.unit}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
