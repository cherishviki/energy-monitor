 import api from './api'
 
 export async function getReports(page = 1, pageSize = 20) {
   const res = await api.get('/reports', { params: { page, page_size: pageSize } })
   return res.data
 }
 
 export async function generateReport(data: Record<string, unknown>) {
   const res = await api.post('/reports/generate', data)
   return res.data
 }
