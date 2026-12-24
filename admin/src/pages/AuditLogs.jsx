import { useCallback, useEffect, useState } from 'react'
import dayjs from 'dayjs'
import {
  App as AntdApp, Button, Card, DatePicker, Input, InputNumber, Modal, Radio, Select, Space, Table, Tag,
} from 'antd'
import { DeleteOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import { formatDateTime } from '../utils'

const RESOURCE_META = {
  article: { label: '文章', color: 'geekblue' },
  category: { label: '分类', color: 'cyan' },
  tag: { label: '标签', color: 'lime' },
  subject: { label: '专题', color: 'gold' },
  topic: { label: '主题', color: 'volcano' },
  note: { label: '便签', color: 'orange' },
  friend_link: { label: '友链', color: 'green' },
  menu_link: { label: '个人外链', color: 'blue' },
  nav_category: { label: '导航分类', color: 'cyan' },
  nav_link: { label: '导航站点', color: 'geekblue' },
  evolution_work: { label: '模型进化史', color: 'purple' },
  article_prompt: { label: '写作提示词', color: 'blue' },
  feedback: { label: '问题反馈', color: 'orange' },
  about: { label: '关于页面', color: 'default' },
  site_config: { label: '站点配置', color: 'purple' },
  image_host: { label: '图床配置', color: 'magenta' },
  image: { label: '图片上传', color: 'cyan' },
  token: { label: '访问令牌', color: 'red' },
  auth: { label: '管理员密码', color: 'red' },
  audit: { label: '审计清理', color: 'purple' },
}

const ACTION_META = {
  create: { label: '创建', color: 'green' },
  update: { label: '更新', color: 'blue' },
  delete: { label: '删除', color: 'red' },
  rotate: { label: '轮换', color: 'gold' },
  revoke: { label: '吊销', color: 'volcano' },
  upload: { label: '上传', color: 'cyan' },
  change_password: { label: '修改密码', color: 'red' },
  cleanup: { label: '清理', color: 'purple' },
}

const resourceFilterOptions = Object.entries(RESOURCE_META).map(([value, m]) => ({ value, label: m.label }))
const actionFilterOptions = Object.entries(ACTION_META).map(([value, m]) => ({ value, label: m.label }))

function MetaTag({ meta, value }) {
  const m = meta[value] || { label: value || '-', color: 'default' }
  return <Tag color={m.color}>{m.label}</Tag>
}

function actorText(record) {
  const name = record.actor_username || '-'
  return `${name}（${record.actor_role || '-'}）`
}

function credentialText(record) {
  if (record.token_name) {
    return `${record.token_name}（${record.token_prefix || '-'}）`
  }
  if (record.actor_role === 'system') return '系统自动'
  return '后台会话'
}

export default function AuditLogs() {
  const { message, modal } = AntdApp.useApp()
  const [items, setItems] = useState([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize] = useState(10)
  const [loading, setLoading] = useState(false)
  const [keyword, setKeyword] = useState('')
  const [resourceType, setResourceType] = useState(undefined)
  const [action, setAction] = useState(undefined)
  const [range, setRange] = useState(null)

  const [cleanupOpen, setCleanupOpen] = useState(false)
  const [cleanupMode, setCleanupMode] = useState('days')
  const [cleanupDays, setCleanupDays] = useState(90)
  const [cleanupBefore, setCleanupBefore] = useState(null)
  const [preview, setPreview] = useState(null)
  const [previewLoading, setPreviewLoading] = useState(false)
  const [cleaning, setCleaning] = useState(false)

  const load = useCallback(async (targetPage) => {
    setLoading(true)
    try {
      const params = new URLSearchParams({
        page: String(targetPage || 1),
        page_size: String(pageSize),
      })
      if (keyword.trim()) params.set('q', keyword.trim())
      if (resourceType) params.set('resource_type', resourceType)
      if (action) params.set('action', action)
      if (range?.[0]) params.set('from', range[0].format('YYYY-MM-DD'))
      if (range?.[1]) params.set('to', range[1].format('YYYY-MM-DD'))
      const res = await api.get(`/admin/audit-logs?${params.toString()}`)
      setItems(Array.isArray(res?.items) ? res.items : [])
      setTotal(Number(res?.total || 0))
      setPage(Number(res?.page || targetPage || 1))
    } catch (e) {
      message.error(e.message || '加载审计日志失败')
    } finally {
      setLoading(false)
    }
  }, [keyword, resourceType, action, range, pageSize, message])

  useEffect(() => {
    const timer = setTimeout(() => { load(1) }, keyword ? 250 : 0)
    return () => clearTimeout(timer)
  }, [load, keyword])

  const refresh = () => load(page)

  const openCleanup = () => {
    setCleanupMode('days')
    setCleanupDays(90)
    setCleanupBefore(null)
    setPreview(null)
    setCleanupOpen(true)
  }

  const cleanupPayload = (dryRun) => {
    if (cleanupMode === 'days') {
      if (!Number.isFinite(Number(cleanupDays)) || Number(cleanupDays) < 1 || Number(cleanupDays) > 3650) {
        message.warning('保留天数需在 1-3650 之间')
        return null
      }
      return { keep_days: Number(cleanupDays), dry_run: dryRun }
    }
    if (!cleanupBefore) {
      message.warning('请选择截止日期')
      return null
    }
    return { before: cleanupBefore.format('YYYY-MM-DD'), dry_run: dryRun }
  }

  const previewCleanup = async () => {
    const payload = cleanupPayload(true)
    if (!payload) return
    setPreviewLoading(true)
    try {
      const res = await api.post('/admin/audit-logs/cleanup', payload)
      setPreview(res || null)
    } catch (e) {
      message.error(e.message || '预览清理数量失败')
    } finally {
      setPreviewLoading(false)
    }
  }

  const executeCleanup = () => {
    const payload = cleanupPayload(false)
    if (!payload) return
    if (!preview) return
    modal.confirm({
      title: `确认清理 ${preview.matched} 条审计日志？`,
      content: `将永久删除 ${preview.cutoff} 之前的审计日志，操作不可恢复，并会写入一条审计清理记录。`,
      okText: '确认清理',
      okButtonProps: { danger: true },
      onOk: async () => {
        setCleaning(true)
        try {
          const res = await api.post('/admin/audit-logs/cleanup', payload)
          const deleted = Number(res?.deleted || 0)
          message.success(deleted ? `已清理 ${deleted} 条审计日志` : '没有符合条件的审计日志')
          setCleanupOpen(false)
          setPreview(null)
          load(1)
        } catch (e) {
          message.error(e.message || '清理审计日志失败')
        } finally {
          setCleaning(false)
        }
      },
    })
  }

  const columns = [
    {
      title: '时间',
      dataIndex: 'created_at',
      width: 150,
      render: (v) => (v ? formatDateTime(v) : '-'),
    },
    {
      title: '资源类型',
      dataIndex: 'resource_type',
      width: 108,
      render: (v) => <MetaTag meta={RESOURCE_META} value={v} />,
    },
    {
      title: '资源 ID',
      dataIndex: 'resource_id',
      width: 80,
      render: (v, r) => (r.resource_type === 'audit' || !v ? '-' : `#${v}`),
    },
    {
      title: '动作',
      dataIndex: 'action',
      width: 76,
      render: (v) => <MetaTag meta={ACTION_META} value={v} />,
    },
    {
      title: '摘要',
      dataIndex: 'summary',
      width: 330,
      ellipsis: { showTitle: true },
    },
    {
      title: '操作者',
      key: 'actor',
      width: 150,
      ellipsis: true,
      render: (_, r) => actorText(r),
    },
    {
      title: '凭据',
      key: 'credential',
      width: 170,
      ellipsis: true,
      render: (_, r) => credentialText(r),
    },
  ]

  const rangePresets = [
    { label: '今天', value: [dayjs().startOf('day'), dayjs().endOf('day')] },
    { label: '最近3天', value: [dayjs().subtract(2, 'day').startOf('day'), dayjs().endOf('day')] },
    { label: '最近7天', value: [dayjs().subtract(6, 'day').startOf('day'), dayjs().endOf('day')] },
    { label: '最近30天', value: [dayjs().subtract(29, 'day').startOf('day'), dayjs().endOf('day')] },
  ]

  return (
    <PageContainer
      title="审计日志"
      subTitle="全站管理操作审计记录（文章、分类、标签、导航、站点配置、令牌等），默认自动保留 90 天并支持手动清理"
      extra={[
        <Button key="refresh" icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>,
        <Button key="cleanup" icon={<DeleteOutlined />} onClick={openCleanup}>清理日志</Button>,
      ]}
    >
      <Card styles={{ body: { padding: 0 } }}>
        <Table
          rowKey="id"
          loading={loading}
          columns={columns}
          dataSource={items}
          size="middle"
          scroll={{ x: 1064 }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: false,
            showTotal: (t, r) => `第 ${r[0]}-${r[1]} 条 / 共 ${t} 条`,
            onChange: (p) => { setPage(p); load(p) },
          }}
          locale={{ emptyText: '暂无审计日志' }}
          title={() => (
            <div className="data-table-toolbar audit-toolbar">
              <Space wrap>
                <Input
                  allowClear
                  prefix={<SearchOutlined />}
                  placeholder="搜索摘要、操作者或凭据名称…"
                  value={keyword}
                  onChange={(e) => setKeyword(e.target.value)}
                  style={{ width: 250 }}
                />
                <Select
                  allowClear
                  placeholder="全部资源类型"
                  value={resourceType}
                  onChange={setResourceType}
                  showSearch
                  optionFilterProp="label"
                  style={{ width: 170 }}
                  options={resourceFilterOptions}
                />
                <Select
                  allowClear
                  placeholder="全部动作"
                  value={action}
                  onChange={setAction}
                  style={{ width: 140 }}
                  options={actionFilterOptions}
                />
                <DatePicker.RangePicker
                  value={range}
                  onChange={(vals) => setRange(vals)}
                  format="YYYY-MM-DD"
                  presets={rangePresets}
                  placeholder={['开始日期', '结束日期']}
                  allowClear
                  style={{ width: 250 }}
                />
              </Space>
              <span className="table-count">共 {total} 条</span>
            </div>
          )}
        />
      </Card>

      <Modal
        open={cleanupOpen}
        title="清理审计日志"
        onCancel={() => setCleanupOpen(false)}
        width={560}
        destroyOnClose
        footer={[
          <Button key="cancel" onClick={() => setCleanupOpen(false)}>取消</Button>,
          <Button key="preview" loading={previewLoading} onClick={previewCleanup}>预览清理数量</Button>,
          <Button key="cleanup" danger loading={cleaning} disabled={!preview || Number(preview.matched) === 0} onClick={executeCleanup}>确认清理</Button>,
        ]}
      >
        <div className="audit-cleanup">
          <div className="audit-cleanup__row">
            <span className="audit-cleanup__label">清理方式</span>
            <Radio.Group
              value={cleanupMode}
              onChange={(e) => { setCleanupMode(e.target.value); setPreview(null) }}
            >
              <Radio value="days">按保留天数</Radio>
              <Radio value="before">按截止日期</Radio>
            </Radio.Group>
          </div>
          {cleanupMode === 'days' ? (
            <div className="audit-cleanup__row">
              <span className="audit-cleanup__label">保留最近</span>
              <Space>
                <InputNumber
                  min={1}
                  max={3650}
                  value={cleanupDays}
                  onChange={(v) => { setCleanupDays(v ?? 1); setPreview(null) }}
                  style={{ width: 120 }}
                />
                <span>天（清理该天数之前的日志，范围 1-3650）</span>
              </Space>
            </div>
          ) : (
            <div className="audit-cleanup__row">
              <span className="audit-cleanup__label">截止日期</span>
              <Space wrap>
                <DatePicker
                  value={cleanupBefore}
                  onChange={(v) => { setCleanupBefore(v); setPreview(null) }}
                  format="YYYY-MM-DD"
                  placeholder="选择日期"
                />
                <span>清理该日期 00:00:00 之前的日志</span>
              </Space>
            </div>
          )}
          <div className="audit-cleanup__hint">
            清理操作不可恢复，实际清理后会写入一条「审计清理」记录。站点配置「审计日志保留天数」默认 90 天，并每天自动执行清理。
          </div>
          {preview ? (
            <div className="audit-cleanup__preview">
              截止时间：{preview.cutoff}；匹配日志：<strong>{preview.matched}</strong> 条
            </div>
          ) : null}
        </div>
      </Modal>
    </PageContainer>
  )
}
