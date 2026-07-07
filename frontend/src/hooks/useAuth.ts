 import { useAuthStore } from '../store/authStore'
 import { login as loginApi } from '../services/auth'
 import type { LoginRequest } from '../types/user'
 
 export function useAuth() {
   const { token, user, setAuth, logout } = useAuthStore()
 
   const login = async (data: LoginRequest) => {
     const resp = await loginApi(data)
     setAuth(resp.access_token, resp.refresh_token, resp.user)
     return resp
   }
 
   return { token, user, login, logout, isAuthenticated: !!token }
 }
