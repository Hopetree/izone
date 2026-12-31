import { useEffect, useRef, useState } from 'react'
import { App as AntdApp, Button, Card, Col, Form, Input, InputNumber, Modal, Row, Select, Spin } from 'antd'
import { EyeOutlined, SaveOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import { sanitizePreviewHtml } from '../utils'

export default function SiteConfig() {
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm()
  const [model, setModel] = useState({})
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [previewOpen, setPreviewOpen] = useState(false)
  const [previewLoading, setPreviewLoading] = useState(false)
  const [previewHtml, setPreviewHtml] = useState('')
  const previewSeq = useRef(0)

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

  const closePreview = () => {
    previewSeq.current += 1
    setPreviewOpen(false)
    setPreviewLoading(false)
  }

  const openPreview = async () => {
    const seq = ++previewSeq.current
    const body = form.getFieldValue('site_article_guidelines') || ''
    setPreviewOpen(true)
    setPreviewHtml('')
    if (!body.trim()) {
      setPreviewLoading(false)
      return
    }
    setPreviewLoading(true)
    try {
      const rendered = await api.post('/admin/markdown/preview', { body })
      if (seq !== previewSeq.current) return
      setPreviewHtml(sanitizePreviewHtml(rendered?.html || ''))
    } catch (e) {
      if (seq !== previewSeq.current) return
      message.error(e.message || '加载文章写作规范预览失败')
      setPreviewOpen(false)
    } finally {
      if (seq === previewSeq.current) setPreviewLoading(false)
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
                <Form.Item label="站点名称" name="site_logo_name">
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
                <Form.Item label="网站关键词" name="site_keywords">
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
                <Form.Item label="站点协议" name="site_http_type">
                  <Select
                    options={[
                      { label: 'http', value: 'http' },
                      { label: 'https', value: 'https' },
                    ]}
                  />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item
                  label="审计日志保留天数"
                  name="audit_log_retention_days"
                  extra="默认 90 天；设为 0 表示关闭自动清理（仍可在「审计日志」页手动清理），范围 0-3650"
                >
                  <InputNumber min={0} max={3650} precision={0} style={{ width: 200 }} />
                </Form.Item>
              </Col>
              <Col span={24}>
                <div className="site-config-guidelines-field">
                  <Form.Item
                    label="文章写作规范（Agent Prompt）"
                    name="site_article_guidelines"
                    extra="供 Agent / 自动化工具创建或更新文章前读取的默认参考规范；仅在用户未明确提出要求时生效，用户明确要求优先。该字段会通过公开接口返回，请勿填写密钥或内部敏感信息。"
                  >
                    <Input.TextArea
                      rows={16}
                      placeholder="例如：文章结构、标题约定、Markdown 扩展语法、封面与元数据规范等"
                      style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace' }}
                    />
                  </Form.Item>
                  <Button
                    className="site-config-guidelines-preview"
                    size="small"
                    icon={<EyeOutlined />}
                    onClick={openPreview}
                  >
                    预览
                  </Button>
                </div>
              </Col>
            </Row>
          </Form>
        </Card>
      </Spin>

      <Modal
        open={previewOpen}
        title="文章写作规范预览"
        onCancel={closePreview}
        width={860}
        destroyOnClose
        footer={[
          <Button key="close" onClick={closePreview}>关闭</Button>,
        ]}
      >
        <div className="prompt-preview">
          <div className="prompt-preview__head">
            <span className="prompt-preview__name">文章写作规范（Agent Prompt）</span>
            <code className="prompt-slug-code">site_article_guidelines</code>
          </div>
          {previewLoading ? (
            <div className="prompt-preview__loading"><Spin tip="加载写作规范内容…" /></div>
          ) : previewHtml ? (
            <div className="markdown-preview prompt-preview__content" dangerouslySetInnerHTML={{ __html: previewHtml }} />
          ) : (
            <div className="markdown-preview prompt-preview__content">
              <div className="markdown-preview__empty">暂无可预览内容</div>
            </div>
          )}
        </div>
      </Modal>
    </PageContainer>
  )
}
