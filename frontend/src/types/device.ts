 export interface Device {
   id: number
   device_name: string
   device_code: string
   energy_type_id: number
   line_id: number
   protocol_type: string
   protocol_config: string
   location: string
   status: string
   collect_interval: number
   last_reading_time: string | null
   created_at: string
 }
