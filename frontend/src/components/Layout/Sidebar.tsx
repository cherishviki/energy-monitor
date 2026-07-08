import { NavLink } from 'react-router-dom'
import { useUIStore } from '../../store/uiStore'
import { useAuthStore } from '../../store/authStore'
import {
  LayoutDashboard, BarChart3, TrendingUp, Target, Brain,
  Bell, Shield, FileText, Cpu, Users, Factory, Gauge,
  ChevronLeft, ChevronRight
} from 'lucide-react'

interface MenuItem {
  path: string
  label: string
  icon: React.ReactNode
  roles: number[]
}

const allMenuItems: MenuItem[] = [
  { path: '/dashboard', label: '能耗看板', icon: <LayoutDashboard size={18} />, roles: [1, 2, 3, 4] },
  { path: '/analysis/multi-dim', label: '多维分析', icon: <BarChart3 size={18} />, roles: [1, 2, 3] },
  { path: '/analysis/ai', label: 'AI 智能分析', icon: <Brain size={18} />, roles: [1, 2] },
  { path: '/analysis/trend', label: '趋势分析', icon: <TrendingUp size={18} />, roles: [1, 2, 3] },
  { path: '/analysis/ai', label: 'AI 智能分析', icon: <Brain size={18} />, roles: [1, 2] },
  { path: '/analysis/benchmark', label: '标杆对标', icon: <Target size={18} />, roles: [1, 2, 3] },
  { path: '/analysis/ai', label: 'AI 智能分析', icon: <Brain size={18} />, roles: [1, 2] },
  { path: '/alert', label: '告警管理', icon: <Bell size={18} />, roles: [1, 2, 3] },
  { path: '/analysis/ai', label: 'AI 智能分析', icon: <Brain size={18} />, roles: [1, 2] },
  { path: '/alert/rules', label: '告警规则', icon: <Shield size={18} />, roles: [1, 2] },
  { path: '/report', label: '报告管理', icon: <FileText size={18} />, roles: [1, 2, 3, 4] },
  { path: '/device', label: '设备管理', icon: <Cpu size={18} />, roles: [1, 2, 3] },
  { path: '/analysis/ai', label: 'AI 智能分析', icon: <Brain size={18} />, roles: [1, 2] },
  { path: '/settings/users', label: '用户管理', icon: <Users size={18} />, roles: [1] },
  { path: '/settings/lines', label: '产线班组', icon: <Factory size={18} />, roles: [1, 2] },
  { path: '/settings/kpi', label: 'KPI管理', icon: <Gauge size={18} />, roles: [1, 2] },
]

export default function Sidebar() {
  const collapsed = useUIStore((s) => s.sidebarCollapsed)
  const toggleSidebar = useUIStore((s) => s.toggleSidebar)
  const user = useAuthStore((s) => s.user)
  const roleId = user?.role_id || 3
  const menuItems = allMenuItems.filter((item) => item.roles.includes(roleId))
  const roleLabel = roleId === 1 ? '系统管理员' : roleId === 2 ? '运营管理员' : roleId === 3 ? '操作员' : '观察员'

  return (
    <aside style={{
      width: collapsed ? 64 : 240,
      background: 'var(--color-sidebar)', color: 'var(--color-text-sidebar)',
      display: 'flex', flexDirection: 'column',
      transition: 'width 0.25s ease', overflow: 'hidden',
      position: 'relative', zIndex: 10,
    }}>
      <div style={{
        height: 3,
        background: 'linear-gradient(90deg, var(--color-accent), var(--color-accent-light), var(--color-primary-light), var(--color-accent))',
        backgroundSize: '300% 100%',
        animation: 'pulse-bar 4s ease infinite', flexShrink: 0,
      }} />
      <div style={{
        height: 56, display: 'flex', alignItems: 'center',
        justifyContent: collapsed ? 'center' : 'flex-start', gap: 10,
        padding: collapsed ? '0 12px' : '0 20px',
        borderBottom: '1px solid rgba(255,255,255,0.06)', flexShrink: 0,
      }}>
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="var(--color-accent)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={{ flexShrink: 0 }}>
          <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>
        </svg>
        {!collapsed && <strong style={{ fontSize: 15, fontWeight: 700, color: '#fff', letterSpacing: '-0.01em' }}>能耗监测系统</strong>}
      </div>
      <nav style={{ flex: 1, padding: '8px 0', overflowY: 'auto', overflowX: 'hidden' }}>
        {menuItems.map((item) => (
          <NavLink key={item.path} to={item.path}
            style={({ isActive }) => ({
              display: 'flex', alignItems: 'center', gap: 12,
              padding: '10px 20px', paddingLeft: collapsed ? 0 : 20,
              justifyContent: collapsed ? 'center' : 'flex-start',
              color: isActive ? '#fff' : 'rgba(255,255,255,0.75)',
              background: isActive ? 'var(--color-sidebar-active)' : 'transparent',
              textDecoration: 'none', fontSize: 14,
              fontWeight: isActive ? 600 : 400,
              borderLeft: isActive ? '3px solid var(--color-accent)' : '3px solid transparent',
              transition: 'all 0.15s ease', whiteSpace: 'nowrap',
            })}
          >
            {item.icon}
            {!collapsed && <span>{item.label}</span>}
          </NavLink>
        ))}
      </nav>
      <div style={{
        padding: collapsed ? '12px 0' : '12px 20px',
        borderTop: '1px solid rgba(255,255,255,0.06)',
        display: 'flex', alignItems: 'center',
        justifyContent: collapsed ? 'center' : 'space-between', flexShrink: 0,
      }}>
        {!collapsed && user && (
          <div>
            <div style={{ fontSize: 13, fontWeight: 500, color: '#fff' }}>{user.username}</div>
            <div style={{ fontSize: 11, marginTop: 1, opacity: 0.6 }}>{roleLabel}</div>
          </div>
        )}
        <button onClick={toggleSidebar}
          style={{
            background: 'rgba(255,255,255,0.06)', border: 'none',
            color: 'rgba(255,255,255,0.75)', borderRadius: 6, width: 28, height: 28,
            display: 'flex', alignItems: 'center', justifyContent: 'center',
            cursor: 'pointer', flexShrink: 0,
          }}>
          {collapsed ? <ChevronRight size={16} /> : <ChevronLeft size={16} />}
        </button>
      </div>
      <style>{'@keyframes pulse-bar { 0%,100% { background-position: 0% 50%; } 50% { background-position: 100% 50%; } }'}</style>
    </aside>
  )
}

