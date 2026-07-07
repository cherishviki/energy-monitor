 import { NavLink } from 'react-router-dom'
 import { useUIStore } from '../../store/uiStore'
 import { useAuthStore } from '../../store/authStore'
 
 const menuItems = [
   { path: '/dashboard', label: '能耗看板', icon: '📊' },
   { path: '/analysis/multi-dim', label: '多维分析', icon: '📈' },
   { path: '/analysis/trend', label: '趋势分析', icon: '📉' },
   { path: '/analysis/benchmark', label: '标杆对标', icon: '🎯' },
   { path: '/alert', label: '告警管理', icon: '🔔' },
   { path: '/alert/rules', label: '告警规则', icon: '⚙️' },
   { path: '/report', label: '报告管理', icon: '📄' },
   { path: '/device', label: '设备管理', icon: '🔌' },
   { path: '/settings/users', label: '用户管理', icon: '👤' },
   { path: '/settings/lines', label: '产线班组', icon: '🏭' },
   { path: '/settings/kpi', label: 'KPI管理', icon: '📋' },
 ]
 
 export default function Sidebar() {
   const collapsed = useUIStore((s) => s.sidebarCollapsed)
   const user = useAuthStore((s) => s.user)
 
   return (
     <aside style={{
       width: collapsed ? 60 : 220,
       background: '#1A5276',
       color: '#fff',
       display: 'flex',
       flexDirection: 'column',
       transition: 'width 0.3s',
       overflow: 'hidden',
     }}>
       <div style={{ padding: '16px', textAlign: 'center', borderBottom: '1px solid rgba(255,255,255,0.1)' }}>
         {!collapsed && <strong>能耗监测系统</strong>}
       </div>
       <nav style={{ flex: 1, padding: '8px 0' }}>
         {menuItems.map((item) => (
           <NavLink
             key={item.path}
             to={item.path}
             style={({ isActive }) => ({
               display: 'flex',
               alignItems: 'center',
               gap: 8,
               padding: '10px 16px',
               color: isActive ? '#fff' : 'rgba(255,255,255,0.7)',
               background: isActive ? 'rgba(255,255,255,0.15)' : 'transparent',
               textDecoration: 'none',
               fontSize: 14,
             })}
           >
             <span>{item.icon}</span>
             {!collapsed && <span>{item.label}</span>}
           </NavLink>
         ))}
       </nav>
       <div style={{ padding: '12px 16px', borderTop: '1px solid rgba(255,255,255,0.1)', fontSize: 12 }}>
         {!collapsed && user && <div>{user.username}</div>}
       </div>
     </aside>
   )
 }
