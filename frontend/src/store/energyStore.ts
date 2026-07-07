 import { create } from 'zustand'
 import type { EnergySummary } from '../types/energy'
 
 interface EnergyState {
   summary: EnergySummary[] | null
   loading: boolean
   setSummary: (data: EnergySummary[]) => void
   setLoading: (v: boolean) => void
 }
 
 export const useEnergyStore = create<EnergyState>((set) => ({
   summary: null,
   loading: false,
   setSummary: (data) => set({ summary: data, loading: false }),
   setLoading: (v) => set({ loading: v }),
 }))
