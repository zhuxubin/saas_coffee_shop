import type { ReactElement } from 'react'
import { Navigate, Route, Routes } from 'react-router-dom'
import { getStoredAdmin, getToken } from './auth'
import AdminLayout from './layouts/AdminLayout'
import MerchantLayout from './layouts/MerchantLayout'
import LoginPage from './pages/LoginPage'
import MerchantsPage from './pages/admin/MerchantsPage'
import PlatformOrdersPage from './pages/admin/PlatformOrdersPage'
import PlatformOverviewPage from './pages/admin/PlatformOverviewPage'
import MerchantOverviewPage from './pages/merchant/OverviewPage'
import OrdersPage from './pages/merchant/OrdersPage'
import ProductsPage from './pages/merchant/ProductsPage'
import StoreSettingsPage from './pages/merchant/StoreSettingsPage'

function RequireRole({ role, children }: { role: string; children: ReactElement }) {
  const token = getToken()
  const admin = getStoredAdmin()
  if (!token || !admin) {
    return <Navigate to="/login" replace />
  }
  if (admin.role !== role) {
    const home = admin.role === 'merchant_owner' ? '/merchant/store' : '/admin/merchants'
    return <Navigate to={home} replace />
  }
  return children
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />

      <Route
        path="/admin"
        element={
          <RequireRole role="platform_admin">
            <AdminLayout />
          </RequireRole>
        }
      >
        <Route index element={<Navigate to="/admin/merchants" replace />} />
        <Route path="overview" element={<PlatformOverviewPage />} />
        <Route path="merchants" element={<MerchantsPage />} />
        <Route path="orders" element={<PlatformOrdersPage />} />
      </Route>

      <Route
        path="/merchant"
        element={
          <RequireRole role="merchant_owner">
            <MerchantLayout />
          </RequireRole>
        }
      >
        <Route index element={<Navigate to="/merchant/store" replace />} />
        <Route path="overview" element={<MerchantOverviewPage />} />
        <Route path="orders" element={<OrdersPage />} />
        <Route path="products" element={<ProductsPage />} />
        <Route path="store" element={<StoreSettingsPage />} />
      </Route>

      <Route path="*" element={<Navigate to="/login" replace />} />
    </Routes>
  )
}
