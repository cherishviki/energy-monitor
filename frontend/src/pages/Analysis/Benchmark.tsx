import { useEffect } from 'react'
import { useNavigate } from 'react-router-dom'

export default function Benchmark() {
  const navigate = useNavigate()
  useEffect(() => { navigate('/analysis/multi-dim', { replace: true }) }, [navigate])
  return null
}
