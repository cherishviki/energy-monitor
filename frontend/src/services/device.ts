 import api from './api'
 
 export async function getDevices(page = 1, pageSize = 20) {
   const res = await api.get('/devices', { params: { page, page_size: pageSize } })
   return res.data
 }
 
 export async function getDevice(id: number) {
   const res = await api.get(`/devices/${id}`)
   return res.data
 }
 
 export async function createDevice(device: Record<string, unknown>) {
   const res = await api.post('/devices', device)
   return res.data
 }
 
 export async function updateDevice(device: Record<string, unknown>) {
   const res = await api.put(`/devices/${device.id}`, device)
   return res.data
 }
 
 export async function deleteDevice(id: number) {
   return api.delete(`/devices/${id}`)
 }
