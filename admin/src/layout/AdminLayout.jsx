import { Button, Space } from 'antd'
import {
  DashboardOutlined,
  FileTextOutlined,
  TagsOutlined,
  FolderOutlined,
  BookOutlined,
  AppstoreOutlined,
  ProjectOutlined,
  PictureOutlined,
  LinkOutlined,
  GlobalOutlined,
  SettingOutlined,
  ContainerOutlined,
  UserOutlined,
} from '@ant-design/icons'
import { ProLayout } from '@ant-design/pro-components'
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useAuth } from '../AuthContext'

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
      { path: '/projects', name: '项目展示', icon: <ProjectOutlined /> },
      { path: '/carousels', name: '首页轮播', icon: <PictureOutlined /> },
      { path: '/friend-links', name: '友链管理', icon: <LinkOutlined /> },
      { path: '/menu-links', name: '个人外链', icon: <GlobalOutlined /> },
    ],
  },
  {
    path: '/site-group',
    name: '站点设置',
    icon: <SettingOutlined />,
    routes: [
      { path: '/about', name: '关于页面', icon: <FileTextOutlined /> },
      { path: '/site-config', name: '站点配置', icon: <SettingOutlined /> },
    ],
  },
]

export default function AdminLayout() {
  const location = useLocation()
  const navigate = useNavigate()
  const { user, logout } = useAuth()

  const handleLogout = async () => {
    await logout()
    navigate('/login', { replace: true })
  }

  return (
    <ProLayout
      title="izone 管理台"
      logo={false}
      layout="side"
      fixSiderbar
      fixedHeader
      siderWidth={220}
      location={{ pathname: location.pathname }}
      route={{ path: '/', routes: menuRoutes }}
      menuItemRender={(item, dom) => (item.path ? <Link to={item.path}>{dom}</Link> : dom)}
      actionsRender={() => [
        <Button key="site" type="text" onClick={() => window.open('/', '_blank')}>查看博客</Button>,
        <Button key="logout" type="text" danger onClick={handleLogout}>退出登录</Button>,
      ]}
      avatarProps={{
        size: 'small',
        icon: <UserOutlined />,
        title: user?.username || 'admin',
        style: { backgroundColor: '#1677ff' },
      }}
      contentStyle={{ padding: 24, minHeight: 'calc(100vh - 64px)' }}
    >
      <Outlet />
    </ProLayout>
  )
}
