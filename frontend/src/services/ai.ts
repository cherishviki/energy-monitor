import api from './api'

export async function getAnomalyDetection() {
  const res = await api.get('/ai/anomaly/current')
  return res.data
}

export async function getRecommendations() {
  const res = await api.get('/ai/recommend')
  return res.data
}

export async function getEfficiencyScores() {
  const res = await api.get('/ai/efficiency')
  return res.data
}

export async function getForecast() {
  const res = await api.get('/ai/forecast')
  return res.data
}

export async function sendCopilotMessage(message: string) {
  const res = await api.post('/ai/copilot', { message })
  return res.data
}
