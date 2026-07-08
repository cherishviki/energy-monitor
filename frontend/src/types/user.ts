export interface User {
  id: number
  username: string
  role_id: number
  real_name: string
  phone: string
  email: string
  status: number
  created_at: string
}

export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
  user: User
}

export interface ApplyRequest {
  username: string
  real_name?: string
  phone?: string
  email?: string
}

export interface AccountApplication {
  id: number
  username: string
  real_name: string
  phone: string
  email: string
  status: string
  remark: string
  processed_by: number | null
  processed_at: string | null
  created_at: string
}
