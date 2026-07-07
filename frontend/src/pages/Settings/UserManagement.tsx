 import { useEffect, useState } from 'react'
 import { getUsers, deleteUser } from '../../services/auth'
 import { formatDateTime } from '../../utils/format'
 
 export default function UserManagement() {
   const [users, setUsers] = useState<any[]>([])
 
   useEffect(() => {
     getUsers().then((r) => setUsers(r.data || [])).catch(() => {})
   }, [])
 
   return (
     <div>
       <h3 style={{ marginBottom: 16 }}>用户管理</h3>
       <table style={{ width: '100%', borderCollapse: 'collapse', background: '#fff', borderRadius: 4 }}>
         <thead>
           <tr style={{ background: '#f8f9fa', borderBottom: '2px solid #e0e0e0' }}>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>用户名</th>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>姓名</th>
             <th style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>邮箱</th>
             <th style={{ padding: '10px 12px', textAlign: 'center', fontSize: 13, color: '#666' }}>状态</th>
             <th style={{ padding: '10px 12px', textAlign: 'right', fontSize: 13, color: '#666' }}>创建时间</th>
           </tr>
         </thead>
         <tbody>
           {users.map((u) => (
             <tr key={u.id} style={{ borderBottom: '1px solid #f0f0f0' }}>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{u.username}</td>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{u.real_name}</td>
               <td style={{ padding: '8px 12px', fontSize: 13 }}>{u.email}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'center' }}>{u.status === 1 ? '启用' : '停用'}</td>
               <td style={{ padding: '8px 12px', fontSize: 13, textAlign: 'right' }}>{formatDateTime(u.created_at)}</td>
             </tr>
           ))}
         </tbody>
       </table>
     </div>
   )
 }
