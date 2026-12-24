import { useCallback, useEffect, useRef, useState } from 'react'
import {
  App as AntdApp, Button, Card, Form, Input, InputNumber, Modal, Select, Space, Spin, Switch, Table, Tag,
} from 'antd'
import { DeleteOutlined, EditOutlined, EyeOutlined, PlusOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import { formatDateTime } from '../utils'

const SLUG_RE = /^[a-z0-9]+(?:-[a-z0-9]+)*$/

function statusLabel(enabled) {
  return enabled ? '启用' : '禁用'
}

export default function ArticlePrompts() {
  const { message, modal } = AntdApp.useApp()
  const [form] = Form.useForm()
  const [items, setItems] = useState([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize] = useState(10)
  const [loading, setLoading] = useState(false)
  const [keyword, setKeyword] = useState('')
  const [enabledFilter, setEnabledFilter] = useState(undefined)
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState(null)
  const [saving, setSaving] = useState(false)
  const [detailLoading, setDetailLoading] = useState(false)
  const [previewOpen, setPreviewOpen] = useState(false)
  const [previewLoading, setPreviewLoading] = useState(false)
  const [previewRecord, setPreviewRecord] = useState(null)
  const [previewHtml, setPreviewHtml] = useState('')
  const previewSeq = useRef(0)

  const load = useCallback(async (targetPage) => {
    setLoading(true)
    try {
      const params = new URLSearchParams({
        page: String(targetPage || 1),
        page_size: String(pageSize),
      })
      if (keyword.trim()) params.set('q', keyword.trim())
      if (enabledFilter !== undefined) params.set('is_enabled', String(enabledFilter))
      const res = await api.get(`/admin/article-prompts?${params.toString()}`)
      setItems(Array.isArray(res?.items) ? res.items : [])
      setTotal(Number(res?.total || 0))
      setPage(Number(res?.page || targetPage || 1))
    } catch (e) {
      message.error(e.message || '加载写作提示词失败')
    } finally {
      setLoading(false)
    }
  }, [keyword, enabledFilter, pageSize, message])

  useEffect(() => {
    const timer = setTimeout(() => { load(1) }, keyword ? 250 : 0)
    return () => clearTimeout(timer)
  }, [load, keyword])

  const refresh = () => load(page)

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ name: '', slug: '', description: '', content: '', is_enabled: true, sort_order: 99 })
    setOpen(true)
  }

  const openEdit = async (record) => {
    setEditing(record)
    form.resetFields()
    form.setFieldsValue({
      name: record.name || '',
      slug: record.slug || '',
      description: record.description || '',
      content: '',
      is_enabled: !!record.is_enabled,
      sort_order: record.sort_order ?? 99,
    })
    setOpen(true)
    setDetailLoading(true)
    try {
      const full = await api.get(`/admin/article-prompts/${record.id}`)
      if (full) {
        form.setFieldsValue({
          name: full.name || '',
          slug: full.slug || '',
          description: full.description || '',
          content: full.content || '',
          is_enabled: !!full.is_enabled,
          sort_order: full.sort_order ?? 99,
        })
      }
    } catch (e) {
      message.error(e.message || '加载提示词详情失败')
      setOpen(false)
    } finally {
      setDetailLoading(false)
    }
  }

  const closePreview = () => {
    previewSeq.current += 1
    setPreviewOpen(false)
    setPreviewLoading(false)
  }

  const openPreview = async (record) => {
    const seq = ++previewSeq.current
    setPreviewRecord(record)
    setPreviewHtml('')
    setPreviewLoading(true)
    setPreviewOpen(true)
    try {
      const full = await api.get(`/admin/article-prompts/${record.id}`)
      if (seq !== previewSeq.current || !full) return
      setPreviewRecord(full)
      const rendered = await api.post('/admin/markdown/preview', { body: full.content || '' })
      if (seq !== previewSeq.current) return
      setPreviewHtml(rendered?.html || '')
    } catch (e) {
      if (seq !== previewSeq.current) return
      message.error(e.message || '加载提示词预览失败')
      setPreviewOpen(false)
    } finally {
      if (seq === previewSeq.current) setPreviewLoading(false)
    }
  }

  const editFromPreview = () => {
    const target = previewRecord
    closePreview()
    if (target) openEdit(target)
  }

  const submit = async () => {
    let values
    try {
      values = await form.validateFields()
    } catch {
      return
    }
    const payload = {
      name: (values.name || '').trim(),
      slug: (values.slug || '').trim(),
      description: (values.description || '').trim(),
      content: values.content || '',
      is_enabled: !!values.is_enabled,
      sort_order: Number(values.sort_order ?? 99),
    }
    setSaving(true)
    try {
      if (editing) await api.put(`/admin/article-prompts/${editing.id}`, payload)
      else await api.post('/admin/article-prompts', payload)
      message.success(editing ? '写作提示词更新成功' : '写作提示词创建成功')
      setOpen(false)
      load(editing ? page : 1)
    } catch (e) {
      message.error(e.message || '保存写作提示词失败')
    } finally {
      setSaving(false)
    }
  }

  const toggleEnabled = async (record, checked) => {
    try {
      await api.put(`/admin/article-prompts/${record.id}`, { is_enabled: checked })
      message.success(checked ? '提示词已启用' : '提示词已禁用')
      load(page)
    } catch (e) {
      message.error(e.message || '更新启用状态失败')
    }
  }

  const remove = (record) => {
    modal.confirm({
      title: `删除写作提示词「${record.name}」？`,
      content: '删除后不可恢复，将写入删除审计记录；Agent 之后无法再按该 slug 读取。',
      okText: '删除',
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await api.del(`/admin/article-prompts/${record.id}`)
          message.success('写作提示词已删除')
          if (items.length === 1 && page > 1) load(page - 1)
          else load(page)
        } catch (e) {
          message.error(e.message || '删除失败')
        }
      },
    })
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    {
      title: '名称',
      dataIndex: 'name',
      width: 180,
      ellipsis: true,
      render: (v, record) => <a onClick={() => openEdit(record)}>{v}</a>,
    },
    {
      title: 'Slug',
      dataIndex: 'slug',
      width: 160,
      ellipsis: true,
      render: (v) => <code className="prompt-slug-code">{v}</code>,
    },
    {
      title: '描述',
      dataIndex: 'description',
      width: 220,
      ellipsis: { showTitle: true },
      render: (v) => v || <span className="feedback-muted">-</span>,
    },
    {
      title: '状态',
      dataIndex: 'is_enabled',
      width: 92,
      render: (v, record) => (
        <Space size={6}>
          <Switch size="small" checked={!!v} onChange={(checked) => toggleEnabled(record, checked)} />
          <span>{statusLabel(v)}</span>
        </Space>
      ),
    },
    { title: '排序', dataIndex: 'sort_order', width: 66 },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      width: 146,
      render: (v) => (v ? formatDateTime(v) : '-'),
    },
    {
      title: '操作',
      key: 'action',
      width: 166,
      fixed: 'right',
      render: (_, record) => (
        <Space size={12} className="prompt-row-actions" wrap={false}>
          <a onClick={() => openPreview(record)}><EyeOutlined /> 预览</a>
          <a className="feedback-danger-link" onClick={() => remove(record)}><DeleteOutlined /> 删除</a>
        </Space>
      ),
    },
  ]

  return (
    <PageContainer
      title="写作提示词"
      subTitle="维护文章创作提示词，Agent 通过 MCP 按 slug 精确读取并按内容创作"
      extra={[
        <Button key="refresh" icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>,
        <Button key="create" type="primary" icon={<PlusOutlined />} onClick={openCreate}>新建提示词</Button>,
      ]}
    >
      <Card styles={{ body: { padding: 0 } }}>
        <Table
          rowKey="id"
          loading={loading}
          columns={columns}
          dataSource={items}
          size="middle"
          scroll={{ x: 1090 }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: false,
            showTotal: (t, range) => `第 ${range[0]}-${range[1]} 条 / 共 ${t} 条`,
            onChange: (p) => { setPage(p); load(p) },
          }}
          locale={{ emptyText: '暂无写作提示词' }}
          title={() => (
            <div className="data-table-toolbar">
              <Space wrap>
                <Input
                  allowClear
                  prefix={<SearchOutlined />}
                  placeholder="搜索名称、slug 或描述…"
                  value={keyword}
                  onChange={(e) => setKeyword(e.target.value)}
                  style={{ width: 260 }}
                />
                <Select
                  allowClear
                  placeholder="全部状态"
                  value={enabledFilter}
                  onChange={setEnabledFilter}
                  style={{ width: 130 }}
                  options={[
                    { label: '启用', value: true },
                    { label: '禁用', value: false },
                  ]}
                />
              </Space>
              <span className="table-count">共 {total} 条</span>
            </div>
          )}
        />
      </Card>

      <Modal
        open={open}
        title={editing ? '编辑写作提示词' : '新建写作提示词'}
        onCancel={() => setOpen(false)}
        onOk={submit}
        confirmLoading={saving}
        okText="保存"
        width={760}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 12 }} disabled={detailLoading}>
          <div className="crud-form-grid">
            <Form.Item
              label="提示词名称"
              name="name"
              rules={[
                { required: true, whitespace: true, message: '请输入提示词名称' },
                { max: 80, message: '提示词名称不能超过 80 个字符' },
              ]}
            >
              <Input placeholder="例如：GitHub 周榜解读" />
            </Form.Item>
            <Form.Item
              label="Slug（Agent 精确读取标识）"
              name="slug"
              rules={[
                { required: true, whitespace: true, message: '请输入 slug' },
                { max: 120, message: 'slug 不能超过 120 个字符' },
                { pattern: SLUG_RE, message: 'slug 仅支持小写字母、数字和连字符，例如 github-weekly' },
              ]}
              extra="Agent 按该 slug 调用 get_article_prompt；请保持简短、稳定、全局唯一"
            >
              <Input placeholder="github-weekly" />
            </Form.Item>
          </div>
          <Form.Item
            label="用途说明"
            name="description"
            rules={[{ max: 500, message: '描述不能超过 500 个字符' }]}
            extra="说明这条提示词适合写什么文章、采集什么信息、输出什么结构"
          >
            <Input.TextArea rows={2} placeholder="例如：采集 GitHub 本周趋势榜并输出固定结构周榜解读" maxLength={500} showCount />
          </Form.Item>
          <Form.Item
            label="提示词正文"
            name="content"
            rules={[
              { required: true, whitespace: true, message: '请输入提示词正文' },
              { max: 100000, message: '提示词正文不能超过 100000 个字符' },
            ]}
            extra="完整自包含提示词：包含采集步骤、筛选规则、文章结构、输出模板与禁止事项"
          >
            <Input.TextArea
              rows={16}
              placeholder="填写完整创作提示词，例如：&#10;1. 收集指定时间范围内的数据…&#10;2. 按以下模板输出文章…"
              style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace', fontSize: 12.5 }}
            />
          </Form.Item>
          <div className="crud-form-grid">
            <Form.Item label="启用状态" name="is_enabled" valuePropName="checked">
              <Switch checkedChildren="启用" unCheckedChildren="禁用" />
            </Form.Item>
            <Form.Item label="排序值" name="sort_order" rules={[{ required: true, message: '请输入排序值' }]}>
              <InputNumber min={0} max={9999} style={{ width: '100%' }} />
            </Form.Item>
          </div>
        </Form>
      </Modal>

      <Modal
        open={previewOpen}
        title={previewRecord ? `写作提示词预览 #${previewRecord.id}` : '写作提示词预览'}
        onCancel={closePreview}
        width={860}
        destroyOnClose
        footer={[
          <Button key="close" onClick={closePreview}>关闭</Button>,
          <Button key="edit" icon={<EditOutlined />} onClick={editFromPreview}>编辑提示词</Button>,
        ]}
      >
        {previewRecord ? (
          <div className="prompt-preview">
            <div className="prompt-preview__head">
              <div className="prompt-preview__name-row">
                <span className="prompt-preview__name">{previewRecord.name || '-'}</span>
                <Tag color={previewRecord.is_enabled ? 'green' : 'default'}>
                  {previewRecord.is_enabled ? '启用' : '禁用'}
                </Tag>
              </div>
              <code className="prompt-slug-code">{previewRecord.slug || '-'}</code>
            </div>
            <div className="prompt-preview__desc">{previewRecord.description || '暂无用途说明'}</div>
            <div className="prompt-preview__meta">
              <div className="prompt-preview__meta-item">
                <span className="prompt-preview__meta-label">排序值</span>
                <span className="prompt-preview__meta-value">{previewRecord.sort_order ?? '-'}</span>
              </div>
              <div className="prompt-preview__meta-item">
                <span className="prompt-preview__meta-label">创建时间</span>
                <span className="prompt-preview__meta-value">{previewRecord.created_at ? formatDateTime(previewRecord.created_at) : '-'}</span>
              </div>
              <div className="prompt-preview__meta-item">
                <span className="prompt-preview__meta-label">更新时间</span>
                <span className="prompt-preview__meta-value">{previewRecord.updated_at ? formatDateTime(previewRecord.updated_at) : '-'}</span>
              </div>
            </div>
            <div className="prompt-preview__section-title">提示词正文</div>
            {previewLoading ? (
              <div className="prompt-preview__loading"><Spin tip="加载提示词内容…" /></div>
            ) : previewHtml ? (
              <div className="markdown-preview prompt-preview__content" dangerouslySetInnerHTML={{ __html: previewHtml }} />
            ) : (
              <div className="markdown-preview prompt-preview__content">
                <div className="markdown-preview__empty">暂无提示词正文</div>
              </div>
            )}
          </div>
        ) : null}
      </Modal>
    </PageContainer>
  )
}
