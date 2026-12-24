import { lazy, Suspense } from 'react'
import { Navigate, Route, Routes } from 'react-router-dom'
import { Spin } from 'antd'
import { crudConfigs } from './crudConfigs'

const ProtectedRoute = lazy(() => import('./components/ProtectedRoute'))
const AdminLayout = lazy(() => import('./layout/AdminLayout'))
const Login = lazy(() => import('./pages/Login'))
const Dashboard = lazy(() => import('./pages/Dashboard'))
const Articles = lazy(() => import('./pages/Articles'))
const ArticleEdit = lazy(() => import('./pages/ArticleEdit'))
const CrudPage = lazy(() => import('./pages/CrudPage'))
const AboutPage = lazy(() => import('./pages/AboutPage'))
const SiteConfig = lazy(() => import('./pages/SiteConfig'))
const ApiDocs = lazy(() => import('./pages/ApiDocs'))
const McpDocs = lazy(() => import('./pages/McpDocs'))
const Tokens = lazy(() => import('./pages/Tokens'))
const EvolutionWorks = lazy(() => import('./pages/EvolutionWorks'))
const ImageHost = lazy(() => import('./pages/ImageHost'))
const NavPage = lazy(() => import('./pages/NavPage'))
const FeedbackPage = lazy(() => import('./pages/FeedbackPage'))
const ArticlePrompts = lazy(() => import('./pages/ArticlePrompts'))
const AuditLogs = lazy(() => import('./pages/AuditLogs'))
const ChangePassword = lazy(() => import('./pages/ChangePassword'))

function PageFallback() {
  return (
    <div style={{ display: 'flex', justifyContent: 'center', padding: '80px 0', minHeight: 240 }}>
      <Spin size="large" />
    </div>
  )
}

export default function App() {
  return (
    <Suspense fallback={<PageFallback />}>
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
            <Route path="tokens" element={<Tokens />} />
            <Route path="evolution-works" element={<EvolutionWorks />} />
            <Route path="image-host" element={<ImageHost />} />
            <Route path="nav" element={<NavPage />} />
            <Route path="password" element={<ChangePassword />} />
            <Route path="api-docs" element={<ApiDocs />} />
            <Route path="mcp-docs" element={<McpDocs />} />
            <Route path="feedback" element={<FeedbackPage />} />
            <Route path="article-prompts" element={<ArticlePrompts />} />
            <Route path="audit-logs" element={<AuditLogs />} />
          </Route>
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </Suspense>
  )
}
