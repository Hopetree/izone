import { useState } from 'react'
import { App as AntdApp, Button, Form, Input } from 'antd'
import { LockOutlined, UserOutlined } from '@ant-design/icons'
import { useLocation, useNavigate } from 'react-router-dom'
import { useAuth } from '../AuthContext'
import { useSiteConfig } from '../site'
import BrandMark from '../components/BrandMark'

export default function Login() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const { message } = AntdApp.useApp()
  const [loading, setLoading] = useState(false)
  const siteConfig = useSiteConfig()
  const adminTitle = siteConfig.site_logo_name ? `${siteConfig.site_logo_name} 管理后台` : '管理后台'

  const onFinish = async (values) => {
    setLoading(true)
    try {
      await login(values.username.trim(), values.password)
      message.success('登录成功')
      const from = location.state?.from?.pathname
      navigate(from && from !== '/login' ? from : '/', { replace: true })
    } catch (e) {
      message.error(e.message || '登录失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page">
      <div className="login-card">
        <div className="login-title">
          <BrandMark size={52} className="login-brand-mark" />
          <h1>{adminTitle}</h1>
        </div>
        <Form layout="vertical" size="large" onFinish={onFinish} initialValues={{ username: '', password: '' }}>
          <Form.Item name="username" rules={[{ required: true, message: '请输入用户名' }]}>
            <Input prefix={<UserOutlined style={{ color: '#94a3b8' }} />} placeholder="用户名" autoComplete="username" autoFocus />
          </Form.Item>
          <Form.Item name="password" rules={[{ required: true, message: '请输入密码' }]}>
            <Input.Password prefix={<LockOutlined style={{ color: '#94a3b8' }} />} placeholder="密码" autoComplete="current-password" />
          </Form.Item>
          <Form.Item style={{ marginBottom: 12 }}>
            <Button type="primary" htmlType="submit" block loading={loading} style={{ height: 44, fontWeight: 600 }}>
              登录
            </Button>
          </Form.Item>
        </Form>
        <div style={{ textAlign: 'center', fontSize: 13 }}>
          <a href="/" style={{ color: '#64748b' }}>返回博客首页</a>
        </div>
      </div>
    </div>
  )
}
