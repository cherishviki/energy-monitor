import api from './api'

export async function getProductionLines() {
  const res = await api.get('/production/lines')
  return res.data
}

export async function getProductionTeams() {
  const res = await api.get('/production/teams')
  return res.data
}

export async function createLine(data: { line_name: string; line_code: string; area: string }) {
  const res = await api.post('/production/lines', data)
  return res.data
}

export async function createTeam(data: { team_name: string; team_code: string; shift_type: string }) {
  const res = await api.post('/production/teams', data)
  return res.data
}

export async function bindLineTeam(lineId: number, teamId: number, date: string) {
  const res = await api.post('/production/bind', { line_id: lineId, team_id: teamId, effective_date: date })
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
