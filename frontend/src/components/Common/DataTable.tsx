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
  if (loading) return <div className="empty-state"><p>加载中...</p></div>
  if (!data?.length) return <div className="empty-state"><p>暂无数据</p></div>

  return (
    <table className="data-table">
      <thead>
        <tr>
          {columns.map((col) => (
            <th key={col.key}>{col.title}</th>
          ))}
        </tr>
      </thead>
      <tbody>
        {data.map((record, idx) => (
          <tr key={idx}>
            {columns.map((col) => (
              <td key={col.key}>
                {col.render ? col.render(record) : String(record[col.key] ?? '')}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  )
}
