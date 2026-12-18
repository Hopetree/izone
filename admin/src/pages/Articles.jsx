import { useEffect, useRef, useState } from 'react'
import { App as AntdApp, Button, Input, Popconfirm, Select, Space, Tag } from 'antd'
import { PlusOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons'
import { PageContainer, ProTable } from '@ant-design/pro-components'
import { Link, useNavigate } from 'react-router-dom'
import { api } from '../api'
import { formatDateTime } from '../utils'

export default function Articles() {
  const actionRef = useRef()
  const mountedRef = useRef(false)
  const navigate = useNavigate()
  const { message } = AntdApp.useApp()
  const [keywordInput, setKeywordInput] = useState('')
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState(undefined)
  const [categoryId, setCategoryId] = useState(undefined)
  const [categories, setCategories] = useState([])

  useEffect(() => {
    api.get('/admin/categories')
      .then((res) => setCategories(Array.isArray(res) ? res : []))
      .catch(() => {})
  }, [])

  useEffect(() => {
    if (!mountedRef.current) {
      mountedRef.current = true
      return
    }
    actionRef.current?.reloadAndRest?.()
  }, [query, status, categoryId])

  const reload = () => actionRef.current?.reload()
  const hasFilter = Boolean(query) || status !== undefined || categoryId !== undefined
  const resetFilters = () => {
    setKeywordInput('')
    setQuery('')
    setStatus(undefined)
    setCategoryId(undefined)
  }

  const togglePublish = async (record) => {
    try {
      const full = await api.get(`/admin/articles/${record.id}`)
      full.is_publish = !full.is_publish
      await api.put(`/admin/articles/${record.id}`, full)
      message.success(full.is_publish ? '已发布' : '已转为草稿')
      reload()
    } catch (e) {
      message.error(e.message || '操作失败')
    }
  }

  const remove = async (record) => {
    try {
      await api.del(`/admin/articles/${record.id}`)
      message.success('删除成功')
      reload()
    } catch (e) {
      message.error(e.message || '删除失败')
    }
  }

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 76, sorter: true },
    { title: '标题', dataIndex: 'title', width: 220, ellipsis: true },
    { title: '分类', dataIndex: 'category', width: 110 },
    { title: '专题/主题', dataIndex: 'topic_name', width: 120, ellipsis: true, render: (_, r) => r.topic_name || '-' },
    { title: '置顶', dataIndex: 'is_top', width: 64, render: (v) => (v ? <Tag color="red">置顶</Tag> : '-') },
    {
      title: '状态', dataIndex: 'is_publish', width: 76,
      render: (v) => <Tag color={v ? 'green' : 'orange'}>{v ? '已发布' : '草稿'}</Tag>,
    },
    { title: '阅读', dataIndex: 'views', width: 90, sorter: true },
    { title: '更新时间', dataIndex: 'updated_at', width: 155, sorter: true, render: (v) => formatDateTime(v) },
    {
      title: '操作', valueType: 'option', width: 150, fixed: 'right',
      render: (_, record) => (
        <Space size={4}>
          <Link to={`/articles/${record.id}/edit`}>编辑</Link>
          <a onClick={() => togglePublish(record)}>{record.is_publish ? '转草稿' : '发布'}</a>
          <Popconfirm title={`确定删除《${record.title.slice(0, 20)}》吗？`} onConfirm={() => remove(record)}>
            <a style={{ color: '#ff4d4f' }}>删除</a>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <PageContainer title="文章管理">
      <ProTable
        rowKey="id"
        actionRef={actionRef}
        columns={columns}
        search={false}
        options={{ density: false, fullScreen: false, setting: false }}
        request={async (params, sort) => {
          try {
            const sp = new URLSearchParams()
            sp.set('page', String(params.current || 1))
            sp.set('page_size', String(params.pageSize || 20))
            if (query) sp.set('q', query)
            if (status !== undefined) sp.set('status', status)
            if (categoryId !== undefined) sp.set('category_id', String(categoryId))
            if (sort) {
              const field = Object.keys(sort)[0]
              const order = sort[field]
              if (field && order) sp.set('sort', `${field}_${order === 'ascend' ? 'asc' : 'desc'}`)
            }
            const res = await api.get(`/admin/articles?${sp.toString()}`)
            return { data: res.items || [], total: res.total || 0, success: true }
          } catch (e) {
            message.error(e.message || '加载失败')
            return { data: [], total: 0, success: false }
          }
        }}
        pagination={{ defaultPageSize: 20, showSizeChanger: true, showTotal: (t) => `共 ${t} 篇` }}
        scroll={{ x: 1005 }}
        headerTitle={(
          <Space wrap size={8}>
            <Input.Search
              allowClear
              prefix={<SearchOutlined style={{ color: 'var(--adm-text-3)' }} />}
              placeholder="搜索标题 / slug / 分类 / 专题"
              value={keywordInput}
              onChange={(e) => {
                setKeywordInput(e.target.value)
                if (!e.target.value) setQuery('')
              }}
              onSearch={(v) => setQuery(v.trim())}
              style={{ width: 250 }}
            />
            <Select
              allowClear
              placeholder="全部状态"
              value={status}
              onChange={(v) => setStatus(v)}
              options={[
                { label: '已发布', value: 'published' },
                { label: '草稿', value: 'draft' },
              ]}
              style={{ width: 120 }}
            />
            <Select
              allowClear
              showSearch
              optionFilterProp="label"
              placeholder="全部分类"
              value={categoryId}
              onChange={(v) => setCategoryId(v)}
              options={categories.map((c) => ({ label: c.name, value: c.id }))}
              style={{ width: 160 }}
            />
            {hasFilter ? (
              <Button type="link" size="small" onClick={resetFilters} style={{ paddingInline: 4 }}>重置</Button>
            ) : null}
          </Space>
        )}
        toolBarRender={() => [
          <Button key="reload" icon={<ReloadOutlined />} onClick={reload}>刷新</Button>,
          <Button key="new" type="primary" icon={<PlusOutlined />} onClick={() => navigate('/articles/new')}>
            写新文章
          </Button>,
        ]}
      />
    </PageContainer>
  )
}
