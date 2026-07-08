 import api from './api'
 import type { LoginRequest, LoginResponse } from '../types/user'
 import type { ApiResponse } from '../types/api'
 
 export async function login(data: LoginRequest): Promise<LoginResponse> {
   const res = await api.post<ApiResponse<LoginResponse>>('/auth/login', data)
   return res.data.data
 }
 
 export async function getProfile() {
   const res = await api.get('/auth/profile')
   return res.data
 }
 
 export async function getUsers(page = 1, pageSize = 20) {
   const res = await api.get('/users', { params: { page, page_size: pageSize } })
   return res.data
 }
 
 export async function deleteUser(id: number) {
   return api.delete(`/users/${id}`)
 }
