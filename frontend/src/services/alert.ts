 import api from './api'
 
 export async function getAlerts(page = 1, pageSize = 20, severity = "", startDate = "", endDate = "") {
   const params: any = { page, page_size: pageSize }
  if (severity) params.severity = severity
  if (startDate) params.start_date = startDate
  if (endDate) params.end_date = endDate
  const res = await api.get('/alerts', { params })
   return res.data
 }
 
 export async function getActiveAlerts() {
   const res = await api.get('/alerts/active')
   return res.data
 }
 
 export async function confirmAlert(id: number) {
   return api.put(`/alerts/${id}/confirm`)
 }
 
 export async function resolveAlert(id: number, note?: string) {
   return api.put(`/alerts/${id}/resolve`, { note })
 }
 
 export async function getAlertRules(page = 1, pageSize = 20) {
   const res = await api.get('/alerts/rules', { params: { page, page_size: pageSize } })
   return res.data
 }
 
 export async function createAlertRule(rule: Record<string, unknown>) {
   const res = await api.post('/alerts/rules', rule)
   return res.data
 }
