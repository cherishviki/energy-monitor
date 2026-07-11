 import api from './api'

export async function getReports(page = 1, pageSize = 20) {
  const res = await api.get('/reports', { params: { page, page_size: pageSize } })
   return res.data
 }
 
export async function generateReport(data: Record<string, unknown>) {
  const res = await api.post('/reports/generate', data)
  return res.data
}
 
 export async function downloadReport(id: number, filename: string) {
   const res = await api.get('/reports/' + id + '/download', { responseType: 'blob' })
   const url = URL.createObjectURL(new Blob([res.data]))
   const a = document.createElement('a')
   a.href = url
   a.download = filename + '.html'
   document.body.appendChild(a)
   a.click()
   document.body.removeChild(a)
   URL.revokeObjectURL(url)
 }


export async function deleteReport(id: number) {
  return api.delete('/reports/' + id)
}
