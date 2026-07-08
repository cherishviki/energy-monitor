import { useState, useEffect } from 'react'
import { useLocation } from 'react-router-dom'
import { useAuthStore } from '../../store/authStore'
import { LogOut, Clock } from 'lucide-react'

const pageTitles: Record<string, string> = {
  '/dashboard': '能耗看板',
  '/analysis/multi-dim': '多维分析',
  '/analysis/trend': '趋势分析',
  '/analysis/benchmark': '标杆对标',
  '/alert': '告警管理',
  '/alert/rules': '告警规则',
  '/report': '报告管理',
  '/device': '设备管理',
  '/device/config': '采集配置',
  '/settings/users': '用户管理',
  '/settings/lines': '产线班组',
  '/settings/kpi': 'KPI管理',
}

export default function Header() {
  const location = useLocation()
  const logout = useAuthStore((s) => s.logout)
  const user = useAuthStore((s) => s.user)
  const [time, setTime] = useState(new Date())

  useEffect(() => {
    const timer = setInterval(() => setTime(new Date()), 30000)
    return () => clearInterval(timer)
  }, [])

  const pageTitle = Object.entries(pageTitles).find(([path]) =>
    location.pathname.startsWith(path)
  )?.[1] || ''

  return (
    <header style={{
      height: 56,
      background: 'var(--color-surface)',
      borderBottom: '1px solid var(--color-border)',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      padding: '0 24px',
      flexShrink: 0,
    }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
        <h1 style={{
          fontSize: 18, fontWeight: 600, color: 'var(--color-text)',
          letterSpacing: '-0.01em',
        }}>
          {pageTitle}
        </h1>
      </div>
      <div style={{ display: 'flex', alignItems: 'center', gap: 20 }}>
        <div style={{
          display: 'flex', alignItems: 'center', gap: 6,
          fontSize: 13, color: 'var(--color-text-secondary)',
        }}>
          <Clock size={14} />
          <span>{time.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })}</span>
        </div>
        {user && (
          <div style={{
            display: 'flex', alignItems: 'center', gap: 8,
            padding: '4px 10px 4px 4px',
            background: 'var(--color-bg)',
            borderRadius: 20,
          }}>
            <div style={{
              width: 28, height: 28, borderRadius: '50%',
              background: 'var(--color-primary)',
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              color: '#fff', fontSize: 12, fontWeight: 600,
            }}>
              {user.username.charAt(0).toUpperCase()}
            </div>
            <span style={{ fontSize: 13, fontWeight: 500, color: 'var(--color-text)' }}>{user.username}</span>
          </div>
        )}
        <button onClick={logout}
          style={{
            display: 'flex', alignItems: 'center', gap: 6,
            background: 'none', border: '1px solid transparent',
            color: 'var(--color-text-secondary)', fontSize: 13,
            padding: '6px 12px', borderRadius: 6,
            cursor: 'pointer', transition: 'all 0.15s',
          }}>
          <LogOut size={15} />
          退出
        </button>
      </div>
    </header>
  )
}
