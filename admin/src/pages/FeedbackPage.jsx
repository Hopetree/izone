import { useCallback, useEffect, useState } from 'react'
import {
  App as AntdApp, Button, Card, Descriptions, Input, Modal, Select, Space, Table, Tag, Tooltip,
} from 'antd'
import { DeleteOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import { formatDateTime } from '../utils'

const CATEGORY_META = {
  description_mismatch: { label: '描述不符', color: 'geekblue' },
  param_ambiguity: { label: '参数歧义', color: 'purple' },
  error_unclear: { label: '错误信息不清', color: 'gold' },
  capability_missing: { label: '能力缺失', color: 'cyan' },
  runtime_error: { label: '运行时报错', color: 'red' },
  other: { label: '其他', color: 'default' },
}

const PRIORITY_META = {
  low: { label: '低', color: 'default' },
  medium: { label: '中', color: 'orange' },
  high: { label: '高', color: 'red' },
}

const STATUS_META = {
  open: { label: '待处理', color: 'orange' },
  in_progress: { label: '处理中', color: 'blue' },
  resolved: { label: '已解决', color: 'green' },
  ignored: { label: '已忽略', color: 'default' },
}

const categoryOptions = Object.entries(CATEGORY_META).map(([value, meta]) => ({ value, label: meta.label }))
const priorityOptions = Object.entries(PRIORITY_META).map(([value, meta]) => ({ value, label: meta.label }))
const statusOptions = Object.entries(STATUS_META).map(([value, meta]) => ({ value, label: meta.label }))

function MetaTag({ meta, value }) {
  const m = meta[value] || { label: value || '-', color: 'default' }
  return <Tag color={m.color}>{m.label}</Tag>
}

function DetailBlock({ title, children }) {
  if (!children) return null
  return (
    <div className="feedback-detail-block">
      <div className="feedback-detail-block__title">{title}</div>
      <div className="feedback-detail-block__body">{children}</div>
    </div>
  )
}

export default function FeedbackPage() {
  const { message, modal } = AntdApp.useApp()
  const [items, setItems] = useState([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize] = useState(10)
  const [loading, setLoading] = useState(false)
  const [keyword, setKeyword] = useState('')
  const [categoryFilter, setCategoryFilter] = useState(undefined)
  const [priorityFilter, setPriorityFilter] = useState(undefined)
  const [statusFilter, setStatusFilter] = useState(undefined)
  const [selectedRowKeys, setSelectedRowKeys] = useState([])
  const [detailOpen, setDetailOpen] = useState(false)
  const [detailLoading, setDetailLoading] = useState(false)
  const [detail, setDetail] = useState(null)
  const [statusDraft, setStatusDraft] = useState('open')
  const [noteDraft, setNoteDraft] = useState('')
  const [saving, setSaving] = useState(false)

  const load = useCallback(async (targetPage) => {
    setLoading(true)
    try {
      const params = new URLSearchParams({
        page: String(targetPage || 1),
        page_size: String(pageSize),
      })
      if (keyword.trim()) params.set('q', keyword.trim())
      if (categoryFilter) params.set('category', categoryFilter)
      if (priorityFilter) params.set('priority', priorityFilter)
      if (statusFilter) params.set('status', statusFilter)
      const res = await api.get(`/admin/feedback?${params.toString()}`)
      setItems(Array.isArray(res?.items) ? res.items : [])
      setTotal(Number(res?.total || 0))
      setPage(Number(res?.page || targetPage || 1))
    } catch (e) {
      message.error(e.message || '加载问题反馈失败')
    } finally {
      setLoading(false)
    }
  }, [keyword, categoryFilter, priorityFilter, statusFilter, pageSize, message])

  useEffect(() => {
    const timer = setTimeout(() => {
      setSelectedRowKeys([])
      load(1)
    }, keyword ? 250 : 0)
    return () => clearTimeout(timer)
  }, [load, keyword])

  const refresh = () => {
    setSelectedRowKeys([])
    load(page)
  }

  const openDetail = async (record) => {
    setDetail(record)
    setStatusDraft(record.status || 'open')
    setNoteDraft(record.resolution_note || '')
    setDetailOpen(true)
    setDetailLoading(true)
    try {
      const res = await api.get(`/admin/feedback/${record.id}`)
      if (res) {
        setDetail(res)
        setStatusDraft(res.status || 'open')
        setNoteDraft(res.resolution_note || '')
      }
    } catch (e) {
      message.error(e.message || '加载反馈详情失败')
    } finally {
      setDetailLoading(false)
    }
  }

  const saveDetail = async () => {
    if (!detail) return
    setSaving(true)
    try {
      const res = await api.put(`/admin/feedback/${detail.id}`, {
        status: statusDraft,
        resolution_note: noteDraft,
      })
      if (res) {
        setDetail(res)
        setStatusDraft(res.status || 'open')
        setNoteDraft(res.resolution_note || '')
      }
      message.success('问题反馈处理状态已更新')
      setDetailOpen(false)
      load(page)
    } catch (e) {
      message.error(e.message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  const removeOne = (record) => {
    modal.confirm({
      title: `删除问题反馈 #${record.id}？`,
      content: '删除后不可恢复，并将为本次删除写入审计记录。',
      okText: '删除',
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await api.del(`/admin/feedback/${record.id}`)
          message.success('问题反馈已删除')
          setSelectedRowKeys((keys) => keys.filter((k) => k !== record.id))
          if (detail?.id === record.id) setDetailOpen(false)
          if (items.length === 1 && page > 1) load(page - 1)
          else load(page)
        } catch (e) {
          message.error(e.message || '删除失败')
        }
      },
    })
  }

  const batchRemove = () => {
    if (!selectedRowKeys.length) return
    const count = selectedRowKeys.length
    modal.confirm({
      title: `批量删除选中的 ${count} 条问题反馈？`,
      content: '删除后不可恢复；服务端会先去重并限制单次最多删除 100 条，并为每条被删反馈写入删除审计记录。',
      okText: '批量删除',
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          const res = await api.post('/admin/feedback/batch-delete', { ids: selectedRowKeys })
          const deleted = Number(res?.deleted || 0)
          const missing = Array.isArray(res?.missing_ids) ? res.missing_ids.length : 0
          message.success(missing ? `已删除 ${deleted} 条，另有 ${missing} 条不存在` : `已删除 ${deleted} 条问题反馈`)
          setSelectedRowKeys([])
          if (items.length <= deleted && page > 1) load(page - 1)
          else load(page)
        } catch (e) {
          message.error(e.message || '批量删除失败')
        }
      },
    })
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 60,
    },
    {
      title: '标题',
      dataIndex: 'title',
      width: 170,
      ellipsis: true,
      render: (v, record) => <a onClick={() => openDetail(record)}>{v}</a>,
    },
    {
      title: '分类',
      dataIndex: 'category',
      width: 104,
      render: (v) => <MetaTag meta={CATEGORY_META} value={v} />,
    },
    {
      title: '优先级',
      dataIndex: 'priority',
      width: 78,
      render: (v) => <MetaTag meta={PRIORITY_META} value={v} />,
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 88,
      render: (v) => <MetaTag meta={STATUS_META} value={v} />,
    },
    {
      title: '涉及工具',
      dataIndex: 'tool_name',
      width: 124,
      ellipsis: { showTitle: true },
      render: (v) => v || <span className="feedback-muted">-</span>,
    },
    {
      title: '提交凭据',
      key: 'credential',
      width: 134,
      ellipsis: true,
      render: (_, r) => {
        const label = r.token_name ? `${r.token_name}（${r.token_role || r.submitter_role || '-'}）` : r.submitter_username
        return label ? <Tooltip title={label}>{label}</Tooltip> : <span className="feedback-muted">-</span>
      },
    },
    {
      title: '提交时间',
      dataIndex: 'created_at',
      width: 148,
      render: (v) => (v ? formatDateTime(v) : '-'),
    },
    {
      title: '操作',
      key: 'action',
      width: 146,
      fixed: 'right',
      render: (_, record) => (
        <Space size={10} className="feedback-row-actions" wrap={false}>
          <a onClick={() => openDetail(record)}>查看/处理</a>
          <a className="feedback-danger-link" onClick={() => removeOne(record)}>删除</a>
        </Space>
      ),
    },
  ]

  return (
    <PageContainer
      title="问题反馈"
      subTitle="Agent 通过 MCP 提交的问题反馈、处理状态与提交上下文"
      extra={[
        <Button key="refresh" icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>,
        <Button key="batch" danger icon={<DeleteOutlined />} disabled={!selectedRowKeys.length} onClick={batchRemove}>
          批量删除{selectedRowKeys.length ? `（${selectedRowKeys.length}）` : ''}
        </Button>,
      ]}
    >
      <Card styles={{ body: { padding: 0 } }}>
        <Table
          rowKey="id"
          loading={loading}
          columns={columns}
          dataSource={items}
          size="middle"
          scroll={{ x: 1084 }}
          rowSelection={{
            selectedRowKeys,
            onChange: (keys) => setSelectedRowKeys(keys),
          }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: false,
            showTotal: (t, range) => `第 ${range[0]}-${range[1]} 条 / 共 ${t} 条`,
            onChange: (p) => {
              setSelectedRowKeys([])
              setPage(p)
              load(p)
            },
          }}
          locale={{ emptyText: '暂无问题反馈' }}
          title={() => (
            <div className="data-table-toolbar feedback-toolbar">
              <Space wrap>
                <Input
                  allowClear
                  prefix={<SearchOutlined />}
                  placeholder="搜索标题、详情、建议或工具名…"
                  value={keyword}
                  onChange={(e) => setKeyword(e.target.value)}
                  style={{ width: 260 }}
                />
                <Select
                  allowClear
                  placeholder="全部分类"
                  value={categoryFilter}
                  onChange={setCategoryFilter}
                  style={{ width: 142 }}
                  options={categoryOptions}
                />
                <Select
                  allowClear
                  placeholder="全部优先级"
                  value={priorityFilter}
                  onChange={setPriorityFilter}
                  style={{ width: 124 }}
                  options={priorityOptions}
                />
                <Select
                  allowClear
                  placeholder="全部状态"
                  value={statusFilter}
                  onChange={setStatusFilter}
                  style={{ width: 124 }}
                  options={statusOptions}
                />
              </Space>
              <span className="table-count">共 {total} 条</span>
            </div>
          )}
        />
      </Card>

      <Modal
        open={detailOpen}
        title={detail ? `问题反馈 #${detail.id}` : '问题反馈详情'}
        onCancel={() => setDetailOpen(false)}
        width={760}
        destroyOnClose
        footer={[
          <Button key="cancel" onClick={() => setDetailOpen(false)}>关闭</Button>,
          <Button key="save" type="primary" loading={saving} disabled={detailLoading} onClick={saveDetail}>保存处理状态</Button>,
        ]}
      >
        {detail ? (
          <div className="feedback-detail">
            <Descriptions size="small" column={{ xs: 1, sm: 2 }} bordered items={[
              { key: 'title', label: '标题', children: detail.title, span: 2 },
              { key: 'category', label: '分类', children: <MetaTag meta={CATEGORY_META} value={detail.category} /> },
              { key: 'priority', label: '优先级', children: <MetaTag meta={PRIORITY_META} value={detail.priority} /> },
              { key: 'tool', label: '涉及工具', children: detail.tool_name || '-' },
              { key: 'status', label: '当前状态', children: <MetaTag meta={STATUS_META} value={detail.status} /> },
              { key: 'created', label: '创建时间', children: detail.created_at || '-' },
              { key: 'updated', label: '更新时间', children: detail.updated_at || '-' },
            ]} />

            <DetailBlock title="问题详情">{detail.detail}</DetailBlock>
            <DetailBlock title="改进建议">{detail.suggestion}</DetailBlock>
            <DetailBlock title="处理备注">{detail.resolution_note}</DetailBlock>

            <div className="feedback-detail-edit">
              <div className="feedback-detail-block__title">处理反馈</div>
              <div className="feedback-detail-edit__row">
                <label className="feedback-detail-edit__status">
                  <span>状态</span>
                  <Select value={statusDraft} onChange={setStatusDraft} options={statusOptions} style={{ width: 160 }} />
                </label>
                <label className="feedback-detail-edit__note">
                  <span>处理备注</span>
                  <Input.TextArea
                    rows={4}
                    value={noteDraft}
                    onChange={(e) => setNoteDraft(e.target.value)}
                    placeholder="填写处理结果、修复说明或后续建议"
                    maxLength={2000}
                    showCount
                  />
                </label>
              </div>
            </div>

            <div className="feedback-context">
              <div className="feedback-detail-block__title">提交上下文（仅管理端可见）</div>
              <div className="feedback-context__grid">
                <div className="feedback-context__item feedback-context__item--wide">
                  <span className="feedback-context__label">提交用户</span>
                  <span className="feedback-context__value">
                    <span className="feedback-context__main">{detail.submitter_username || '-'}</span>
                    <span className="feedback-context__meta">角色：{detail.submitter_role || '-'}</span>
                  </span>
                </div>
                <div className="feedback-context__item feedback-context__item--wide">
                  <span className="feedback-context__label">访问令牌</span>
                  <span className="feedback-context__value">
                    <span className="feedback-context__main">{detail.token_name || '-'}</span>
                    {detail.token_name ? (
                      <span className="feedback-context__meta">
                        前缀 <span className="feedback-context__code">{detail.token_prefix || '-'}</span>
                        {' · '}角色 {detail.token_role || '-'}
                        {' · '}ID {detail.token_id || '-'}
                      </span>
                    ) : null}
                  </span>
                </div>
                <div className="feedback-context__item">
                  <span className="feedback-context__label">客户端</span>
                  <span className="feedback-context__value">{[detail.client_name, detail.client_version].filter(Boolean).join(' / ') || '-'}</span>
                </div>
                <div className="feedback-context__item">
                  <span className="feedback-context__label">IP</span>
                  <span className="feedback-context__value">{detail.client_ip || '-'}</span>
                </div>
                <div className="feedback-context__item">
                  <span className="feedback-context__label">平台版本</span>
                  <span className="feedback-context__value">{detail.platform_version || '-'}</span>
                </div>
                <div className="feedback-context__item">
                  <span className="feedback-context__label">幂等键</span>
                  <span className="feedback-context__value">{detail.idempotency_key || '-'}</span>
                </div>
                <div className="feedback-context__item feedback-context__item--wide">
                  <span className="feedback-context__label">User-Agent</span>
                  <span className="feedback-context__value feedback-context__value--break">{detail.client_user_agent || '-'}</span>
                </div>
              </div>
            </div>
          </div>
        ) : null}
      </Modal>
    </PageContainer>
  )
}
