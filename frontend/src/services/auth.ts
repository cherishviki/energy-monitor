import api from './api'
import type { LoginRequest, LoginResponse, ApplyRequest } from '../types/user'
import type { ApiResponse } from '../types/api'

export async function login(data: LoginRequest): Promise<LoginResponse> {
  const res = await api.post<ApiResponse<LoginResponse>>('/auth/login', data)
  return res.data.data
}

export async function applyAccount(data: ApplyRequest): Promise<void> {
  await api.post('/auth/apply', data)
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
  return api.delete('/users/' + id)
}

export async function updateUserRole(id: number, roleId: number) {
  return api.put("/users/" + id + "/role", { role_id: roleId })
}


export async function getApplications(status?: string) {
  const params: any = {}
  if (status) params.status = status
  const res = await api.get('/users/applications', { params })
  return res.data
}

export async function approveApplication(id: number) {
  const res = await api.post('/users/applications/' + id + '/approve')
  return res.data
}

export async function rejectApplication(id: number, remark: string) {
  const res = await api.post('/users/applications/' + id + '/reject', { remark })
  return res.data
}
 
 export async function resetPassword(id: number) {
   const res = await api.put('/users/' + id + '/password')
   return res.data
 }
 
 export async function deleteApplication(id: number) {
   return api.delete('/users/applications/' + id)
 }
