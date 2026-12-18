import { useEffect, useRef, useState } from 'react'
import {
  App as AntdApp, Button, Card, Col, Form, Input, InputNumber, Row,
  Select, Space, Spin, Switch, Transfer, Upload,
} from 'antd'
import { ArrowLeftOutlined, EyeOutlined, PictureOutlined, SaveOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api'
import ImageInput from '../components/ImageInput'

export default function ArticleEdit() {
  const { id } = useParams()
  const isEdit = Boolean(id)
  const navigate = useNavigate()
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm()
  const bodyInputRef = useRef()

  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [categories, setCategories] = useState([])
  const [tags, setTags] = useState([])
  const [topics, setTopics] = useState([])
  const [selectedTags, setSelectedTags] = useState([])
  const [previewHtml, setPreviewHtml] = useState('')
  const [previewing, setPreviewing] = useState(false)

  const doPreview = async (body) => {
    setPreviewing(true)
    try {
      const html = body ?? form.getFieldValue('body') ?? ''
      const res = await api.post('/admin/markdown/preview', { body: html })
      setPreviewHtml(res.html || '')
    } catch (e) {
      message.error(e.message || '预览失败')
    } finally {
      setPreviewing(false)
    }
  }

  useEffect(() => {
    let alive = true
    async function init() {
      setLoading(true)
      try {
        const [cats, tgs, tps] = await Promise.all([
          api.get('/admin/categories'),
          api.get('/admin/tags'),
          api.get('/admin/topics'),
        ])
        if (!alive) return
        const catList = cats || []
        const tagList = tgs || []
        const topicList = tps || []
        setCategories(catList)
        setTags(tagList)
        setTopics(topicList)

        if (isEdit) {
          const data = await api.get(`/admin/articles/${id}`)
          if (!alive) return
          form.setFieldsValue({
            title: data.title || '',
            slug: data.slug || '',
            summary: data.summary || '',
            body: data.body || '',
            img_link: data.img_link || '',
            is_top: !!data.is_top,
            is_publish: !!data.is_publish,
            category_id: data.category_id,
            topic_id: data.topic_id ?? undefined,
            topic_order: data.topic_order ?? undefined,
            topic_short_title: data.topic_short_title || '',
          })
          setSelectedTags((data.tag_ids || []).map(String))
          if (data.body) doPreview(data.body)
        } else {
          form.setFieldsValue({
            title: '',
            slug: '',
            summary: '',
            body: '',
            img_link: 'article/default/default.png',
            is_top: false,
            is_publish: true,
            category_id: catList[0]?.id,
            topic_id: undefined,
            topic_order: undefined,
            topic_short_title: '',
          })
          setSelectedTags([])
        }
      } catch (e) {
        if (alive) message.error(e.message || '加载失败')
      } finally {
        if (alive) setLoading(false)
      }
    }
    init()
    return () => { alive = false }
  }, [id])

  const handleSave = async (values) => {
    const payload = {
      title: (values.title || '').trim(),
      slug: (values.slug || '').trim(),
      summary: (values.summary || '').trim(),
      body: values.body || '',
      img_link: values.img_link || 'article/default/default.png',
      is_top: !!values.is_top,
      is_publish: !!values.is_publish,
      category_id: Number(values.category_id),
      topic_id: values.topic_id == null || values.topic_id === '' ? null : Number(values.topic_id),
      topic_order: values.topic_order == null || values.topic_order === '' ? null : Number(values.topic_order),
      topic_short_title: (values.topic_short_title || '').trim() || null,
      tag_ids: selectedTags.map(Number),
    }
    setSaving(true)
    try {
      if (isEdit) await api.put(`/admin/articles/${id}`, payload)
      else await api.post('/admin/articles', payload)
      message.success('保存成功')
      navigate('/articles')
    } catch (e) {
      message.error(e.message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  const customBodyUpload = async ({ file, onSuccess, onError }) => {
    try {
      const res = await api.upload(file)
      const ta = bodyInputRef.current?.resizableTextArea?.textArea
      const current = form.getFieldValue('body') || ''
      const pos = ta ? ta.selectionStart : current.length
      const snippet = `\n![image](${res.url})\n`
      form.setFieldValue('body', current.slice(0, pos) + snippet + current.slice(pos))
      onSuccess?.(res)
      message.success('图片已插入正文')
      if (ta) {
        setTimeout(() => {
          ta.focus()
          ta.selectionStart = ta.selectionEnd = pos + snippet.length
        }, 0)
      }
    } catch (e) {
      message.error(e.message || '上传失败')
      onError?.(e)
    }
  }

  const categoryOptions = categories.map((c) => ({ label: c.name, value: c.id }))
  const topicOptions = topics.map((t) => ({ label: `${t.subject_name} / ${t.name}`, value: t.id }))
  const tagDataSource = tags.map((t) => ({ key: String(t.id), title: t.name }))

  return (
    <PageContainer
      title={isEdit ? '编辑文章' : '写新文章'}
      onBack={() => navigate('/articles')}
      extra={[
        <Button key="back" icon={<ArrowLeftOutlined />} onClick={() => navigate('/articles')}>返回列表</Button>,
        <Button key="save" type="primary" icon={<SaveOutlined />} loading={saving} onClick={() => form.submit()}>
          保存文章
        </Button>,
      ]}
    >
      <Spin spinning={loading}>
        <Form form={form} layout="vertical" onFinish={handleSave} requiredMark>
          <Card>
            <Row gutter={16}>
              <Col span={24}>
                <Form.Item label="标题" name="title" rules={[{ required: true, message: '请输入文章标题' }]}>
                  <Input maxLength={150} showCount placeholder="文章标题" />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="Slug（URL 标识）" name="slug" extra="留空会根据标题自动生成，建议使用英文短横线格式">
                  <Input maxLength={80} placeholder="例如 go-sqlite-blog" />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="分类" name="category_id" rules={[{ required: true, message: '请选择分类' }]}>
                  <Select options={categoryOptions} placeholder="请选择分类" showSearch optionFilterProp="label" />
                </Form.Item>
              </Col>
              <Col span={24}>
                <Form.Item label="摘要（SEO description，建议 120 字内）" name="summary">
                  <Input.TextArea rows={2} maxLength={230} showCount placeholder="留空会根据正文自动生成" />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="封面图" name="img_link">
                  <ImageInput placeholder="图片地址或上传" />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item label="文章专题 / 主题" name="topic_id">
                  <Select allowClear placeholder="不属于专题" options={topicOptions} showSearch optionFilterProp="label" />
                </Form.Item>
                <Row gutter={12}>
                  <Col span={12}>
                    <Form.Item label="主题内排序（topic_order）" name="topic_order">
                      <InputNumber style={{ width: '100%' }} placeholder="默认 99" />
                    </Form.Item>
                  </Col>
                  <Col span={12}>
                    <Form.Item label="主题短标题" name="topic_short_title">
                      <Input maxLength={50} placeholder="专题目录中显示的短标题" />
                    </Form.Item>
                  </Col>
                </Row>
                <Space size={24}>
                  <Form.Item label="置顶" name="is_top" valuePropName="checked" style={{ marginBottom: 0 }}>
                    <Switch checkedChildren="是" unCheckedChildren="否" />
                  </Form.Item>
                  <Form.Item label="发布状态" name="is_publish" valuePropName="checked" style={{ marginBottom: 0 }}>
                    <Switch checkedChildren="是" unCheckedChildren="否" />
                  </Form.Item>
                </Space>
              </Col>
              <Col span={24}>
                <Form.Item label="标签">
                  <div className="transfer-wrap">
                    <Transfer
                      dataSource={tagDataSource}
                      targetKeys={selectedTags}
                      onChange={(keys) => setSelectedTags(keys)}
                      render={(item) => item.title}
                      titles={['未选标签', '已选标签']}
                      showSearch
                      locale={{ itemUnit: '项', itemsUnit: '项', searchPlaceholder: '搜索标签' }}
                      filterOption={(inputValue, item) => item.title.toLowerCase().includes(inputValue.toLowerCase())}
                      listStyle={{ width: 300, height: 240 }}
                    />
                  </div>
                </Form.Item>
              </Col>
            </Row>
          </Card>

          <Card
            style={{ marginTop: 16 }}
            title="正文（Markdown）"
            extra={(
              <Space>
                <Upload accept="image/*" showUploadList={false} customRequest={customBodyUpload}>
                  <Button icon={<PictureOutlined />}>插入图片</Button>
                </Upload>
                <Button icon={<EyeOutlined />} loading={previewing} onClick={() => doPreview()}>预览</Button>
              </Space>
            )}
          >
            <Row gutter={16}>
              <Col xs={24} lg={12}>
                <Form.Item name="body" rules={[{ required: true, message: '请输入正文内容' }]} style={{ marginBottom: 0 }}>
                  <Input.TextArea
                    ref={bodyInputRef}
                    rows={24}
                    placeholder="支持 Markdown 与博客扩展语法（::: primary 提示块、::: code-group 代码分组、icon:xxx、Mermaid 等）"
                    style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace', fontSize: 13 }}
                  />
                </Form.Item>
              </Col>
              <Col xs={24} lg={12}>
                <div
                  className="markdown-preview"
                  style={{
                    minHeight: 520, maxHeight: 610, overflow: 'auto', padding: 16,
                    border: '1px solid #f0f0f0', borderRadius: 8, background: '#fff',
                  }}
                  dangerouslySetInnerHTML={{
                    __html: previewHtml || '<div style="color:#94a3b8;font-size:13px">点击「预览」查看渲染效果</div>',
                  }}
                />
              </Col>
            </Row>
          </Card>
        </Form>
      </Spin>
    </PageContainer>
  )
}
