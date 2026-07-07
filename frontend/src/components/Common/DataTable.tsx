 interface Column<T> {
   key: string
   title: string
   render?: (record: T) => React.ReactNode
 }
 
 interface Props<T> {
   columns: Column<T>[]
   data: T[]
   loading?: boolean
 }
 
 export default function DataTable<T extends Record<string, unknown>>({ columns, data, loading }: Props<T>) {
   if (loading) return <div style={{ padding: 24, textAlign: 'center', color: '#999' }}>加载中...</div>
   if (!data?.length) return <div style={{ padding: 24, textAlign: 'center', color: '#999' }}>暂无数据</div>
 
   return (
     <table style={{ width: '100%', borderCollapse: 'collapse', background: '#fff', borderRadius: 4 }}>
       <thead>
         <tr style={{ background: '#f8f9fa', borderBottom: '2px solid #e0e0e0' }}>
           {columns.map((col) => (
             <th key={col.key} style={{ padding: '10px 12px', textAlign: 'left', fontSize: 13, color: '#666' }}>
               {col.title}
             </th>
           ))}
         </tr>
       </thead>
       <tbody>
         {data.map((record, idx) => (
           <tr key={idx} style={{ borderBottom: '1px solid #f0f0f0' }}>
             {columns.map((col) => (
               <td key={col.key} style={{ padding: '8px 12px', fontSize: 13 }}>
                 {col.render ? col.render(record) : String(record[col.key] ?? '')}
               </td>
             ))}
           </tr>
         ))}
       </tbody>
     </table>
   )
 }
