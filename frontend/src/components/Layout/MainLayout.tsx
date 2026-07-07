 import { Outlet } from 'react-router-dom'
 import Sidebar from './Sidebar'
 import Header from './Header'
 
 export function MainLayout() {
   return (
     <div style={{ display: 'flex', height: '100vh', background: '#f5f6fa' }}>
       <Sidebar />
       <div style={{ flex: 1, display: 'flex', flexDirection: 'column', overflow: 'hidden' }}>
         <Header />
         <main style={{ flex: 1, overflow: 'auto', padding: 20 }}>
           <Outlet />
         </main>
       </div>
     </div>
   )
 }
