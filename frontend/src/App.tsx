 import { Routes, Route, Navigate } from 'react-router-dom'
 import { MainLayout } from './components/Layout/MainLayout'
 import Login from './pages/Login/Login'
 import EnergyDashboard from './pages/Dashboard/EnergyDashboard'
 import MultiDimAnalysis from './pages/Analysis/MultiDimAnalysis'
 import TrendAnalysis from './pages/Analysis/TrendAnalysis'
 import AlertList from './pages/Alert/AlertList'
 import AlertRules from './pages/Alert/AlertRules'
 import ReportList from './pages/Report/ReportList'
 import DeviceList from './pages/Device/DeviceList'
 import UserManagement from './pages/Settings/UserManagement'
 import ProductionLines from './pages/Settings/ProductionLines'
 import KpiManagement from './pages/Settings/KpiManagement'
 import DeviceConfig from './pages/Device/DeviceConfig'
 import AIInsights from './pages/Analysis/AIInsights'
import Benchmark from './pages/Analysis/Benchmark'
 import { useAuthStore } from './store/authStore'
 
 function ProtectedRoute({ children }: { children: React.ReactNode }) {
   const token = useAuthStore((s) => s.token)
   if (!token) return <Navigate to="/login" replace />
   return <>{children}</>
 }
 
 export default function App() {
   return (
     <Routes>
       <Route path="/login" element={<Login />} />
       <Route path="/" element={<ProtectedRoute><MainLayout /></ProtectedRoute>}>
         <Route index element={<Navigate to="/dashboard" replace />} />
         <Route path="dashboard" element={<EnergyDashboard />} />
         <Route path="analysis/multi-dim" element={<MultiDimAnalysis />} />
         <Route path="analysis/trend" element={<TrendAnalysis />} />
         $1
          <Route path='analysis/ai' element={<AIInsights />} />
         <Route path="alert" element={<AlertList />} />
         <Route path="alert/rules" element={<AlertRules />} />
         <Route path="report" element={<ReportList />} />
         <Route path="device" element={<DeviceList />} />
         <Route path="device/config" element={<DeviceConfig />} />
         <Route path="settings/users" element={<UserManagement />} />
         <Route path="settings/lines" element={<ProductionLines />} />
         <Route path="settings/kpi" element={<KpiManagement />} />
       </Route>
     </Routes>
   )
 }

