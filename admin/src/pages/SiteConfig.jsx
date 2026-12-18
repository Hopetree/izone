import { useEffect, useState } from 'react'
import { App as AntdApp, Button, Card, Col, Form, Input, Row, Select, Spin } from 'antd'
import { SaveOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'

export default function SiteConfig() {
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm()
  const [model, setModel] = useState({})
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    api.get('/admin/site-config')
      .then((data) => {
        setModel(data || {})
        form.setFieldsValue(data || {})
      })
      .catch((e) => message.error(e.message || '加载失败'))
      .finally(() => setLoading(false))
  }, [])

  const onFinish = async (values) => {
    setSaving(true)
    try {
      const payload = { ...model, ...values }
      delete payload.site_url
      delete payload.site_create_date_info
      delete payload.site_create_year
      delete payload.this_year
      await api.put('/admin/site-config', payload)
      setModel(payload)
      message.success('保存成功')
    } catch (e) {
      message.error(e.message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  return (
    <PageContainer
      title="站点配置"
      extra={[
        <Button key="save" type="primary" icon={<SaveOutlined />} loading={saving} onClick={() => form.submit()}>保存配置</Button>,
      ]}
    >
      <Spin spinning={loading}>
        <Card>
          <Form form={form} layout="vertical" onFinish={onFinish}>
            <Row gutter={16}>
              <Col xs={24} md={12}>
                <Form.Item label="网站 LOGO 名称" name="site_logo_name">
                  <Input />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="主页标题" name="site_base_title">
                  <Input />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="标题后缀" name="site_end_title">
                  <Input />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="建站日期（YYYY-MM-DD）" name="site_create_date">
                  <Input placeholder="2018-03-28" />
                </Form.Item>
              </Col>
              <Col span={24}>
                <Form.Item label="网站描述（SEO description）" name="site_description">
                  <Input.TextArea rows={3} />
                </Form.Item>
              </Col>
              <Col span={24}>
                <Form.Item label="网站关键词（site_keywords）" name="site_keywords" extra="站点全局 meta keywords，文章页会优先使用文章标签作为 keywords">
                  <Input />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="个人 Github" name="site_github">
                  <Input />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="ICP 备案号" name="site_icp_number">
                  <Input />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="友盟统计脚本" name="site_cnzz_protocol">
                  <Input.TextArea rows={3} />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="51.la 统计脚本" name="site_la51_protocol">
                  <Input.TextArea rows={3} />
                </Form.Item>
              </Col>
              <Col span={24}>
                <Form.Item label="站长验证代码（HTML）" name="site_verification">
                  <Input.TextArea rows={3} />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="站点协议" name="site_http_type">
                  <Select
                    options={[
                      { label: 'http', value: 'http' },
                      { label: 'https', value: 'https' },
                    ]}
                  />
                </Form.Item>
              </Col>
            </Row>
          </Form>
        </Card>
      </Spin>
    </PageContainer>
  )
}
