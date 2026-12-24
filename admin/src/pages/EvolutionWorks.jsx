import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  App as AntdApp, Button, DatePicker, Form, Input, Modal, Popconfirm, Select, Space, Switch, Table, Tooltip, Upload,
} from 'antd'
import { ExperimentOutlined, PlusOutlined, ReloadOutlined, SearchOutlined, UploadOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import dayjs from 'dayjs'
import { api } from '../api'
import ImageInput from '../components/ImageInput'
import ResourceThumb from '../components/ResourceThumb'

const TITLE_LIMIT = 10
const SLUG_PATTERN = /^[a-z0-9][a-z0-9._-]*$/
const DESC_LIMIT = 80
const EVENT_TITLE_LIMIT = 20
const MAX_HTML_BYTES = 5 * 1024 * 1024

function textUnits(value) {
  let units = 0
  for (const ch of String(value || '')) {
    units += ch.codePointAt(0) <= 127 ? 0.5 : 1
  }
  return units
}

function fmtUnits(n) {
  return Number.isInteger(n) ? String(n) : n.toFixed(1)
}

function limitValidator(limit, label) {
  return (_, value) => {
    if (!value || !String(value).trim()) return Promise.reject(new Error(`请输入${label}`))
    if (textUnits(value) > limit + 1e-9) {
      return Promise.reject(new Error(`${label}不能超过 ${limit} 个中文长度（英文字母按 0.5 计）`))
    }
    return Promise.resolve()
  }
}

function Counter({ value, max }) {
  const units = textUnits(value)
  const over = units > max + 1e-9
  return <span className={`field-counter ${over ? 'is-over' : ''}`}>{fmtUnits(units)} / {max}（英文字母按 0.5 计）</span>
}

export default function EvolutionWorks() {
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm()
  const [works, setWorks] = useState([])
  const [loading, setLoading] = useState(false)
  const [keyword, setKeyword] = useState('')
  const [platformFilter, setPlatformFilter] = useState(undefined)
  const [modelFilter, setModelFilter] = useState(undefined)
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState(null)
  const [saving, setSaving] = useState(false)
  const [artifactFile, setArtifactFile] = useState(null)
  const [fileList, setFileList] = useState([])
  const [evolutionEnabled, setEvolutionEnabled] = useState(true)
  const [savingEnabled, setSavingEnabled] = useState(false)

  const titleVal = Form.useWatch('title', form)
  const descVal = Form.useWatch('description', form)
  const eventTitleVal = Form.useWatch('event_title', form)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await api.get('/admin/evolution-works')
      setWorks(Array.isArray(res?.items) ? res.items : [])
    } catch (e) {
      message.error(e.message || '加载模型进化史作品失败')
    } finally {
      setLoading(false)
    }
  }, [message])

  const loadSiteConfig = useCallback(async () => {
    try {
      const config = await api.get('/admin/site-config')
      setEvolutionEnabled(config?.site_evolution_enabled !== false)
    } catch (e) {
      message.error(e.message || '加载模型进化史开关失败')
    }
  }, [message])

  const toggleEnabled = async (checked) => {
    setSavingEnabled(true)
    try {
      await api.put('/admin/site-config', { site_evolution_enabled: checked })
      setEvolutionEnabled(checked)
      message.success(checked ? '已启用模型进化史' : '已关闭模型进化史')
    } catch (e) {
      message.error(e.message || '保存模型进化史开关失败')
    } finally {
      setSavingEnabled(false)
    }
  }

  useEffect(() => { load(); loadSiteConfig() }, [load, loadSiteConfig])

  const platforms = useMemo(() => [...new Set(works.map((w) => w.platform).filter(Boolean))].sort(), [works])
  const models = useMemo(() => [...new Set(works.map((w) => w.model).filter(Boolean))].sort(), [works])

  const filtered = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    return works.filter((w) => {
      if (platformFilter && w.platform !== platformFilter) return false
      if (modelFilter && w.model !== modelFilter) return false
      if (!kw) return true
      return [w.title, w.platform, w.model, w.description, w.event_title].some((v) => String(v || '').toLowerCase().includes(kw))
    })
  }, [works, keyword, platformFilter, modelFilter])

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ work_date: dayjs(), event_date: null, cover_image: '', slug: '' })
    setArtifactFile(null)
    setFileList([])
    setOpen(true)
  }

  const openEdit = (record) => {
    setEditing(record)
    form.setFieldsValue({
      title: record.title,
      work_date: record.work_date ? dayjs(record.work_date) : null,
      platform: record.platform,
      model: record.model,
      description: record.description,
      slug: record.slug || '',
      cover_image: record.cover_image || '',
      event_title: record.event_title || '',
      event_date: record.event_date ? dayjs(record.event_date) : null,
    })
    setArtifactFile(null)
    setFileList([])
    setOpen(true)
  }

  const beforeUpload = (file) => {
    const name = (file.name || '').toLowerCase()
    if (!name.endsWith('.html') && !name.endsWith('.htm')) {
      message.error('作品文件仅支持 .html 或 .htm')
      return Upload.LIST_IGNORE
    }
    if (file.size > MAX_HTML_BYTES) {
      message.error('作品 HTML 文件不能超过 5MB')
      return Upload.LIST_IGNORE
    }
    setArtifactFile(file)
    setFileList([{ uid: file.uid, name: file.name, status: 'done' }])
    if (!editing && !String(form.getFieldValue('slug') || '').trim()) {
      const derived = name.replace(/\.(html?|htm)$/i, '').toLowerCase().replace(/[^a-z0-9._-]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 120)
      if (derived) form.setFieldsValue({ slug: derived })
    }
    return false
  }

  const submit = async () => {
    let values
    try {
      values = await form.validateFields()
    } catch {
      return
    }
    if (values.event_title && !values.event_date) {
      message.warning('请填写事件日期，或清空事件标题')
      return
    }
    if (!values.event_title && values.event_date) {
      message.warning('请填写事件标题，或清空事件日期')
      return
    }
    if (!editing && !artifactFile) {
      message.warning('请上传作品 HTML 文件')
      return
    }
    const fd = new FormData()
    fd.append('slug', (values.slug || '').trim())
    fd.append('title', (values.title || '').trim())
    fd.append('work_date', values.work_date ? values.work_date.format('YYYY-MM-DD') : '')
    fd.append('platform', (values.platform || '').trim())
    fd.append('model', (values.model || '').trim())
    fd.append('description', (values.description || '').trim())
    fd.append('cover_image', (values.cover_image || '').trim())
    fd.append('event_title', (values.event_title || '').trim())
    fd.append('event_date', values.event_date ? values.event_date.format('YYYY-MM-DD') : '')
    if (artifactFile) fd.append('file', artifactFile, artifactFile.name)
    setSaving(true)
    try {
      if (editing) await api.putForm(`/admin/evolution-works/${editing.id}`, fd)
      else await api.postForm('/admin/evolution-works', fd)
      message.success(editing ? '作品更新成功' : '作品创建成功')
      setOpen(false)
      load()
    } catch (e) {
      message.error(e.message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  const remove = async (record) => {
    try {
      await api.del(`/admin/evolution-works/${record.id}`)
      message.success('作品已删除')
      load()
    } catch (e) {
      message.error(e.message || '删除失败')
    }
  }

  const columns = [
    {
      title: '封面',
      dataIndex: 'cover_image',
      width: 104,
      render: (_, r) => (
        <ResourceThumb
          src={r.cover_image}
          alt={`${r.title} 封面`}
          width={88}
          height={55}
          fit="contain"
          radius={8}
          className="evo-cover-thumb"
          icon={<ExperimentOutlined />}
        />
      ),
    },
    { title: '标题', dataIndex: 'title', width: 150, ellipsis: true },
    { title: '作品日期', dataIndex: 'work_date', width: 105 },
    { title: '输出平台', dataIndex: 'platform', width: 115, ellipsis: true },
    { title: '输出模型', dataIndex: 'model', width: 175, ellipsis: true },
    {
      title: '作品说明',
      dataIndex: 'description',
      width: 230,
      ellipsis: { showTitle: true },
    },
    {
      title: '事件',
      key: 'event',
      width: 190,
      render: (_, r) => (r.event_title ? `${r.event_title}${r.event_date ? ` · ${r.event_date}` : ''}` : '-'),
      ellipsis: true,
    },
    { title: '文件', dataIndex: 'artifact_filename', width: 170, ellipsis: true },
    {
      title: '操作',
      key: 'action',
      width: 170,
      fixed: 'right',
      render: (_, record) => (
        <Space size={8}>
          <a href={`/evolution/${encodeURIComponent(record.slug)}/`} target="_blank" rel="noopener noreferrer">打开</a>
          <a onClick={() => openEdit(record)}>编辑</a>
          <Popconfirm title={`确定删除《${record.title}》吗？`} onConfirm={() => remove(record)}>
            <a style={{ color: '#ff4d4f' }}>删除</a>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <PageContainer
      title="模型进化史"
      subTitle="管理模型进化史作品，作品以单文件 HTML 上传存储到数据库"
      extra={[
        <Tooltip key="evolution-toggle" title="关闭后前台菜单不显示「模型进化史」，/evolution/ 页面显示「当前页面未开放」；不影响作品数据接口与后台管理">
          <span className="evolution-admin-toggle">
            <span>启用模型进化史</span>
            <Switch
              size="small"
              checked={evolutionEnabled}
              loading={savingEnabled}
              onChange={toggleEnabled}
              checkedChildren="启用"
              unCheckedChildren="关闭"
            />
          </span>
        </Tooltip>,
        <Button key="reload" icon={<ReloadOutlined />} onClick={load}>刷新</Button>,
        <Button key="create" type="primary" icon={<PlusOutlined />} onClick={openCreate}>新增作品</Button>,
      ]}
    >
      <Table
        rowKey="id"
        loading={loading}
        columns={columns}
        dataSource={filtered}
        pagination={{ pageSize: 10, showSizeChanger: false, hideOnSinglePage: true }}
        scroll={{ x: 1450 }}
        title={() => (
          <div className="data-table-toolbar">
            <Space wrap>
              <Input
                allowClear
                prefix={<SearchOutlined />}
                placeholder="搜索标题、平台、模型、说明…"
                value={keyword}
                onChange={(e) => setKeyword(e.target.value)}
                style={{ width: 250 }}
              />
              <Select
                allowClear
                placeholder="全部输出平台"
                value={platformFilter}
                onChange={setPlatformFilter}
                style={{ width: 150 }}
                options={platforms.map((v) => ({ label: v, value: v }))}
              />
              <Select
                allowClear
                placeholder="全部输出模型"
                value={modelFilter}
                onChange={setModelFilter}
                style={{ width: 190 }}
                options={models.map((v) => ({ label: v, value: v }))}
              />
            </Space>
            <span className="table-count">共 {filtered.length} / {works.length} 个作品</span>
          </div>
        )}
      />

      <Modal
        open={open}
        title={editing ? '编辑模型进化史作品' : '新增模型进化史作品'}
        onCancel={() => setOpen(false)}
        onOk={submit}
        confirmLoading={saving}
        okText="保存"
        width={720}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item
            name="title"
            label="作品标题"
            rules={[{ validator: limitValidator(TITLE_LIMIT, '作品标题') }]}
            extra={<Counter value={titleVal} max={TITLE_LIMIT} />}
          >
            <Input placeholder="例如：鹈鹕骑自行车" />
          </Form.Item>
          <Form.Item
            name="slug"
            label="访问 Slug"
            rules={[{
              validator: (_, value) => {
                const v = String(value || '').trim()
                if (!v) return Promise.resolve()
                if (v.length > 120 || !SLUG_PATTERN.test(v)) {
                  return Promise.reject(new Error('访问 Slug 仅支持小写字母、数字、点、横线和下划线，需以字母或数字开头，最长 120 字符'))
                }
                return Promise.resolve()
              },
            }]}
            extra="前台访问地址：/evolution/{slug}/；建议直接使用作品 HTML 原文件名（去掉扩展名），仅小写字母、数字、点、横线、下划线且全局唯一；留空默认按作品文件名生成"
          >
            <Input placeholder="例如：pelican-riding-bicycle-2026-12-15-deepseek-v4.1-flash" />
          </Form.Item>
          <div className="crud-form-grid">
            <Form.Item name="work_date" label="作品日期" rules={[{ required: true, message: '请选择作品日期' }]}>
              <DatePicker format="YYYY-MM-DD" style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="platform" label="输出平台" rules={[{ required: true, whitespace: true, message: '请输入输出平台' }]}>
              <Input placeholder="例如：OpenCode / ZCode" maxLength={80} />
            </Form.Item>
            <Form.Item name="model" label="输出模型" rules={[{ required: true, whitespace: true, message: '请输入输出模型' }]}>
              <Input placeholder="例如：deepseek-v4.1-flash" maxLength={120} />
            </Form.Item>
            <div />
          </div>
          <Form.Item
            name="description"
            label="创作背景（为什么创建这个作品）"
            rules={[{ validator: limitValidator(DESC_LIMIT, '创作背景') }]}
            extra={<Counter value={descVal} max={DESC_LIMIT} />}
          >
            <Input.TextArea rows={3} placeholder="例如：为了验证本次模型的 SVG 动画能力而创建的同题作品，最多 80 个中文长度（英文字母按 0.5 计）；前台展示在事件下方" />
          </Form.Item>
          <Form.Item
            name="cover_image"
            label="作品封面"
            rules={[{ validator: (_, v) => (v && String(v).trim() ? Promise.resolve() : Promise.reject(new Error('请上传作品封面图'))) }]}
          >
            <ImageInput
              aspectRatio="16 / 10"
              imgFit="contain"
              placeholder="上传封面图，或填写图片地址"
              hint="封面用于列表展示，建议截取作品首屏完整一屏（SVG 原效果），比例 16:10，推荐 1200×750；图片会按当前图床配置上传"
            />
          </Form.Item>
          <div className="crud-form-grid">
            <Form.Item
              name="event_title"
              label="事件标题（可选）"
              rules={[{
                validator: (_, value) => {
                  if (!value || !String(value).trim()) return Promise.resolve()
                  if (textUnits(value) > EVENT_TITLE_LIMIT + 1e-9) {
                    return Promise.reject(new Error(`事件标题不能超过 ${EVENT_TITLE_LIMIT} 个中文长度（英文字母按 0.5 计）`))
                  }
                  return Promise.resolve()
                },
              }]}
              extra={<Counter value={eventTitleVal} max={EVENT_TITLE_LIMIT} />}
            >
              <Input placeholder="例如：DeepSeek 发布 V4.1-Flash-1214" />
            </Form.Item>
            <Form.Item name="event_date" label="事件日期（可选）">
              <DatePicker format="YYYY-MM-DD" style={{ width: '100%' }} />
            </Form.Item>
          </div>
          <Form.Item label="作品文件（单文件 HTML，.html/.htm，≤5MB）" required={!editing}>
            <Upload
              accept=".html,.htm,text/html"
              maxCount={1}
              fileList={fileList}
              beforeUpload={beforeUpload}
              onRemove={() => { setArtifactFile(null); setFileList([]) }}
            >
              <Button icon={<UploadOutlined />}>{editing ? '选择新文件（不选则保留原文件）' : '选择作品 HTML 文件'}</Button>
            </Upload>
            {editing?.artifact_filename && !artifactFile ? (
              <div className="image-input-hint">当前文件：{editing.artifact_filename}；如需替换请重新选择文件</div>
            ) : null}
          </Form.Item>
        </Form>
      </Modal>
    </PageContainer>
  )
}
