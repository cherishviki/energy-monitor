interface Alert {
  id: number
  device_id: number
  alert_time: string
  actual_value: number
  message: string
  severity: string
  status: string
}

interface Props {
  alerts: Alert[]
  onConfirm?: (id: number) => void
  onResolve?: (id: number) => void
}

const sevConfig: Record<string, { label: string; className: string; dot: string }> = {
  info: { label: '信息', className: 'badge--info', dot: '#3B82F6' },
  warning: { label: '警告', className: 'badge--warning', dot: '#F59E0B' },
  critical: { label: '严重', className: 'badge--danger', dot: '#EF4444' },
}


const DEVICE_COLORS = ['#3B82F6', '#10B981', '#F59E0B', '#8B5CF6', '#EC4899', '#06B6D4', '#F97316', '#6366F1']
const getDeviceColor = (deviceId: number) => DEVICE_COLORS[((deviceId - 1) % DEVICE_COLORS.length + DEVICE_COLORS.length) % DEVICE_COLORS.length]

export default function AlertPanel({ alerts, onConfirm, onResolve }: Props) {
  if (alerts.length === 0) {
    return <div className="empty-state"><p>暂无告警</p></div>
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      {alerts.map((a) => {
        const cfg = sevConfig[a.severity] || sevConfig.info
        const devColor = getDeviceColor(a.device_id)
        return (
          <div key={a.id} style={{
            display: 'flex', alignItems: 'flex-start', gap: 12,
            padding: '12px 14px',
            background: devColor + '12',
            border: '1px solid ' + devColor + '35',
            borderRadius: 'var(--radius-sm)',
            transition: 'box-shadow 0.15s',
          }}
            onMouseEnter={(e) => (e.currentTarget.style.boxShadow = 'var(--card-shadow-hover)')}
            onMouseLeave={(e) => (e.currentTarget.style.boxShadow = 'none')}
          >
            <div style={{ width: 8, height: 8, borderRadius: '50%', background: devColor, marginTop: 5, flexShrink: 0 }} />
            <div style={{ flex: 1, minWidth: 0 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 4 }}>
                <span style={{ fontWeight: 600, fontSize: 13, color: 'var(--color-text)' }}>{a.message}</span>
                <span className={'badge ' + cfg.className} style={{ lineHeight: 1.4 }}>{cfg.label}</span>
              </div>
              <div style={{ fontSize: 12, color: 'var(--color-text-muted)' }}>
                设备 #{a.device_id} · {a.alert_time} · 值: {a.actual_value}
              </div>
            </div>
            {(a.status === 'unconfirmed' || a.status === 'confirmed') && (
              <div style={{ display: 'flex', gap: 6, flexShrink: 0 }}>
                {a.status === 'unconfirmed' && onConfirm && (
                  <button onClick={() => onConfirm(a.id)} className="btn-secondary" style={{ padding: '3px 10px', fontSize: 12 }}>
                    确认
                  </button>
                )}
                {onResolve && (
                  <button onClick={() => onResolve(a.id)} className="btn-primary" style={{ padding: '3px 10px', fontSize: 12 }}>
                    解除
                  </button>
                )}
              </div>
            )}
          </div>
        )
      })}
    </div>
  )
}
