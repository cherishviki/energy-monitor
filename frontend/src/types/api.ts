 export interface ApiResponse<T> {
   code: number
   message: string
   data: T
 }
 
 export interface PaginatedResponse<T> {
   code: number
   message: string
   data: T[]
   meta: {
     total: number
     page: number
     page_size: number
   }
 }
