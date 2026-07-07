 import { useEffect } from 'react'
 import { useEnergyStore } from '../store/energyStore'
 import { getEnergySummary } from '../services/energy'
 
 export function useEnergyData(start?: string, end?: string) {
   const { summary, loading, setSummary, setLoading } = useEnergyStore()
 
   useEffect(() => {
     setLoading(true)
     getEnergySummary(start, end)
       .then((res) => setSummary(res.data))
       .catch(() => setLoading(false))
   }, [start, end])
 
   return { summary, loading }
 }
