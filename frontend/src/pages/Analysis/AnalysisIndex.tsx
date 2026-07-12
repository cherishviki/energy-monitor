import { useState } from "react"
import DateRangePicker from "../../components/Common/DateRangePicker"
import EnergyBarChart from "../../components/Charts/EnergyBarChart"
import EnergyLineChart from "../../components/Charts/EnergyLineChart"

type TabKey = "multi" | "trend"

export default function AnalysisIndex() {
  const [activeTab, setActiveTab] = useState<TabKey>("multi")
  const [start, setStart] = useState("2026-01-01")
  const [end, setEnd] = useState("2026-12-31")

  const mockData = [
    { name: "??A", value: 1280 },
    { name: "??B", value: 960 },
    { name: "??C", value: 1420 },
    { name: "??D", value: 750 },
  ]

  const mockTrend = Array.from({ length: 12 }, (_, i) => ({
    time: `${2026}-${String(i + 1).padStart(2, "0")}`,
    value: Math.round(800 + Math.random() * 400),
  }))

  const tabs: { key: TabKey; label: string }[] = [
    { key: "multi", label: "????" },
    { key: "trend", label: "????" },
  ]

  return (
    <div>
      <h3 className="page-heading">????</h3>
      <div style={{ marginBottom: 16 }}>
        <DateRangePicker start={start} end={end} onChange={(s, e) => { setStart(s); setEnd(e) }} />
      </div>

      <div style={{ display: "flex", gap: 0, marginBottom: 16, borderBottom: "1px solid var(--color-border)" }}>
        {tabs.map((tab) => (
          <button key={tab.key} onClick={() => setActiveTab(tab.key)}
            style={{
              padding: "8px 20px", fontSize: 14, border: "none",
              background: "none", cursor: "pointer",
              borderBottom: activeTab === tab.key ? "2px solid var(--color-primary)" : "2px solid transparent",
              color: activeTab === tab.key ? "var(--color-primary)" : "var(--color-text-secondary)",
              fontWeight: activeTab === tab.key ? 600 : 400,
              transition: "all 0.15s ease", marginBottom: -1,
            }}>
            {tab.label}
          </button>
        ))}
      </div>

      {activeTab === "multi" && (
        <div style={{ background: "var(--color-surface)", padding: "var(--space-lg)", borderRadius: "var(--radius-sm)" }}>
          <EnergyBarChart data={mockData} title="???????" />
        </div>
      )}
      {activeTab === "trend" && (
        <div style={{ background: "var(--color-surface)", padding: "var(--space-lg)", borderRadius: "var(--radius-sm)" }}>
          <EnergyLineChart data={mockTrend} title="??????" unit="kWh" />
        </div>
      )}
    </div>
  )
}
