 import ReactECharts from 'echarts-for-react'
 
 interface Props {
   data: { name: string; value: number }[]
   title?: string
 }
 
 export default function EnergyPieChart({ data, title }: Props) {
   const colors = ['#F39C12', '#3498DB', '#E74C3C', '#9B59B6', '#1ABC9C']
   const option = {
     title: title ? { text: title, left: 'center', textStyle: { fontSize: 14 } } : undefined,
     tooltip: { trigger: 'item' as const, formatter: '{b}: {c} ({d}%)' },
     series: [{
       type: 'pie' as const,
       radius: ['40%', '65%'],
       center: ['50%', '55%'],
       data: data.map((d, i) => ({ ...d, itemStyle: { color: colors[i % colors.length] } })),
       label: { fontSize: 12 },
     }],
   }
   return <ReactECharts option={option} style={{ height: 300 }} />
 }
