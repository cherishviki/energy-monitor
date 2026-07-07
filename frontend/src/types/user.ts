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
