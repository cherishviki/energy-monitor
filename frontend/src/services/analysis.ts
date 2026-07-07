 import api from './api'
 
 export async function getProductionLines() {
   const res = await api.get('/production/lines')
   return res.data
 }
 
 export async function getProductionTeams() {
   const res = await api.get('/production/teams')
   return res.data
 }
 
 export async function getKpiList() {
   const res = await api.get('/kpi')
   return res.data
 }
 
 export async function createKpi(data: Record<string, unknown>) {
   const res = await api.post('/kpi', data)
   return res.data
 }
