import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Alert, App as AntdApp, Button, Card, DatePicker, Dropdown, Form, Input, Modal, Radio, Select, Space, Table, Tag,
} from 'antd'
import { CopyOutlined, DownOutlined, KeyOutlined, PlusOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import dayjs from 'dayjs'
import { api } from '../api'
import { formatDateTime } from '../utils'

const ROLE_LABELS = { readonly: '只读', admin: '管理' }
const STATUS_META = {
  active: { label: '有效', color: 'green' },
  expired: { label: '已过期', color: 'red' },
  revoked: { label: '已吊销', color: 'default' },
}

function shanghaiNow() {
  return new Date(Date.now() + 8 * 3600 * 1000).toISOString().slice(0, 19).replace('T', ' ')
}

function tokenStatus(token) {
  if (token.revoked_at) return 'revoked'
  if (token.expires_at && token.expires_at <= shanghaiNow()) return 'expired'
  return 'active'
}

export default function Tokens() {
  const { message, modal } = AntdApp.useApp()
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
  const roleValue = Form.useWatch('role', createForm)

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
      if (statusFilter && tokenStatus(t) !== statusFilter) return false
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
      setCreated({ token: res.token, item: res.item, mode: 'create' })
      message.success('访问令牌创建成功')
      load()
    } catch (e) {
      message.error(e.message || '创建失败')
    } finally {
      setCreating(false)
    }
  }

  const rotate = (record) => {
    modal.confirm({
      title: `轮换访问令牌「${record.name}」？`,
      content: '轮换后会生成新的令牌明文并立即替换旧令牌，旧令牌立即失效；名称、角色与过期时间保持不变。新令牌明文仅显示一次，请妥善保存。',
      okText: '轮换',
      onOk: async () => {
        try {
          const res = await api.post(`/admin/tokens/${record.id}/rotate`, {})
          setCreated({ token: res.token, item: res.item, mode: 'rotate' })
          message.success('访问令牌已轮换')
          load()
        } catch (e) {
          message.error(e.message || '轮换失败')
        }
      },
    })
  }

  const revoke = (record) => {
    modal.confirm({
      title: `吊销访问令牌「${record.name}」？`,
      content: '吊销后该令牌立即失效，记录会保留并显示为已吊销，可后续删除。',
      okText: '吊销',
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await api.post(`/admin/tokens/${record.id}/revoke`, {})
          message.success('访问令牌已吊销')
          load()
        } catch (e) {
          message.error(e.message || '吊销失败')
        }
      },
    })
  }

  const remove = (record) => {
    modal.confirm({
      title: `删除访问令牌「${record.name}」？`,
      content: '删除后该令牌记录将被永久移除，使用该令牌的接口与 MCP 客户端将立即失效。',
      okText: '删除',
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await api.del(`/admin/tokens/${record.id}`)
          message.success('访问令牌已删除')
          load()
        } catch (e) {
          message.error(e.message || '删除失败')
        }
      },
    })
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
    { title: '名称', dataIndex: 'name', width: 150, ellipsis: true },
    {
      title: '角色',
      dataIndex: 'role',
      width: 78,
      render: (v) => <Tag color={v === 'admin' ? 'purple' : 'blue'}>{ROLE_LABELS[v] || v}</Tag>,
    },
    {
      title: '令牌前缀',
      dataIndex: 'token_prefix',
      width: 180,
      render: (v) => <code className="token-prefix">{v}...</code>,
    },
    {
      title: '过期时间',
      dataIndex: 'expires_at',
      width: 150,
      render: (v) => (v ? formatDateTime(v) : <span className="token-never">永不过期</span>),
    },
    {
      title: '状态',
      key: 'status',
      width: 78,
      render: (_, record) => {
        const meta = STATUS_META[tokenStatus(record)]
        return <Tag color={meta.color}>{meta.label}</Tag>
      },
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 150,
      render: (v) => formatDateTime(v),
    },
    {
      title: '最近使用',
      dataIndex: 'last_used_at',
      width: 140,
      render: (v) => (v ? formatDateTime(v) : <span className="token-never">从未使用</span>),
    },
    {
      title: '操作',
      key: 'action',
      width: 116,
      fixed: 'right',
      render: (_, record) => {
        const status = tokenStatus(record)
        const revoked = Boolean(record.revoked_at)
        const menuItems = [
          { key: 'revoke', label: revoked ? '已吊销' : '吊销', disabled: revoked },
          { key: 'delete', label: '删除', danger: true },
        ]
        return (
          <Space size={10} className="token-actions">
            {status === 'active' ? (
              <a onClick={() => rotate(record)}>轮换</a>
            ) : (
              <span className="token-action-disabled" title={status === 'revoked' ? '已吊销令牌不可轮换' : '已过期令牌不可轮换'}>
                轮换
              </span>
            )}
            <Dropdown
              trigger={['click']}
              menu={{
                items: menuItems,
                onClick: ({ key }) => {
                  if (key === 'revoke') revoke(record)
                  if (key === 'delete') remove(record)
                },
              }}
            >
              <a onClick={(e) => e.preventDefault()}>更多 <DownOutlined style={{ fontSize: 11 }} /></a>
            </Dropdown>
          </Space>
        )
      },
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
        message="访问令牌同时适用于 REST API 与 MCP 服务。只读角色仅可调用只读接口/工具；管理角色可调用全部接口、执行写入并管理令牌。令牌明文仅在创建或轮换时显示一次，请妥善保存；支持轮换（旧令牌立即失效）与吊销（立即失效并保留吊销记录）。"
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
                { label: '已吊销', value: 'revoked' },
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
          scroll={{ x: 1042 }}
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
            {roleValue === 'admin'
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
        title={created?.mode === 'rotate' ? '访问令牌轮换成功' : '访问令牌创建成功'}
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
              message={created.mode === 'rotate'
                ? '新令牌明文仅显示一次，旧令牌已立即失效，请立即复制并妥善保存新令牌。'
                : '令牌明文仅显示一次，关闭后将无法再次查看，请立即复制并妥善保存。'}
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
