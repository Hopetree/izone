import { useState } from 'react'
import { Alert, App as AntdApp, Button, Card, Form, Input, Space } from 'antd'
import { LockOutlined, SaveOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'

export default function ChangePassword() {
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm()
  const [saving, setSaving] = useState(false)

  const onFinish = async (values) => {
    setSaving(true)
    try {
      await api.put('/admin/password', {
        current_password: values.current_password,
        new_password: values.new_password,
      })
      message.success('密码修改成功，下次登录请使用新密码')
      form.resetFields()
    } catch (e) {
      message.error(e.message || '修改密码失败')
    } finally {
      setSaving(false)
    }
  }

  return (
    <PageContainer title="修改密码" subTitle="修改当前管理员账号的登录密码">
      <Card title="账号安全" style={{ maxWidth: 560 }}>
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 18 }}
          message="修改成功后新密码立即生效；当前后台登录会话与已创建访问令牌不会自动失效，请妥善保管新密码。"
        />
        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          requiredMark={false}
          autoComplete="off"
        >
          <Form.Item
            name="current_password"
            label="当前密码"
            rules={[{ required: true, message: '请输入当前密码' }]}
          >
            <Input.Password
              prefix={<LockOutlined style={{ color: '#94a3b8' }} />}
              placeholder="请输入当前密码"
              autoComplete="current-password"
            />
          </Form.Item>
          <Form.Item
            name="new_password"
            label="新密码"
            extra="至少 8 个字符、最多 72 字节，且不能与当前密码相同"
            rules={[
              { required: true, message: '请输入新密码' },
              {
                validator: (_, value) => {
                  if (!value) return Promise.resolve()
                  if (Array.from(value.trim()).length < 8) {
                    return Promise.reject(new Error('新密码至少需要 8 个字符'))
                  }
                  if (new TextEncoder().encode(value).length > 72) {
                    return Promise.reject(new Error('新密码不能超过 72 字节'))
                  }
                  return Promise.resolve()
                },
              },
            ]}
          >
            <Input.Password
              prefix={<LockOutlined style={{ color: '#94a3b8' }} />}
              placeholder="至少 8 个字符"
              autoComplete="new-password"
            />
          </Form.Item>
          <Form.Item
            name="confirm_password"
            label="确认新密码"
            dependencies={['new_password']}
            rules={[
              { required: true, message: '请再次输入新密码' },
              {
                validator: (_, value) => {
                  if (!value || value === form.getFieldValue('new_password')) return Promise.resolve()
                  return Promise.reject(new Error('两次输入的新密码不一致'))
                },
              },
            ]}
          >
            <Input.Password
              prefix={<LockOutlined style={{ color: '#94a3b8' }} />}
              placeholder="请再次输入新密码"
              autoComplete="new-password"
            />
          </Form.Item>
          <Form.Item style={{ marginBottom: 0 }}>
            <Space>
              <Button type="primary" htmlType="submit" loading={saving} icon={<SaveOutlined />}>
                保存新密码
              </Button>
              <Button onClick={() => form.resetFields()}>重置</Button>
            </Space>
          </Form.Item>
        </Form>
      </Card>
    </PageContainer>
  )
}
