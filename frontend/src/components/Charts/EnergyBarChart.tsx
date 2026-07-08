 import ReactECharts from 'echarts-for-react'
 
 interface Props {
   data: { name: string; value: number }[]
   title?: string
   color?: string
 }
 
 export default function EnergyBarChart({ data, title, color = 'var(--color-primary)' }: Props) {
   const option = {
     title: title ? { text: title, left: 'center', textStyle: { fontSize: 14 } } : undefined,
     tooltip: { trigger: 'axis' as const },
     xAxis: { type: 'category' as const, data: data.map((d) => d.name), axisLabel: { fontSize: 11 } },
     yAxis: { type: 'value' as const },
     series: [{ type: 'bar' as const, data: data.map((d) => d.value), color, barWidth: '60%' }],
     grid: { left: 50, right: 20, top: title ? 40 : 20, bottom: 30 },
   }
   return <ReactECharts option={option} style={{ height: 300 }} />
 }
