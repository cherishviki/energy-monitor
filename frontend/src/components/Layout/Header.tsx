 import { useAuthStore } from '../../store/authStore'
 import { useUIStore } from '../../store/uiStore'
 
 export default function Header() {
   const logout = useAuthStore((s) => s.logout)
   const toggleSidebar = useUIStore((s) => s.toggleSidebar)
 
   return (
     <header style={{
       height: 48,
       background: '#fff',
       borderBottom: '1px solid #e0e0e0',
       display: 'flex',
       alignItems: 'center',
       justifyContent: 'space-between',
       padding: '0 16px',
     }}>
       <button onClick={toggleSidebar} style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: 18 }}>
         ☰
       </button>
       <button onClick={logout} style={{ background: 'none', border: 'none', cursor: 'pointer', color: '#E74C3C' }}>
         退出登录
       </button>
     </header>
   )
 }
