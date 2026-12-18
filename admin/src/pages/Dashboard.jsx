import { useEffect, useState } from 'react'
import { Card, Col, Row, Spin, Statistic, Typography } from 'antd'
import {
  FileTextOutlined,
  EditOutlined,
  FolderOutlined,
  TagsOutlined,
  BookOutlined,
  ContainerOutlined,
  ProjectOutlined,
  LinkOutlined,
} from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { useNavigate } from 'react-router-dom'
import { api } from '../api'

const items = [
  { key: 'articles', label: '文章总数', icon: <FileTextOutlined />, color: '#1677ff' },
  { key: 'drafts', label: '草稿数量', icon: <EditOutlined />, color: '#fa8c16' },
  { key: 'categories', label: '分类数量', icon: <FolderOutlined />, color: '#13c2c2' },
  { key: 'tags', label: '标签数量', icon: <TagsOutlined />, color: '#722ed1' },
  { key: 'subjects', label: '专题数量', icon: <BookOutlined />, color: '#eb2f96' },
  { key: 'notes', label: '便签笔记', icon: <ContainerOutlined />, color: '#52c41a' },
  { key: 'projects', label: '项目数量', icon: <ProjectOutlined />, color: '#2f54eb' },
  { key: 'friends', label: '友链数量', icon: <LinkOutlined />, color: '#fa541c' },
]

export default function Dashboard() {
  const [counts, setCounts] = useState({})
  const [loading, setLoading] = useState(true)
  const navigate = useNavigate()

  useEffect(() => {
    api.get('/admin/dashboard')
      .then((res) => setCounts(res || {}))
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  return (
    <PageContainer title="管理总览" subTitle="博客内容与站点数据概览">
      <Spin spinning={loading}>
        <Row gutter={[16, 16]}>
          {items.map((it) => (
            <Col key={it.key} xs={24} sm={12} lg={6}>
              <Card hoverable onClick={() => {
                const map = {
                  articles: '/articles', drafts: '/articles', categories: '/categories',
                  tags: '/tags', subjects: '/subjects', notes: '/notes',
                  projects: '/projects', friends: '/friend-links',
                }
                navigate(map[it.key])
              }}>
                <Statistic
                  title={it.label}
                  value={counts[it.key] ?? 0}
                  prefix={<span style={{ color: it.color }}>{it.icon}</span>}
                  valueStyle={{ fontWeight: 700 }}
                />
              </Card>
            </Col>
          ))}
        </Row>
        <Card style={{ marginTop: 16 }} title="快捷操作">
          <Typography.Text type="secondary">
            从左侧菜单管理文章、分类、标签、专题、便签、项目、轮播图、友链和站点配置。
          </Typography.Text>
        </Card>
      </Spin>
    </PageContainer>
  )
}
