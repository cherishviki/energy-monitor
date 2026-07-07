 import api from './api'
 
 export async function getEnergySummary(start?: string, end?: string) {
   const res = await api.get('/energy/summary', { params: { start, end } })
   return res.data
 }
 
 export async function getEnergyTypes() {
   const res = await api.get('/energy/types')
   return res.data
 }
