import { useEffect, useState } from 'react'
import { getProductionLines, getProductionTeams, createLine, createTeam } from '../../services/analysis'
import { Plus, Factory, Users } from 'lucide-react'

export default function ProductionLines() {
  const [lines, setLines] = useState<any[]>([])
  const [teams, setTeams] = useState<any[]>([])
  const [showLineForm, setShowLineForm] = useState(false)
  const [showTeamForm, setShowTeamForm] = useState(false)
  const [lineForm, setLineForm] = useState({ line_name: '', line_code: '', area: '' })
  const [teamForm, setTeamForm] = useState({ team_name: '', team_code: '', shift_type: '三班倒' })
  const [msg, setMsg] = useState('')

  const loadLines = async () => { try { const r = await getProductionLines(); setLines(r.data || []) } catch {} }
  const loadTeams = async () => { try { const r = await getProductionTeams(); setTeams(r.data || []) } catch {} }
  useEffect(() => { loadLines(); loadTeams() }, [])

  const handleCreateLine = async () => {
    if (!lineForm.line_name) { setMsg('请输入产线名称'); return }
    if (!lineForm.line_code) { setMsg('请输入产线编码（如 LINE-E）'); return }
    try { await createLine(lineForm); setLineForm({ line_name: '', line_code: '', area: '' }); setShowLineForm(false); setMsg(''); loadLines() }
    catch { setMsg('创建失败，编码可能已存在') }
  }
  const handleCreateTeam = async () => {
    if (!teamForm.team_name) { setMsg('请输入班组名称'); return }
    if (!teamForm.team_code) { setMsg('请输入班组编码（如 TEAM-E）'); return }
    try { await createTeam(teamForm); setTeamForm({ team_name: '', team_code: '', shift_type: '三班倒' }); setShowTeamForm(false); setMsg(''); loadTeams() }
    catch { setMsg('创建失败，编码可能已存在') }
  }

  return (
    <div>
      <h3 className="page-heading">产线班组管理</h3>
      {msg && <div style={{ padding: '8px 14px', marginBottom: 12, background: '#FEF3C7', borderRadius: 6, fontSize: 13, color: '#92400E' }}>{msg}</div>}

      <div className="grid-2">
        {/* Production lines */}
        <div className="card">
          <div className="card-header">
            <h4><Factory size={16} style={{ marginRight: 6 }} />产线管理</h4>
            <button className="btn-primary" style={{ padding: '6px 12px', fontSize: 12 }} onClick={() => setShowLineForm(!showLineForm)}>
              <Plus size={14} /> {showLineForm ? '取消' : '新增产线'}
            </button>
          </div>
          <div className="card-body">
            {showLineForm && (
              <div style={{ marginBottom: 16, padding: 12, background: 'var(--color-bg)', borderRadius: 6 }}>
                <div className="form-group"><label className="form-label">产线名称 *</label>
                  <input className="form-input" placeholder="例如: 合成氨产线E" value={lineForm.line_name}
                    onChange={(e) => setLineForm({ ...lineForm, line_name: e.target.value })} /></div>
                <div className="form-group"><label className="form-label">产线编码 *</label>
                  <input className="form-input" placeholder="例如: LINE-E（唯一标识）" value={lineForm.line_code}
                    onChange={(e) => setLineForm({ ...lineForm, line_code: e.target.value })} /></div>
                <div className="form-group"><label className="form-label">所在区域</label>
                  <input className="form-input" placeholder="例如: 四车间" value={lineForm.area}
                    onChange={(e) => setLineForm({ ...lineForm, area: e.target.value })} /></div>
                <button className="btn-primary" onClick={handleCreateLine} style={{ width: '100%', justifyContent: 'center' }}>保存产线</button>
              </div>
            )}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              {lines.length === 0 ? <div className="empty-state"><p>暂无产线</p></div> :
                lines.map((l: any) => (
                  <div key={l.id} style={{ display: 'flex', justifyContent: 'space-between', padding: '8px 12px', background: 'var(--color-bg)', borderRadius: 4, fontSize: 13 }}>
                    <span><strong>{l.line_name}</strong> <span style={{ color: 'var(--color-text-muted)' }}>({l.line_code})</span></span>
                    <span style={{ color: 'var(--color-text-muted)', fontSize: 12 }}>{l.area || '-'}</span>
                  </div>
                ))
              }
            </div>
          </div>
        </div>

        {/* Teams */}
        <div className="card">
          <div className="card-header">
            <h4><Users size={16} style={{ marginRight: 6 }} />班组管理</h4>
            <button className="btn-primary" style={{ padding: '6px 12px', fontSize: 12 }} onClick={() => setShowTeamForm(!showTeamForm)}>
              <Plus size={14} /> {showTeamForm ? '取消' : '新增班组'}
            </button>
          </div>
          <div className="card-body">
            {showTeamForm && (
              <div style={{ marginBottom: 16, padding: 12, background: 'var(--color-bg)', borderRadius: 6 }}>
                <div className="form-group"><label className="form-label">班组名称 *</label>
                  <input className="form-input" placeholder="例如: 戊班" value={teamForm.team_name}
                    onChange={(e) => setTeamForm({ ...teamForm, team_name: e.target.value })} /></div>
                <div className="form-group"><label className="form-label">班组编码 *</label>
                  <input className="form-input" placeholder="例如: TEAM-E（唯一标识）" value={teamForm.team_code}
                    onChange={(e) => setTeamForm({ ...teamForm, team_code: e.target.value })} /></div>
                <div className="form-group"><label className="form-label">轮班方式</label>
                  <select className="form-input" value={teamForm.shift_type}
                    onChange={(e) => setTeamForm({ ...teamForm, shift_type: e.target.value })}>
                    <option value="三班倒">三班倒</option>
                    <option value="两班倒">两班倒</option>
                    <option value="常白班">常白班</option>
                  </select></div>
                <button className="btn-primary" onClick={handleCreateTeam} style={{ width: '100%', justifyContent: 'center' }}>保存班组</button>
              </div>
            )}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              {teams.length === 0 ? <div className="empty-state"><p>暂无班组</p></div> :
                teams.map((t: any) => (
                  <div key={t.id} style={{ display: 'flex', justifyContent: 'space-between', padding: '8px 12px', background: 'var(--color-bg)', borderRadius: 4, fontSize: 13 }}>
                    <span><strong>{t.team_name}</strong> <span style={{ color: 'var(--color-text-muted)' }}>({t.team_code})</span></span>
                    <span style={{ color: 'var(--color-text-muted)', fontSize: 12 }}>{t.shift_type || '-'}</span>
                  </div>
                ))
              }
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
