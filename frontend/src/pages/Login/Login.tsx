import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../../hooks/useAuth'
import { applyAccount } from '../../services/auth'
import { LogIn, Activity, UserPlus, Eye, EyeOff } from 'lucide-react'

export default function Login() {
  const [mode, setMode] = useState<'login' | 'apply' | 'done'>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const [showPwd, setShowPwd] = useState(false)
  const [appName, setAppName] = useState('')
  const [appReal, setAppReal] = useState('')
  const [appPhone, setAppPhone] = useState('')
  const [appEmail, setAppEmail] = useState('')

  const { login } = useAuth()
  const navigate = useNavigate()

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!username || !password) { setError('请输入用户名和密码'); return }
    setLoading(true)
    try {
      await login({ username, password })
      navigate('/dashboard', { replace: true })
    } catch (err: any) {
      setError(err?.response?.data?.message || '用户名或密码错误')
    } finally { setLoading(false) }
  }

  const handleApply = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!appName) { setError('请输入用户名'); return }
    setLoading(true)
    try {
      await applyAccount({ username: appName, real_name: appReal, phone: appPhone, email: appEmail })
      setMode('done')
    } catch { setError('申请失败，用户名可能已被占用') }
    finally { setLoading(false) }
  }

  return (
    <div style={{
      display: 'flex', justifyContent: 'center', alignItems: 'center',
      minHeight: '100vh',
      background: 'linear-gradient(135deg, #083244 0%, #0A2E3F 40%, #0D4F6B 100%)',
      position: 'relative', overflow: 'hidden',
    }}>
      <div style={{
        position: 'absolute', inset: 0, opacity: 0.06,
        backgroundImage: 'radial-gradient(circle at 25% 50%, #00B894 0%, transparent 50%), radial-gradient(circle at 75% 30%, #1A6B8A 0%, transparent 50%)',
      }} />
      <div style={{
        position: 'absolute', bottom: '10%', left: '5%', right: '5%', height: 1,
        background: 'linear-gradient(90deg, transparent, rgba(0,184,148,0.3), transparent)',
        animation: 'pulse-glow 3s ease-in-out infinite',
      }} />

      <div className="card" style={{
        width: 380, padding: '40px 36px', borderRadius: 12,
        boxShadow: '0 20px 60px rgba(0,0,0,0.3)', position: 'relative',
        animation: 'slide-in 0.4s ease',
      }}>
        <div style={{ textAlign: 'center', marginBottom: 28 }}>
          <Activity size={28} color="var(--color-accent)" />
          <h2 style={{ fontSize: 22, fontWeight: 700, color: 'var(--color-text)', letterSpacing: '-0.02em', marginTop: 8 }}>
            {mode === 'login' ? '能耗监测系统' : mode === 'apply' ? '申请账号' : '申请已提交'}
          </h2>
          <p style={{ fontSize: 13, color: 'var(--color-text-muted)', marginTop: 4 }}>
            {mode === 'login' ? '能源化工企业能耗监测与优化平台'
              : mode === 'apply' ? '填写信息提交申请，等待管理员审批'
              : '管理员审批通过后会分配账号密码，请耐心等待'}
          </p>
          <div style={{ width: 40, height: 3, margin: '16px auto 0', background: 'linear-gradient(90deg, var(--color-accent), var(--color-primary-light))', borderRadius: 2 }} />
        </div>

        {error && (
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '10px 14px', marginBottom: 16, background: '#FEF2F2', border: '1px solid #FECACA', borderRadius: 6, fontSize: 13, color: '#DC2626' }}>
            {error}
          </div>
        )}

        {mode === 'login' && (
          <form onSubmit={handleLogin}>
            <div className="form-group">
              <label className="form-label">用户名</label>
              <input type="text" className="form-input" value={username}
                onChange={(e) => setUsername(e.target.value)} placeholder="请输入用户名" autoFocus />
            </div>
            <div className="form-group" style={{ marginBottom: 28 }}>
              <label className="form-label">密码</label>
              <div style={{ position: 'relative' }}>
                <input type={showPwd ? 'text' : 'password'} className="form-input"
                  value={password} onChange={(e) => setPassword(e.target.value)}
                  placeholder="请输入密码" style={{ paddingRight: 36 }} />
                <button type="button" onClick={() => setShowPwd(!showPwd)}
                  style={{ position: 'absolute', right: 10, top: '50%', transform: 'translateY(-50%)', background: 'none', border: 'none', color: 'var(--color-text-muted)', cursor: 'pointer' }}>
                  {showPwd ? <EyeOff size={16} /> : <Eye size={16} />}
                </button>
              </div>
            </div>
            <button type="submit" disabled={loading} className="btn-primary"
              style={{ width: '100%', justifyContent: 'center', padding: '10px 0', fontSize: 15 }}>
              {loading ? '登录中...' : <><LogIn size={18} /> 登 录</>}
            </button>
          </form>
        )}

        {mode === 'apply' && (
          <form onSubmit={handleApply}>
            <div className="form-group"><label className="form-label">用户名 *</label>
              <input className="form-input" value={appName} onChange={(e) => setAppName(e.target.value)} placeholder="请输入用户名" autoFocus /></div>
            <div className="form-group"><label className="form-label">姓名</label>
              <input className="form-input" value={appReal} onChange={(e) => setAppReal(e.target.value)} placeholder="请输入真实姓名" /></div>
            <div className="form-group"><label className="form-label">电话</label>
              <input className="form-input" value={appPhone} onChange={(e) => setAppPhone(e.target.value)} placeholder="请输入手机号" /></div>
            <div className="form-group" style={{ marginBottom: 28 }}><label className="form-label">邮箱</label>
              <input className="form-input" value={appEmail} onChange={(e) => setAppEmail(e.target.value)} placeholder="请输入邮箱" /></div>
            <button type="submit" disabled={loading} className="btn-primary"
              style={{ width: '100%', justifyContent: 'center', padding: '10px 0', fontSize: 15 }}>
              {loading ? '提交中...' : <><UserPlus size={18} /> 提交申请</>}
            </button>
          </form>
        )}

        {mode === 'done' && (
          <div style={{ textAlign: 'center', padding: '20px 0' }}>
            <button className="btn-primary" onClick={() => { setMode('login'); setError('') }}>
              <LogIn size={18} /> 返回登录
            </button>
          </div>
        )}

        <div style={{ textAlign: 'center', marginTop: 20, fontSize: 13, color: 'var(--color-text-muted)' }}>
          {mode === 'login' ? (
            <button onClick={() => { setMode('apply'); setError(''); setAppName(''); setAppReal(''); setAppPhone(''); setAppEmail('') }}
              style={{ background: 'none', border: 'none', color: 'var(--color-primary)', cursor: 'pointer', fontSize: 13 }}>
              没有账号？申请账号
            </button>
          ) : (
            <button onClick={() => { setMode('login'); setError('') }}
              style={{ background: 'none', border: 'none', color: 'var(--color-primary)', cursor: 'pointer', fontSize: 13 }}>
              已有账号？返回登录
            </button>
          )}
        </div>
      </div>
    </div>
  )
}
