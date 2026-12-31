import { Tooltip, Avatar } from 'antd'
import {
  DashboardOutlined,
  FileTextOutlined,
  TagsOutlined,
  FolderOutlined,
  BookOutlined,
  AppstoreOutlined,
  LinkOutlined,
  GlobalOutlined,
  SettingOutlined,
  ContainerOutlined,
  UserOutlined,
  BulbOutlined,
  BulbFilled,
  DesktopOutlined,
  ExportOutlined,
  GithubOutlined,
  LogoutOutlined,
  ApiOutlined,
  CodeOutlined,
  DeploymentUnitOutlined,
  KeyOutlined,
  ExperimentOutlined,
  CloudUploadOutlined,
  LockOutlined,
  CompassOutlined,
  CommentOutlined,
  FormOutlined,
  AuditOutlined,
  TagOutlined,
} from '@ant-design/icons'
import { ProLayout } from '@ant-design/pro-components'
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useAuth } from '../AuthContext'
import { useAdminTheme } from '../AdminTheme'
import { useSiteConfig } from '../site'
import BrandMark from '../components/BrandMark'
import { APP_VERSION } from '../version'

const menuRoutes = [
  { path: '/', name: '总览', icon: <DashboardOutlined /> },
  { path: '/articles', name: '文章管理', icon: <FileTextOutlined /> },
  {
    path: '/taxonomy',
    name: '分类与标签',
    icon: <TagsOutlined />,
    routes: [
      { path: '/categories', name: '分类管理', icon: <FolderOutlined /> },
      { path: '/tags', name: '标签管理', icon: <TagsOutlined /> },
    ],
  },
  {
    path: '/subject-group',
    name: '专题',
    icon: <BookOutlined />,
    routes: [
      { path: '/subjects', name: '专题管理', icon: <BookOutlined /> },
      { path: '/topics', name: '主题管理', icon: <AppstoreOutlined /> },
    ],
  },
  {
    path: '/content-group',
    name: '其他内容',
    icon: <ContainerOutlined />,
    routes: [
      { path: '/notes', name: '便签笔记', icon: <ContainerOutlined /> },
      { path: '/evolution-works', name: '模型进化史', icon: <ExperimentOutlined /> },
      { path: '/friend-links', name: '友链管理', icon: <LinkOutlined /> },
      { path: '/menu-links', name: '个人外链', icon: <GlobalOutlined /> },
      { path: '/nav', name: '导航页面', icon: <CompassOutlined /> },
    ],
  },
  {
    path: '/site-group',
    name: '站点设置',
    icon: <SettingOutlined />,
    routes: [
      { path: '/about', name: '关于页面', icon: <FileTextOutlined /> },
      { path: '/site-config', name: '站点配置', icon: <SettingOutlined /> },
      { path: '/image-host', name: '图床配置', icon: <CloudUploadOutlined /> },
    ],
  },
  {
    path: '/dev-group',
    name: '开发与对接',
    icon: <ApiOutlined />,
    routes: [
      { path: '/tokens', name: '访问令牌', icon: <KeyOutlined /> },
      { path: '/api-docs', name: '接口文档', icon: <CodeOutlined /> },
      { path: '/mcp-docs', name: 'MCP 对接', icon: <DeploymentUnitOutlined /> },
      { path: '/article-prompts', name: '写作提示词', icon: <FormOutlined /> },
      { path: '/feedback', name: '问题反馈', icon: <CommentOutlined /> },
      { path: '/audit-logs', name: '审计日志', icon: <AuditOutlined /> },
    ],
  },
  { path: '/password', name: '修改密码', icon: <LockOutlined /> },
]

const themeButtons = [
  { value: 'light', label: '亮色', icon: <BulbOutlined /> },
  { value: 'dark', label: '暗色', icon: <BulbFilled /> },
  { value: 'system', label: '随系统', icon: <DesktopOutlined /> },
]

const PROJECT_SOURCE_URL = 'https://github.com/Hopetree/izone'

function AdminSiderFooter({ collapsed }) {
  const { mode, setMode } = useAdminTheme()
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  const handleLogout = async () => {
    await logout()
    navigate('/login', { replace: true })
  }
  const handleVisit = () => window.open('/', '_blank', 'noopener')

  if (collapsed) {
    const current = themeButtons.find((t) => t.value === mode) || themeButtons[2]
    const next = themeButtons[(themeButtons.findIndex((t) => t.value === current.value) + 1) % themeButtons.length]
    return (
      <div className="admin-sider-footer admin-sider-footer--collapsed">
        <Tooltip title="项目源码" placement="right">
          <a
            className="admin-icon-action"
            href={PROJECT_SOURCE_URL}
            target="_blank"
            rel="noopener noreferrer"
            aria-label="项目源码"
          >
            <GithubOutlined />
          </a>
        </Tooltip>
        <Tooltip title={`主题：${current.label}（点击切换为${next.label}）`} placement="right">
          <button type="button" className="admin-icon-action" onClick={() => setMode(next.value)} aria-label="切换主题">
            {current.icon}
          </button>
        </Tooltip>
        <Tooltip title="退出登录" placement="right">
          <button type="button" className="admin-icon-action admin-icon-action--danger" onClick={handleLogout} aria-label="退出登录">
            <LogoutOutlined />
          </button>
        </Tooltip>
      </div>
    )
  }

  return (
    <div className="admin-sider-footer">
      <div className="admin-theme-row">
        <span className="admin-theme-row__label">外观主题</span>
        <div className="admin-theme-switch" role="group" aria-label="主题切换">
          {themeButtons.map((t) => (
            <Tooltip key={t.value} title={t.label}>
              <button
                type="button"
                className={`admin-theme-btn ${mode === t.value ? 'is-active' : ''}`}
                onClick={() => setMode(t.value)}
                aria-label={t.label}
              >
                {t.icon}
              </button>
            </Tooltip>
          ))}
        </div>
      </div>
      <div className="admin-user-card">
        <div className="admin-user-card__main">
          <Avatar size={34} icon={<UserOutlined />} className="admin-user-avatar" />
          <div className="admin-user-card__meta">
            <strong>{user?.username || 'admin'}</strong>
            <span>超级管理员</span>
          </div>
        </div>
        <div className="admin-user-card__actions">
          <Tooltip title="查看博客">
            <button type="button" className="admin-icon-action" onClick={handleVisit} aria-label="查看博客">
              <ExportOutlined />
            </button>
          </Tooltip>
          <Tooltip title="退出登录">
            <button type="button" className="admin-icon-action admin-icon-action--danger" onClick={handleLogout} aria-label="退出登录">
              <LogoutOutlined />
            </button>
          </Tooltip>
        </div>
      </div>
      <div className="admin-sider-meta">
        <a
          className="admin-github-link"
          href={PROJECT_SOURCE_URL}
          target="_blank"
          rel="noopener noreferrer"
          title="查看项目源码"
        >
          <GithubOutlined />
          <span>Github</span>
        </a>
        <span className="admin-meta-divider" aria-hidden="true" />
        <span className="admin-version" title="当前版本（与 git tag 一致）">
          <TagOutlined className="admin-version__icon" />
          {APP_VERSION}
        </span>
      </div>
    </div>
  )
}

export default function AdminLayout() {
  const location = useLocation()
  const siteConfig = useSiteConfig()

  return (
    <ProLayout
      title={siteConfig.site_logo_name || 'TendCode'}
      logo={<BrandMark size={28} className="admin-layout-mark" />}
      layout="side"
      fixSiderbar
      siderWidth={220}
      location={{ pathname: location.pathname }}
      route={{ path: '/', routes: menuRoutes }}
      menuItemRender={(item, dom) => (item.path ? <Link to={item.path}>{dom}</Link> : dom)}
      onMenuHeaderClick={() => { window.location.href = '/' }}
      menuFooterRender={(props) => <AdminSiderFooter collapsed={!!props?.collapsed} />}
      contentStyle={{ padding: 24, minHeight: '100vh' }}
    >
      <Outlet />
    </ProLayout>
  )
}
