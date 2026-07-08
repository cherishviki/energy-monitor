 import ReactECharts from 'echarts-for-react'
 
 interface Props {
   data: { time: string; value: number }[]
   title?: string
   unit?: string
   color?: string
 }
 
 export default function EnergyLineChart({ data, title, unit, color = 'var(--color-info)' }: Props) {
   const option = {
     title: title ? { text: title, left: 'center', textStyle: { fontSize: 14 } } : undefined,
     tooltip: { trigger: 'axis' as const },
     xAxis: { type: 'category' as const, data: data.map((d) => d.time), axisLabel: { fontSize: 11 } },
     yAxis: { type: 'value' as const, name: unit, nameTextStyle: { fontSize: 11 } },
     series: [{ type: 'line' as const, data: data.map((d) => d.value), smooth: true, color, areaStyle: { opacity: 0.1, color } }],
     grid: { left: 50, right: 20, top: title ? 40 : 20, bottom: 30 },
   }
   return <ReactECharts option={option} style={{ height: 300 }} />
 }
