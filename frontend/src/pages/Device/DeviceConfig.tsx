import { useState } from 'react'

export default function DeviceConfig() {
  const [form, setForm] = useState({
    device_name: '', device_code: '', energy_type_id: 1,
    line_id: 1, protocol_type: 'modbus', protocol_config: '{}',
    collect_interval: 60, location: '',
  })

  return (
    <div>
      <h3 className="page-heading">采集配置</h3>
      <div className="card" style={{ maxWidth: 600 }}>
        <div className="card-body">
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
            {Object.entries(form).map(([key, val]) => (
              <div key={key}>
                <label className="form-label" style={{ marginBottom: 4 }}>{key}</label>
                <input className="form-input" value={val as string}
                  onChange={(e) => setForm({ ...form, [key]: e.target.value })} />
              </div>
            ))}
          </div>
          <button className="btn-primary" style={{ marginTop: 16 }}>
            保存配置
          </button>
        </div>
      </div>
    </div>
  )
}
