 import api from "./api"

export async function getReports(page = 1, pageSize = 20) {
  const res = await api.get("/reports", { params: { page, page_size: pageSize } })
   return res.data
 }
 
export async function generateReport(data: Record<string, unknown>) {
  const res = await api.post("/reports/generate", data)
  return res.data
}

 export async function downloadReport(id: number | string, filename: string) {
   const res = await api.get("/reports/" + id + "/download", { responseType: "blob" })
   const url = URL.createObjectURL(new Blob([res.data]))
   const a = document.createElement("a")
   a.href = url
   a.download = filename + ".html"
   document.body.appendChild(a)
   a.click()
   document.body.removeChild(a)
   URL.revokeObjectURL(url)
 }

export async function viewReport(id: number | string) {
  const res = await api.get("/reports/" + id + "/download", { responseType: "blob" })
  const url = URL.createObjectURL(new Blob([res.data], { type: "text/html; charset=utf-8" }))
  window.open(url, "_blank")
}

export async function deleteReport(id: number | string) {
  return api.delete("/reports/" + id)
}
