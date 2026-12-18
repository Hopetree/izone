import { useRef, useState } from 'react'
import { App as AntdApp, Button, Input, Popconfirm, Space, Tag } from 'antd'
import { PlusOutlined, ReloadOutlined } from '@ant-design/icons'
import { PageContainer, ProTable } from '@ant-design/pro-components'
import { Link, useNavigate } from 'react-router-dom'
import { api } from '../api'
import { formatDateTime } from '../utils'

export default function Articles() {
  const actionRef = useRef()
  const navigate = useNavigate()
  const { message } = AntdApp.useApp()
  const [query, setQuery] = useState('')
  const [keyword, setKeyword] = useState('')

  const reload = () => actionRef.current?.reload()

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
    { title: 'ID', dataIndex: 'id', width: 56 },
    { title: '标题', dataIndex: 'title', width: 220, ellipsis: true },
    { title: '分类', dataIndex: 'category', width: 110 },
    { title: '专题/主题', dataIndex: 'topic_name', width: 120, ellipsis: true, render: (_, r) => r.topic_name || '-' },
    { title: '置顶', dataIndex: 'is_top', width: 64, render: (v) => (v ? <Tag color="red">置顶</Tag> : '-') },
    {
      title: '状态', dataIndex: 'is_publish', width: 76,
      render: (v) => <Tag color={v ? 'green' : 'orange'}>{v ? '已发布' : '草稿'}</Tag>,
    },
    { title: '阅读', dataIndex: 'views', width: 64 },
    { title: '更新时间', dataIndex: 'updated_at', width: 145, render: (v) => formatDateTime(v) },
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
    <PageContainer title="文章管理" subTitle="管理文章草稿、发布状态与置顶">
      <ProTable
        rowKey="id"
        actionRef={actionRef}
        columns={columns}
        search={false}
        options={{ reload: false, density: false, fullScreen: false, setting: false }}
        params={{ q: query }}
        request={async (params) => {
          try {
            const res = await api.get(
              `/admin/articles?page=${params.current || 1}&page_size=${params.pageSize || 20}&q=${encodeURIComponent(query)}`
            )
            return { data: res.items || [], total: res.total || 0, success: true }
          } catch (e) {
            message.error(e.message || '加载失败')
            return { data: [], total: 0, success: false }
          }
        }}
        pagination={{ defaultPageSize: 20, showSizeChanger: true, showTotal: (t) => `共 ${t} 篇` }}
        headerTitle="文章列表"
        scroll={{ x: 1005 }}
        toolBarRender={() => [
          <Input.Search
            key="search"
            allowClear
            placeholder="搜索标题 / slug"
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
            onSearch={(v) => setQuery(v.trim())}
            style={{ width: 240 }}
          />,
          <Button key="reload" icon={<ReloadOutlined />} onClick={reload}>刷新</Button>,
          <Button key="new" type="primary" icon={<PlusOutlined />} onClick={() => navigate('/articles/new')}>
            写新文章
          </Button>,
        ]}
      />
    </PageContainer>
  )
}
