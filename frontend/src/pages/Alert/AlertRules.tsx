import { useEffect, useState } from 'react'
import { getAlertRules, createAlertRule } from '../../services/alert'
import { getDevices } from '../../services/device'
import { formatDateTime } from '../../utils/format'
import { Plus, Shield } from 'lucide-react'

export default function AlertRules() {
  const [rules, setRules] = useState<any[]>([])
  const [devices, setDevices] = useState<any[]>([])
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({
    rule_name: '', device_id: 0, alert_type: 'threshold',
    condition: 'gt', threshold_value: 100, severity: 'warning',
    enabled: true, cooldown_minutes: 30,
  })
  const [msg, setMsg] = useState('')

  const loadAll = async () => {
    try { const r = await getAlertRules(); setRules(r.data || []) } catch {}
    try { const r = await getDevices(); setDevices(r.data || []) } catch {}
  }
  useEffect(() => { loadAll() }, [])

  const handleCreate = async () => {
    if (!form.rule_name) { setMsg('请输入规则名称'); return }
    if (!form.device_id) { setMsg('请选择关联设备'); return }
    try {
      await createAlertRule({
        rule_name: form.rule_name,
        device_id: form.device_id,
        alert_type: form.alert_type,
        condition: form.condition,
        threshold_value: Number(form.threshold_value),
        severity: form.severity,
        enabled: form.enabled,
        cooldown_minutes: Number(form.cooldown_minutes),
      })
      setShowForm(false)
      setForm({ rule_name: '', device_id: 0, alert_type: 'threshold', condition: 'gt', threshold_value: 100, severity: 'warning', enabled: true, cooldown_minutes: 30 })
      setMsg('')
      const r = await getAlertRules()
      setRules(r.data || [])
    } catch { setMsg('创建失败') }
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 'var(--space-lg)' }}>
        <h3 className="page-heading" style={{ margin: 0 }}>告警规则</h3>
        <button onClick={() => setShowForm(!showForm)} className="btn-primary">
          <Plus size={16} /> {showForm ? '取消' : '新建规则'}
        </button>
      </div>
      {msg && <div style={{ padding: '8px 14px', marginBottom: 12, background: '#FEF3C7', borderRadius: 6, fontSize: 13, color: '#92400E' }}>{msg}</div>}

      {showForm && (
        <div className="card" style={{ marginBottom: 'var(--space-lg)' }}>
          <div className="card-body" style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 12, alignItems: 'flex-end' }}>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">规则名称 *</label>
              <input className="form-input" value={form.rule_name}
                onChange={(e) => setForm({ ...form, rule_name: e.target.value })}
                placeholder="例如: 电力过高告警" />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">关联设备</label>
              <select className="form-input" value={form.device_id}
                onChange={(e) => setForm({ ...form, device_id: Number(e.target.value) })}>
                <option value={0}>-- 请选择 --</option>
                {devices.map((d: any) => <option key={d.id} value={d.id}>{d.device_name}</option>)}
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">严重级别</label>
              <select className="form-input" value={form.severity}
                onChange={(e) => setForm({ ...form, severity: e.target.value })}>
                <option value="info">信息</option>
                <option value="warning">警告</option>
                <option value="critical">严重</option>
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">告警类型</label>
              <select className="form-input" value={form.alert_type}
                onChange={(e) => setForm({ ...form, alert_type: e.target.value })}>
                <option value="threshold">阈值告警</option>
                <option value="anomaly">异常检测</option>
                <option value="trend">趋势告警</option>
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">条件</label>
              <select className="form-input" value={form.condition}
                onChange={(e) => setForm({ ...form, condition: e.target.value })}>
                <option value="gt">大于</option>
                <option value="lt">小于</option>
                <option value="gte">大于等于</option>
                <option value="lte">小于等于</option>
              </select>
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">阈值</label>
              <input type="number" className="form-input" value={form.threshold_value}
                onChange={(e) => setForm({ ...form, threshold_value: Number(e.target.value) })}
                placeholder="触发告警的数值" />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">冷却时间（分钟）</label>
              <input type="number" className="form-input" value={form.cooldown_minutes}
                onChange={(e) => setForm({ ...form, cooldown_minutes: Number(e.target.value) })}
                placeholder="两次告警的最小间隔" />
            </div>
            <div className="form-group" style={{ margin: 0, display: 'flex', alignItems: 'flex-end' }}>
              <button className="btn-primary" onClick={handleCreate} style={{ height: 36, minWidth: 120 }}>
                <Shield size={16} /> 保存规则
              </button>
            </div>
          </div>
        </div>
      )}

      <div className="card">
        <div className="card-body" style={{ padding: 0 }}>
          <table className="data-table">
            <thead><tr>
              <th>规则名称</th><th>关联设备</th><th>严重级别</th><th>阈值</th><th>冷却时间</th><th>状态</th><th>创建时间</th>
            </tr></thead>
            <tbody>
              {rules.length === 0 ? (
                <tr><td colSpan={7} style={{ textAlign: 'center', padding: 32, color: 'var(--color-text-muted)' }}>暂无告警规则</td></tr>
              ) : rules.map((r: any) => (
                <tr key={r.id}>
                  <td><strong>{r.rule_name}</strong></td>
                  <td>设备 #{r.device_id}</td>
                  <td><span className={'badge ' + (r.severity === 'critical' ? 'badge--danger' : r.severity === 'warning' ? 'badge--warning' : 'badge--info')}>{r.severity}</span></td>
                  <td style={{ fontFamily: 'var(--font-mono)' }}>{r.threshold_value || '-'}</td>
                  <td style={{ fontFamily: 'var(--font-mono)', fontSize: 12 }}>{r.cooldown_minutes || '-'} 分钟</td>
                  <td><span className={'badge ' + (r.enabled ? 'badge--success' : 'badge--danger')}>{r.enabled ? '启用' : '禁用'}</span></td>
                  <td style={{ fontFamily: 'var(--font-mono)', fontSize: 12 }}>{formatDateTime(r.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
