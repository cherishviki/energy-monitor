 export interface EnergyType {
   id: number
   type_code: string
   type_name: string
   unit: string
   price_per_unit: number
   carbon_factor: number
 }
 
 export interface EnergySummary {
   energy_type: string
   total_value: number
   unit: string
 }
 
 export interface EnergyReading {
   ts: string
   device_id: number
   energy_type: string
   value: number
   total: number
 }
 
 export interface EnergyTrend {
   period: string
   avg_value: number
   max_value: number
   min_value: number
   total: number
 }
