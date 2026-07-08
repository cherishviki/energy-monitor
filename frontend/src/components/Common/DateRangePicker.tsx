 interface Props {
   start: string
   end: string
   onChange: (start: string, end: string) => void
 }
 
 export default function DateRangePicker({ start, end, onChange }: Props) {
   return (
     <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
       <input type="date" value={start} onChange={(e) => onChange(e.target.value, end)}
         style={{ padding: '4px 8px', border: '1px solid var(--color-border)', borderRadius: 'var(--radius-sm)', fontSize: 13 }} />
       <span style={{ color: 'var(--color-text-muted)' }}>至</span>
       <input type="date" value={end} onChange={(e) => onChange(start, e.target.value)}
         style={{ padding: '4px 8px', border: '1px solid var(--color-border)', borderRadius: 'var(--radius-sm)', fontSize: 13 }} />
     </div>
   )
 }
