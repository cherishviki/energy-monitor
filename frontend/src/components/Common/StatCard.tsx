import { ReactNode } from 'react'

interface StatCardProps {
  icon: ReactNode
  label: string
  value: string | number
  color?: string
  change?: { value: string; positive: boolean }
  onClick?: () => void
}

export default function StatCard({ icon, label, value, color, change, onClick }: StatCardProps) {
  return (
    <div className="stat-card" onClick={onClick} style={onClick ? { cursor: 'pointer' } : undefined}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
        <div style={{
          width: 40, height: 40, borderRadius: 8,
          background: color ? `${color}15` : 'var(--color-primary-light)15',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          color: color || 'var(--color-primary)',
        }}>
          {icon}
        </div>
        <span className="stat-card__label">{label}</span>
      </div>
      <span className="stat-card__value" style={color ? { color } : undefined}>
        {value}
      </span>
      {change && (
        <span className="stat-card__change" style={{ color: change.positive ? 'var(--color-success)' : 'var(--color-danger)' }}>
          {change.positive ? '↑' : '↓'} {change.value}
        </span>
      )}
    </div>
  )
}
