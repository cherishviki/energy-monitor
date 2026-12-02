import { useEffect, useState } from 'react'
 import { getReports, generateReport, downloadReport, viewReport, deleteReport } from '../../services/report'
import { formatDateTime } from '../../utils/format'
 import { FileText, Plus, X, Download, Trash2 } from 'lucide-react'

export default function ReportList() {
  const [reports, setReports] = useState<any[]>([])
  const [showForm, setShowForm] = useState(false)
  const defaultForm = () => {
    const d = new Date()
    const start = new Date(d.getFullYear(), d.getMonth(), 1)
    const end = new Date(d.getFullYear(), d.getMonth() + 1, 0)
    return { report_name: '', report_type: 'monthly', period_start: start.toISOString().slice(0, 10), period_end: end.toISOString().slice(0, 10), }
  }
  const [form, setForm] = useState(defaultForm)

  const load = async () => {
    try { const r = await getReports(); setReports(r.data || []) } catch {}
  }
  useEffect(() => { load() }, [])

  const handleGenerate = async () => {
    await generateReport(form)
    setShowForm(false)
    setForm(defaultForm())
    load()
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 'var(--space-lg)' }}>
        <h3 className="page-heading" style={{ margin: 0 }}>报告管理</h3>
        <button onClick={() => setShowForm(!showForm)} className="btn-primary">
          {showForm ? <><X size={16} /> 取消</> : <><Plus size={16} /> 生成报告</>}
        </button>
      </div>

      {showForm && (
        <div className="card" style={{ marginBottom: 'var(--space-lg)' }}>
          <div className="card-body" style={{ display: 'flex', gap: 12, flexWrap: 'wrap', alignItems: 'flex-end' }}>
            <div className="form-group" style={{ margin: 0, flex: '1 1 160px' }}>
              <label className="form-label">报告名称</label>
              <input className="form-input" placeholder="报告名称" value={form.report_name}
                onChange={(e) => setForm({ ...form, report_name: e.target.value })} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">开始日期</label>
              <input type="date" className="form-input" value={form.period_start}
                onChange={(e) => setForm({ ...form, period_start: e.target.value })} />
            </div>
            <div className="form-group" style={{ margin: 0 }}>
              <label className="form-label">结束日期</label>
              <input type="date" className="form-input" value={form.period_end}
                onChange={(e) => setForm({ ...form, period_end: e.target.value })} />
            </div>
            <button onClick={handleGenerate} className="btn-primary" style={{ marginBottom: 1 }}>
              <FileText size={16} /> 生成
            </button>
          </div>
        </div>
      )}

      <div className="card">
        <div className="card-body" style={{ padding: 0 }}>
          <table className="data-table">
            <thead>
              <tr>
                <th>报告名称</th>
                <th>类型</th>
                <th>期间</th>
                <th style={{ textAlign: 'center' }}>状态</th>
                <th style={{ textAlign: 'right' }}>生成时间</th>
                 <th style={{ textAlign: 'center' }}>操作</th>
              </tr>
            </thead>
            <tbody>
              {reports.length === 0 ? (
                <tr><td colSpan={6} style={{ textAlign: 'center', padding: 32, color: 'var(--color-text-muted)' }}>暂无报告</td></tr>
              ) : (
                reports.map((r) => (
                  <tr key={r.id}>
                    <td>{r.report_name}</td>
                    <td>{r.report_type}</td>
                    <td>{r.period_start} ~ {r.period_end}</td>
                    <td style={{ textAlign: 'center' }}>
                      <span className={'badge ' + (r.status === 'completed' ? 'badge--success' : r.status === 'failed' ? 'badge--danger' : 'badge--info')}>
                        {r.status}
                      </span>
                    </td>
                    <td style={{ textAlign: 'right', fontFamily: 'var(--font-mono)', fontSize: 12 }}>{formatDateTime(r.created_at)}</td>
                     <td style={{ textAlign: 'center' }}>
                     {r.status === 'completed' && (
                        <>
                         <button className="btn-secondary" style={{ padding: '2px 8px', fontSize: 12 }}
                           onClick={() => viewReport(r.id)}><FileText size={13} /> 查看</button>
                         <button className="btn-secondary" style={{ padding: '2px 8px', fontSize: 12, marginLeft: 4 }}
                           onClick={() => downloadReport(r.id, r.report_name)}><Download size={13} /> 下载</button>
                        </>
                     )}
                      <button className="btn-danger" style={{ padding: '2px 8px', fontSize: 12, marginLeft: 4 }}
                        onClick={async () => { if (confirm('确定删除该报告？')) { await deleteReport(r.id); load() } }}><Trash2 size={13} /> 删除</button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
