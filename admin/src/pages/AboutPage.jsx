import { useEffect, useRef, useState } from 'react'
import { App as AntdApp, Button, Card, Form, Spin } from 'antd'
import { EyeOutlined, SaveOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import MarkdownEditor from '../components/MarkdownEditor'
import MarkdownPreviewModal from '../components/MarkdownPreviewModal'

export default function AboutPage() {
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [inlinePreviewHtml, setInlinePreviewHtml] = useState('')
  const [previewOpen, setPreviewOpen] = useState(false)
  const [previewLoading, setPreviewLoading] = useState(false)
  const [previewHtml, setPreviewHtml] = useState('')
  const previewSeq = useRef(0)

  const renderMarkdown = async (body) => {
    const res = await api.post('/admin/markdown/preview', { body: body || '' })
    return res?.html || ''
  }

  useEffect(() => {
    api.get('/admin/about')
      .then((res) => {
        const body = res.body || ''
        form.setFieldsValue({ body })
        renderMarkdown(body)
          .then(setInlinePreviewHtml)
          .catch((e) => message.error(e.message || '预览加载失败'))
      })
      .catch((e) => message.error(e.message || '加载失败'))
      .finally(() => setLoading(false))
  }, [])

  const onFinish = async (values) => {
    setSaving(true)
    try {
      const body = values.body || ''
      await api.put('/admin/about', { body })
      message.success('保存成功')
      renderMarkdown(body)
        .then(setInlinePreviewHtml)
        .catch((e) => message.error(e.message || '预览刷新失败'))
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
    const body = form.getFieldValue('body') || ''
    setPreviewOpen(true)
    setPreviewHtml('')
    if (!body.trim()) {
      setPreviewLoading(false)
      setInlinePreviewHtml('')
      return
    }
    setPreviewLoading(true)
    try {
      const html = await renderMarkdown(body)
      if (seq !== previewSeq.current) return
      setPreviewHtml(html)
      setInlinePreviewHtml(html)
    } catch (e) {
      if (seq !== previewSeq.current) return
      message.error(e.message || '加载关于页面预览失败')
      setPreviewOpen(false)
    } finally {
      if (seq === previewSeq.current) setPreviewLoading(false)
    }
  }

  return (
    <PageContainer
      title="关于页面"
      extra={[
        <Button key="save" type="primary" icon={<SaveOutlined />} loading={saving} onClick={() => form.submit()}>保存</Button>,
      ]}
    >
      <Spin spinning={loading}>
        <Form form={form} layout="vertical" onFinish={onFinish}>
          <Card
            title="正文（Markdown）"
            extra={<Button icon={<EyeOutlined />} onClick={openPreview}>预览</Button>}
          >
            <MarkdownEditor previewHtml={inlinePreviewHtml} emptyPreview="暂无内容" />
          </Card>
        </Form>
      </Spin>

      <MarkdownPreviewModal
        open={previewOpen}
        title="关于页面预览"
        heading="关于页面正文（Markdown）"
        codeLabel="body"
        loading={previewLoading}
        loadingText="加载关于页面内容…"
        html={previewHtml}
        emptyText="暂无关于页面内容"
        onCancel={closePreview}
      />
    </PageContainer>
  )
}
