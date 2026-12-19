import { useEffect, useState } from 'react'
import { App as AntdApp, Button, Card, Form, Spin } from 'antd'
import { EyeOutlined, SaveOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import MarkdownEditor from '../components/MarkdownEditor'

export default function AboutPage() {
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [previewing, setPreviewing] = useState(false)
  const [previewHtml, setPreviewHtml] = useState('')

  const doPreview = async (body) => {
    setPreviewing(true)
    try {
      const res = await api.post('/admin/markdown/preview', { body: body ?? form.getFieldValue('body') ?? '' })
      setPreviewHtml(res.html || '')
    } catch (e) {
      message.error(e.message || '预览失败')
    } finally {
      setPreviewing(false)
    }
  }

  useEffect(() => {
    api.get('/admin/about')
      .then((res) => {
        form.setFieldsValue({ body: res.body || '' })
        doPreview(res.body || '')
      })
      .catch((e) => message.error(e.message || '加载失败'))
      .finally(() => setLoading(false))
  }, [])

  const onFinish = async (values) => {
    setSaving(true)
    try {
      await api.put('/admin/about', { body: values.body || '' })
      message.success('保存成功')
      doPreview(values.body || '')
    } catch (e) {
      message.error(e.message || '保存失败')
    } finally {
      setSaving(false)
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
            extra={<Button icon={<EyeOutlined />} loading={previewing} onClick={() => doPreview()}>预览</Button>}
          >
            <MarkdownEditor previewHtml={previewHtml} emptyPreview="暂无内容" />
          </Card>
        </Form>
      </Spin>
    </PageContainer>
  )
}
