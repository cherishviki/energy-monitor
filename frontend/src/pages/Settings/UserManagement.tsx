import { useEffect, useState } from 'react'
import { getUsers, getApplications, approveApplication, rejectApplication, deleteUser, updateUserRole, resetPassword, deleteApplication } from '../../services/auth'
import { formatDateTime } from '../../utils/format'
import { Check, X, Trash2, KeyRound } from 'lucide-react'

export default function UserManagement() {
  const [tab, setTab] = useState<'users' | 'applications'>('users')
  const [users, setUsers] = useState<any[]>([])
  const [apps, setApps] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const [pwdModal, setPwdModal] = useState<string | null>(null)
  const [resetPwdModal, setResetPwdModal] = useState<string | null>(null)
  const [rejectId, setRejectId] = useState<number | null>(null)
  const [rejectRemark, setRejectRemark] = useState('')

  const loadUsers = async () => {
    setLoading(true)
    try { const r = await getUsers(); setUsers(r.data || []) } catch {}
    setLoading(false)
  }
  const loadApps = async () => {
    try { const r = await getApplications(); setApps(r.data || []) } catch {}
  }
  useEffect(() => { loadUsers(); loadApps() }, [])

  const handleApprove = async (id: number) => {
    try { const res = await approveApplication(id); setPwdModal(res.data.generated_password); loadApps() } catch {}
  }
  const handleReject = async () => {
    if (!rejectId) return
    try { await rejectApplication(rejectId, rejectRemark); setRejectId(null); setRejectRemark(''); loadApps() } catch {}
  }

  const handleRoleChange = async (userId: number, newRoleId: number) => {
    try {
      await updateUserRole(userId, newRoleId)
      loadUsers()
    } catch {}
  }

  const handleDeleteUser = async (id: number) => {
    if (id === 1 || !confirm('确定删除该用户？')) return
    try { await deleteUser(id); loadUsers() } catch {}
  }
 
  const handleResetPassword = async (userId: number) => {
    try {
      const res = await resetPassword(userId)
      setResetPwdModal(res.data.generated_password)
    } catch {}
  }
 
  const handleDeleteApplication = async (id: number) => {
    if (!confirm('确定删除该申请记录？')) return
    try { await deleteApplication(id); loadApps() } catch {}
  }

  const pendingCount = apps.filter((a: any) => a.status === 'pending').length
  const sortedApps = [...apps].sort((a: any, b: any) => {
    const order: Record<string, number> = { pending: 0, approved: 1, rejected: 2 }
    return (order[a.status] ?? 99) - (order[b.status] ?? 99)
  })

  return (
    <div>
      <h3 className="page-heading">用户管理</h3>

      <div className="tab-bar" style={{ marginBottom: 'var(--space-lg)' }}>
        <button className={'tab-item' + (tab === 'users' ? ' active' : '')} onClick={() => setTab('users')}>
          用户列表
        </button>
        <button className={'tab-item' + (tab === 'applications' ? ' active' : '')} onClick={() => setTab('applications')}>
          申请审批
          {pendingCount > 0 && <span className="badge badge--warning" style={{ marginLeft: 6 }}>{pendingCount}</span>}
        </button>
      </div>

     {pwdModal && (
       <div className="card" style={{ marginBottom: 'var(--space-lg)', border: '2px solid var(--color-accent)' }}>
         <div className="card-body" style={{ textAlign: 'center' }}>
           <p style={{ fontSize: 14, color: 'var(--color-text-secondary)', marginBottom: 4 }}>审批通过！</p>
           <p style={{ fontSize: 12, color: 'var(--color-text-muted)', marginBottom: 8 }}>生成的密码（请单独告知用户）：</p>
           <div style={{
             fontFamily: 'var(--font-mono)', fontSize: 20, fontWeight: 700,
             color: 'var(--color-accent)', padding: '8px 24px',
             background: '#F0FDF4', borderRadius: 6, display: 'inline-block',
           }}>{pwdModal}</div>
           <button className="btn-secondary" style={{ display: 'block', margin: '12px auto 0' }}
             onClick={() => setPwdModal(null)}>关闭</button>
         </div>
       </div>
     )}
 
      {resetPwdModal && (
        <div className="card" style={{ marginBottom: 'var(--space-lg)', border: '2px solid var(--color-accent)' }}>
          <div className="card-body" style={{ textAlign: 'center' }}>
            <p style={{ fontSize: 14, color: 'var(--color-text-secondary)', marginBottom: 4 }}>密码已重置！</p>
            <p style={{ fontSize: 12, color: 'var(--color-text-muted)', marginBottom: 8 }}>新密码（请单独告知用户）：</p>
            <div style={{
              fontFamily: 'var(--font-mono)', fontSize: 20, fontWeight: 700,
              color: 'var(--color-accent)', padding: '8px 24px',
              background: '#F0FDF4', borderRadius: 6, display: 'inline-block',
            }}>{resetPwdModal}</div>
            <button className="btn-secondary" style={{ display: 'block', margin: '12px auto 0' }}
              onClick={() => setResetPwdModal(null)}>关闭</button>
          </div>
        </div>
      )}

      {tab === 'users' && (
        <div className="card">
          <div className="card-body" style={{ padding: 0 }}>
            <table className="data-table">
              <thead><tr>
                <th>用户名</th><th>姓名</th><th>角色</th><th>电话</th><th>状态</th><th>创建时间</th><th style={{ textAlign: 'center' }}>操作</th>
              </tr></thead>
              <tbody>
                {loading ? (
                  <tr><td colSpan={7} style={{ textAlign: 'center', padding: 32, color: 'var(--color-text-muted)' }}>加载中...</td></tr>
                ) : users.length === 0 ? (
                  <tr><td colSpan={7} style={{ textAlign: 'center', padding: 32, color: 'var(--color-text-muted)' }}>暂无用户</td></tr>
                ) : users.map((u: any) => (
                  <tr key={u.id}>
                    <td><strong>{u.username}</strong></td>
                    <td>{u.real_name || '-'}</td>
                    <td>
              <select value={u.role_id} onChange={(e) => handleRoleChange(u.id, Number(e.target.value))}
                className="form-input" style={{ padding: '2px 6px', fontSize: 12, width: 96 }}>
                <option value={1}>管理员</option>
                <option value={2}>运营</option>
                <option value={3}>操作员</option>
                <option value={4}>观察员</option>
              </select>
            </td>
                    <td>{u.phone || '-'}</td>
                    <td><span className={'badge ' + (u.status === 1 ? 'badge--success' : 'badge--danger')}>{u.status === 1 ? '正常' : '禁用'}</span></td>
                    <td style={{ fontFamily: 'var(--font-mono)', fontSize: 12 }}>{formatDateTime(u.created_at)}</td>
                    <td style={{ textAlign: 'center' }}>
                      {u.id !== 1 && (
                        <>
                         <button className="btn-danger" style={{ padding: '4px 10px', fontSize: 12 }}
                           onClick={() => handleDeleteUser(u.id)}><Trash2 size={13} /> 删除</button>
                         <button className="btn-secondary" style={{ padding: '4px 10px', fontSize: 12, marginLeft: 6 }}
                           onClick={() => handleResetPassword(u.id)}><KeyRound size={13} /> 重置密码</button>
                        </>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {tab === 'applications' && (
        <div className="card">
          <div className="card-body" style={{ padding: 0 }}>
            <table className="data-table">
              <thead><tr>
                <th>用户名</th><th>姓名</th><th>电话</th><th>邮箱</th><th>状态</th><th>申请时间</th><th>拒绝原因</th><th style={{ textAlign: 'center' }}>操作</th>
              </tr></thead>
              <tbody>
                {apps.length === 0 ? (
                  <tr><td colSpan={8} style={{ textAlign: 'center', padding: 32, color: 'var(--color-text-muted)' }}>暂无申请</td></tr>
                ) : sortedApps.map((a: any) => (
                  <tr key={a.id}>
                    <td><strong>{a.username}</strong></td>
                    <td>{a.real_name || '-'}</td>
                    <td>{a.phone || '-'}</td>
                    <td>{a.email || '-'}</td>
                    <td>
                      {a.status === 'pending' ? <span className="badge badge--warning">待审批</span>
                        : a.status === 'approved' ? <span className="badge badge--success">已通过</span>
                        : <span className="badge badge--danger">已拒绝</span>}
                    </td>
                    <td style={{ fontFamily: 'var(--font-mono)', fontSize: 12 }}>{formatDateTime(a.created_at)}</td>
                    <td style={{ fontSize: 12, color: 'var(--color-text-muted)' }}>{a.status === 'rejected' ? (a.remark || '-') : '-'}</td>
                    <td style={{ textAlign: 'center' }}>
                      {a.status === 'pending' ? (
                        <div style={{ display: 'flex', gap: 6, justifyContent: 'center' }}>
                          <button className="btn-primary" style={{ padding: '4px 10px', fontSize: 12 }}
                            onClick={() => handleApprove(a.id)}><Check size={13} /> 通过</button>
                          <button className="btn-danger" style={{ padding: '4px 10px', fontSize: 12 }}
                            onClick={() => setRejectId(a.id)}><X size={13} /> 拒绝</button>
                        </div>
                      ) : (
                        <div style={{ display: 'flex', gap: 6, justifyContent: 'center', alignItems: 'center' }}>
                          <button className="btn-danger" style={{ padding: '4px 10px', fontSize: 12 }}
                            onClick={() => handleDeleteApplication(a.id)}><Trash2 size={13} /> 删除</button>
                        </div>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {rejectId && (
        <div style={{
          position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.4)',
          display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100,
        }}>
          <div className="card" style={{ width: 380 }}>
            <div className="card-body">
              <h4 style={{ marginBottom: 16 }}>拒绝申请</h4>
              <div className="form-group">
                <label className="form-label">拒绝原因</label>
                <input className="form-input" value={rejectRemark}
                  onChange={(e) => setRejectRemark(e.target.value)} placeholder="请输入拒绝原因" />
              </div>
              <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 16 }}>
                <button className="btn-secondary" onClick={() => { setRejectId(null); setRejectRemark('') }}>取消</button>
                <button className="btn-danger" onClick={handleReject}>确认拒绝</button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
