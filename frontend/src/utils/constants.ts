 export const API_BASE = '/api/v1'
 
 export const ENERGY_COLORS: Record<string, string> = {
   electricity: '#F39C12',
   water: '#3498DB',
   gas: '#E74C3C',
   steam: '#9B59B6',
   air: '#1ABC9C',
 }
 
 export const ENERGY_LABELS: Record<string, string> = {
   electricity: '电力',
   water: '水',
   gas: '天然气',
   steam: '蒸汽',
   air: '压缩空气',
 }
 
 export const ALERT_SEVERITY: Record<string, string> = {
   info: '信息',
   warning: '警告',
   critical: '严重',
 }
 
 export const DEVICE_STATUS: Record<string, string> = {
   online: '在线',
   offline: '离线',
   fault: '故障',
 }
