 import dayjs from 'dayjs'
 
 export function formatNumber(n: number | null | undefined, decimals = 2): string {
   if (n === null || n === undefined) return '-'
   return n.toLocaleString('zh-CN', { minimumFractionDigits: decimals, maximumFractionDigits: decimals })
 }
 
 export function formatDateTime(t: string | null | undefined): string {
   if (!t) return '-'
   return dayjs(t).format('YYYY-MM-DD HH:mm')
 }
 
 export function formatDate(t: string | null | undefined): string {
   if (!t) return '-'
   return dayjs(t).format('YYYY-MM-DD')
 }
 
 export function formatPercent(n: number): string {
   return (n * 100).toFixed(1) + '%'
 }
