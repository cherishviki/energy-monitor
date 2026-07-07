 import { useState } from 'react'
 import { useNavigate } from 'react-router-dom'
 import { useAuth } from '../../hooks/useAuth'
 
 export default function Login() {
   const [username, setUsername] = useState('')
   const [password, setPassword] = useState('')
   const [error, setError] = useState('')
   const { login } = useAuth()
   const navigate = useNavigate()
 
   const handleSubmit = async (e: React.FormEvent) => {
     e.preventDefault()
     setError('')
     try {
       await login({ username, password })
       navigate('/dashboard', { replace: true })
     } catch {
       setError('用户名或密码错误')
     }
   }
 
   return (
     <div style={{
       display: 'flex', justifyContent: 'center', alignItems: 'center',
       height: '100vh', background: 'linear-gradient(135deg, #1A5276 0%, #2C3E50 100%)',
     }}>
       <form onSubmit={handleSubmit} style={{
         background: '#fff', padding: 40, borderRadius: 8, width: 360, boxShadow: '0 4px 20px rgba(0,0,0,0.2)',
       }}>
         <h2 style={{ textAlign: 'center', color: '#1A5276', marginBottom: 24 }}>能耗监测系统</h2>
         {error && <div style={{ color: '#E74C3C', marginBottom: 12, fontSize: 13 }}>{error}</div>}
         <div style={{ marginBottom: 16 }}>
           <label style={{ display: 'block', marginBottom: 4, fontSize: 13, color: '#666' }}>用户名</label>
           <input type="text" value={username} onChange={(e) => setUsername(e.target.value)}
             style={{ width: '100%', padding: '8px 12px', border: '1px solid #d0d0d0', borderRadius: 4, fontSize: 14 }} />
         </div>
         <div style={{ marginBottom: 24 }}>
           <label style={{ display: 'block', marginBottom: 4, fontSize: 13, color: '#666' }}>密码</label>
           <input type="password" value={password} onChange={(e) => setPassword(e.target.value)}
             style={{ width: '100%', padding: '8px 12px', border: '1px solid #d0d0d0', borderRadius: 4, fontSize: 14 }} />
         </div>
         <button type="submit" style={{
           width: '100%', padding: '10px', background: '#1A5276', color: '#fff',
           border: 'none', borderRadius: 4, fontSize: 15, cursor: 'pointer',
         }}>
           登录
         </button>
       </form>
     </div>
   )
 }
