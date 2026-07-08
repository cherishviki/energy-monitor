import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../../hooks/useAuth'
import { LogIn, Eye, EyeOff, Activity, Zap } from 'lucide-react'

export default function Login() {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const [showPwd, setShowPwd] = useState(false)
  const { login } = useAuth()
  const navigate = useNavigate()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    if (!username || !password) {
      setError('请输入用户名和密码')
      return
    }
    setLoading(true)
    try {
      await login({ username, password })
      navigate('/dashboard', { replace: true })
    } catch (err: any) {
      setError(err?.response?.data?.message || '用户名或密码错误')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={{
      display: 'flex', justifyContent: 'center', alignItems: 'center',
      minHeight: '100vh',
      background: 'linear-gradient(135deg, #083244 0%, #0A2E3F 40%, #0D4F6B 100%)',
      position: 'relative', overflow: 'hidden',
    }}>
      {/* Background decoration */}
      <div style={{
        position: 'absolute', inset: 0, opacity: 0.06,
        backgroundImage: `radial-gradient(circle at 25% 50%, #00B894 0%, transparent 50%),
                          radial-gradient(circle at 75% 30%, #1A6B8A 0%, transparent 50%)`,
      }} />
      <div style={{
        position: 'absolute', bottom: '10%', left: '5%', right: '5%',
        height: 1,
        background: 'linear-gradient(90deg, transparent, rgba(0,184,148,0.3), transparent)',
        animation: 'pulse-glow 3s ease-in-out infinite',
      }} />

      <form onSubmit={handleSubmit} style={{
        background: 'rgba(255,255,255,0.97)',
        padding: '40px 36px',
        borderRadius: 12,
        width: 380,
        boxShadow: '0 20px 60px rgba(0,0,0,0.3)',
        position: 'relative',
        animation: 'slide-in 0.4s ease',
      }}>
        {/* Logo area */}
        <div style={{ textAlign: 'center', marginBottom: 32 }}>
          <div style={{
            display: 'inline-flex', alignItems: 'center', gap: 10,
            marginBottom: 12,
          }}>
            <Activity size={28} color="var(--color-accent)" />
            <Zap size={28} color="var(--color-primary)" />
          </div>
          <h2 style={{ fontSize: 22, fontWeight: 700, color: 'var(--color-text)', letterSpacing: '-0.02em' }}>
            能耗监测系统
          </h2>
          <p style={{ fontSize: 13, color: 'var(--color-text-muted)', marginTop: 4 }}>
            能源化工企业能耗监测与优化平台
          </p>
          <div style={{
            width: 40, height: 3, margin: '16px auto 0',
            background: 'linear-gradient(90deg, var(--color-accent), var(--color-primary-light))',
            borderRadius: 2,
          }} />
        </div>

        {/* Error */}
        {error && (
          <div style={{
            display: 'flex', alignItems: 'center', gap: 8,
            padding: '10px 14px', marginBottom: 20,
            background: '#FEF2F2', border: '1px solid #FECACA',
            borderRadius: 6, fontSize: 13, color: '#DC2626',
          }}>
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>
            {error}
          </div>
        )}

        {/* Username */}
        <div className="form-group">
          <label className="form-label">用户名</label>
          <div style={{ position: 'relative' }}>
            <input
              type="text" value={username}
              onChange={(e) => setUsername(e.target.value)}
              className="form-input"
              placeholder="请输入用户名"
              autoFocus
              style={{ paddingLeft: 36 }}
            />
            <svg style={{ position: 'absolute', left: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--color-text-muted)' }} width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>
          </div>
        </div>

        {/* Password */}
        <div className="form-group" style={{ marginBottom: 28 }}>
          <label className="form-label">密码</label>
          <div style={{ position: 'relative' }}>
            <input
              type={showPwd ? 'text' : 'password'}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="form-input"
              placeholder="请输入密码"
              style={{ paddingLeft: 36, paddingRight: 36 }}
            />
            <svg style={{ position: 'absolute', left: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--color-text-muted)' }} width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>
            <button type="button" onClick={() => setShowPwd(!showPwd)}
              style={{ position: 'absolute', right: 10, top: '50%', transform: 'translateY(-50%)', background: 'none', border: 'none', color: 'var(--color-text-muted)', padding: 0, display: 'flex', cursor: 'pointer' }}>
              {showPwd ? <EyeOff size={16} /> : <Eye size={16} />}
            </button>
          </div>
        </div>

        {/* Submit */}
        <button type="submit" disabled={loading} className="btn-primary" style={{
          width: '100%', justifyContent: 'center', padding: '10px 0', fontSize: 15,
          opacity: loading ? 0.7 : 1,
        }}>
          {loading ? (
            <>
              <div style={{ width: 16, height: 16, border: '2px solid rgba(255,255,255,0.3)', borderTopColor: '#fff', borderRadius: '50%', animation: 'spin 0.6s linear infinite' }} />
              登录中...
            </>
          ) : (
            <><LogIn size={18} /> 登 录</>
          )}
        </button>

        {/* Footer */}
        <p style={{ textAlign: 'center', marginTop: 24, fontSize: 12, color: 'var(--color-text-muted)' }}>
          默认账号 admin / admin123
        </p>
      </form>

      <style>{`
        @keyframes spin {
          to { transform: rotate(360deg); }
        }
      `}</style>
    </div>
  )
}
