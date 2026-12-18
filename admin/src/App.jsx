import { Navigate, Route, Routes } from 'react-router-dom'
import ProtectedRoute from './components/ProtectedRoute'
import AdminLayout from './layout/AdminLayout'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import Articles from './pages/Articles'
import ArticleEdit from './pages/ArticleEdit'
import CrudPage from './pages/CrudPage'
import AboutPage from './pages/AboutPage'
import SiteConfig from './pages/SiteConfig'
import { crudConfigs } from './crudConfigs'

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route element={<ProtectedRoute />}>
        <Route element={<AdminLayout />}>
          <Route index element={<Dashboard />} />
          <Route path="articles" element={<Articles />} />
          <Route path="articles/new" element={<ArticleEdit />} />
          <Route path="articles/:id/edit" element={<ArticleEdit />} />
          {Object.keys(crudConfigs).map((key) => (
            <Route
              key={key}
              path={key.replace(/_/g, '-')}
              element={<CrudPage configKey={key} />}
            />
          ))}
          <Route path="about" element={<AboutPage />} />
          <Route path="site-config" element={<SiteConfig />} />
        </Route>
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
