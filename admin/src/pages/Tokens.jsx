import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Alert, App as AntdApp, Button, Card, DatePicker, Form, Input, Modal, Popconfirm, Radio, Select, Space, Table, Tag,
} from 'antd'
import { CopyOutlined, KeyOutlined, PlusOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import dayjs from 'dayjs'
import { api } from '../api'
import { formatDateTime } from '../utils'

const ROLE_LABELS = { readonly: '只读', admin: '管理' }

function shanghaiNow() {
  return new Date(Date.now() + 8 * 3600 * 1000).toISOString().slice(0, 19).replace('T', ' ')
}

function tokenExpired(token) {
  return Boolean(token.expires_at && token.expires_at <= shanghaiNow())
}

export default function Tokens() {
  const { message } = AntdApp.useApp()
  const [createForm] = Form.useForm()
  const [tokens, setTokens] = useState([])
  const [loading, setLoading] = useState(false)
  const [keyword, setKeyword] = useState('')
  const [roleFilter, setRoleFilter] = useState(undefined)
  const [statusFilter, setStatusFilter] = useState(undefined)
  const [createOpen, setCreateOpen] = useState(false)
  const [creating, setCreating] = useState(false)
  const [created, setCreated] = useState(null)
  const duration = Form.useWatch('duration', createForm)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await api.get('/admin/tokens')
      setTokens(Array.isArray(res) ? res : [])
    } catch (e) {
      message.error(e.message || '加载访问令牌失败')
    } finally {
      setLoading(false)
    }
  }, [message])

  useEffect(() => {
    load()
  }, [load])

  const filteredTokens = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    return tokens.filter((t) => {
      if (kw && !`${t.name} ${t.token_prefix}`.toLowerCase().includes(kw)) return false
      if (roleFilter && t.role !== roleFilter) return false
      if (statusFilter === 'active' && tokenExpired(t)) return false
      if (statusFilter === 'expired' && !tokenExpired(t)) return false
      return true
    })
  }, [tokens, keyword, roleFilter, statusFilter])

  const openCreate = () => {
    createForm.resetFields()
    createForm.setFieldsValue({ role: 'readonly', duration: '30' })
    setCreateOpen(true)
  }

  const onCreate = async () => {
    let values
    try {
      values = await createForm.validateFields()
    } catch {
      return
    }
    const payload = { name: (values.name || '').trim(), role: values.role }
    if (values.duration === 'never') {
      payload.expires_in_days = 0
    } else if (values.duration === 'custom') {
      if (!values.expires_at) {
        message.warning('请选择自定义过期时间')
        return
      }
      payload.expires_at = values.expires_at.format('YYYY-MM-DD HH:mm:ss')
    } else {
      payload.expires_in_days = Number(values.duration)
    }
    setCreating(true)
    try {
      const res = await api.post('/admin/tokens', payload)
      setCreateOpen(false)
      setCreated({ token: res.token, item: res.item })
      message.success('访问令牌创建成功')
      load()
    } catch (e) {
      message.error(e.message || '创建失败')
    } finally {
      setCreating(false)
    }
  }

  const remove = async (record) => {
    try {
      await api.del(`/admin/tokens/${record.id}`)
      message.success('访问令牌已删除')
      load()
    } catch (e) {
      message.error(e.message || '删除失败')
    }
  }

  const copySecret = async () => {
    if (!created?.token) return
    try {
      await navigator.clipboard.writeText(created.token)
      message.success('令牌已复制')
    } catch {
      message.error('复制失败，请手动选择复制')
    }
  }

  const columns = [
    { title: '名称', dataIndex: 'name', width: 165, ellipsis: true },
    {
      title: '角色',
      dataIndex: 'role',
      width: 90,
      render: (v) => <Tag color={v === 'admin' ? 'purple' : 'blue'}>{ROLE_LABELS[v] || v}</Tag>,
    },
    {
      title: '令牌前缀',
      dataIndex: 'token_prefix',
      width: 225,
      render: (v) => <code className="token-prefix">{v}••••••••</code>,
    },
    {
      title: '过期时间',
      dataIndex: 'expires_at',
      width: 155,
      render: (v) => (v ? formatDateTime(v) : <span className="token-never">永不过期</span>),
    },
    {
      title: '状态',
      key: 'status',
      width: 78,
      render: (_, record) => {
        const expired = tokenExpired(record)
        return <Tag color={expired ? 'red' : 'green'}>{expired ? '已过期' : '有效'}</Tag>
      },
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 155,
      render: (v) => formatDateTime(v),
    },
    {
      title: '最近使用',
      dataIndex: 'last_used_at',
      width: 145,
      render: (v) => (v ? formatDateTime(v) : <span className="token-never">从未使用</span>),
    },
    {
      title: '操作',
      key: 'action',
      width: 66,
      fixed: 'right',
      render: (_, record) => (
        <Popconfirm
          title="确定删除该访问令牌吗？"
          description="删除后使用该令牌的接口与 MCP 客户端将立即失效。"
          onConfirm={() => remove(record)}
        >
          <a style={{ color: '#ff4d4f' }}>删除</a>
        </Popconfirm>
      ),
    },
  ]

  return (
    <PageContainer
      title="访问令牌"
      subTitle="用于 REST API 与 MCP 的 Bearer Token 认证，支持只读 / 管理两种角色及过期时间设置"
      extra={[
        <Button key="reload" icon={<ReloadOutlined />} onClick={load}>刷新</Button>,
        <Button key="create" type="primary" icon={<PlusOutlined />} onClick={openCreate}>创建令牌</Button>,
      ]}
    >
      <Alert
        type="info"
        showIcon
        icon={<KeyOutlined />}
        style={{ marginBottom: 16 }}
        message="访问令牌同时适用于 REST API 与 MCP 服务。只读角色仅可调用只读接口/工具；管理角色可调用全部接口、执行写入并管理令牌。令牌明文仅在创建时显示一次，请妥善保存；可随时删除令牌令其立即失效。"
      />
      <Card>
        <div className="token-toolbar">
          <Space wrap>
            <Input
              allowClear
              prefix={<SearchOutlined />}
              placeholder="搜索令牌名称或前缀…"
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
              style={{ width: 240 }}
            />
            <Select
              allowClear
              placeholder="全部角色"
              value={roleFilter}
              onChange={setRoleFilter}
              style={{ width: 130 }}
              options={[
                { label: '只读', value: 'readonly' },
                { label: '管理', value: 'admin' },
              ]}
            />
            <Select
              allowClear
              placeholder="全部状态"
              value={statusFilter}
              onChange={setStatusFilter}
              style={{ width: 130 }}
              options={[
                { label: '有效', value: 'active' },
                { label: '已过期', value: 'expired' },
              ]}
            />
          </Space>
          <span className="token-total">共 {filteredTokens.length} / {tokens.length} 个令牌</span>
        </div>
        <Table
          rowKey="id"
          loading={loading}
          columns={columns}
          dataSource={filteredTokens}
          pagination={{ pageSize: 10, showSizeChanger: false, hideOnSinglePage: true }}
          scroll={{ x: 1070 }}
        />
      </Card>

      <Modal
        open={createOpen}
        title="创建访问令牌"
        onCancel={() => setCreateOpen(false)}
        onOk={onCreate}
        confirmLoading={creating}
        okText="创建令牌"
        destroyOnClose
      >
        <Form form={createForm} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="name" label="令牌名称" rules={[{ required: true, whitespace: true, message: '请输入令牌名称' }]}>
            <Input placeholder="如：自动化发布脚本 / MCP 客户端" maxLength={64} />
          </Form.Item>
          <Form.Item name="role" label="令牌角色" rules={[{ required: true, message: '请选择令牌角色' }]}>
            <Radio.Group>
              <Radio.Button value="readonly">只读</Radio.Button>
              <Radio.Button value="admin">管理</Radio.Button>
            </Radio.Group>
          </Form.Item>
          <div className="token-role-hint">
            {createForm.getFieldValue('role') === 'admin'
              ? '管理角色：可调用全部接口与 MCP 工具，可执行写入与令牌管理操作。'
              : '只读角色：仅可调用只读接口与只读 MCP 工具，不能执行写入操作。'}
          </div>
          <Form.Item name="duration" label="有效期" rules={[{ required: true, message: '请选择有效期' }]}>
            <Select
              options={[
                { label: '7 天', value: '7' },
                { label: '30 天', value: '30' },
                { label: '90 天', value: '90' },
                { label: '180 天', value: '180' },
                { label: '365 天', value: '365' },
                { label: '自定义时间', value: 'custom' },
                { label: '永不过期', value: 'never' },
              ]}
            />
          </Form.Item>
          {duration === 'custom' ? (
            <Form.Item
              name="expires_at"
              label="自定义过期时间"
              rules={[{ required: true, message: '请选择过期时间' }]}
              extra="过期后令牌自动失效，无法继续调用接口与 MCP"
            >
              <DatePicker
                showTime={{ format: 'HH:mm:ss' }}
                format="YYYY-MM-DD HH:mm:ss"
                style={{ width: '100%' }}
                disabledDate={(d) => d && d.startOf('day').isBefore(dayjs().startOf('day'))}
              />
            </Form.Item>
          ) : null}
        </Form>
      </Modal>

      <Modal
        open={Boolean(created)}
        title="访问令牌创建成功"
        onCancel={() => setCreated(null)}
        footer={<Button type="primary" onClick={() => setCreated(null)}>我已保存</Button>}
        width={560}
      >
        {created ? (
          <>
            <Alert
              type="warning"
              showIcon
              style={{ marginBottom: 14 }}
              message="令牌明文仅显示一次，关闭后将无法再次查看，请立即复制并妥善保存。"
            />
            <div className="token-secret-info">
              <div><span>名称</span><strong>{created.item.name}</strong></div>
              <div><span>角色</span><strong>{ROLE_LABELS[created.item.role] || created.item.role}</strong></div>
              <div><span>过期时间</span><strong>{created.item.expires_at ? formatDateTime(created.item.expires_at) : '永不过期'}</strong></div>
            </div>
            <div className="token-secret-copy">
              <Input.TextArea value={created.token} readOnly autoSize={{ minRows: 2, maxRows: 3 }} />
              <Button type="primary" icon={<CopyOutlined />} onClick={copySecret}>复制令牌</Button>
            </div>
          </>
        ) : null}
      </Modal>
    </PageContainer>
  )
}
