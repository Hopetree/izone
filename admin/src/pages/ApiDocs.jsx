import { useEffect, useMemo, useState } from 'react'
import { App as AntdApp, Card, Empty, Input, Spin, Tabs, Tag, Typography } from 'antd'
import { SearchOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import CodeBlock from '../components/CodeBlock'

const METHOD_COLORS = { GET: 'blue', POST: 'green', PUT: 'orange', DELETE: 'red', PATCH: 'purple' }

export default function ApiDocs() {
  const { message } = AntdApp.useApp()
  const [data, setData] = useState(null)
  const [loading, setLoading] = useState(true)
  const [query, setQuery] = useState('')
  const [tab, setTab] = useState('all')

  useEffect(() => {
    api.get('/admin/docs/api')
      .then((res) => setData(res || null))
      .catch((e) => message.error(e.message || '加载接口文档失败'))
      .finally(() => setLoading(false))
  }, [])

  const categories = data?.categories || []
  const tabItems = useMemo(
    () => [{ key: 'all', label: `全部 (${data?.total_endpoints ?? 0})` }].concat(
      categories.map((c) => ({ key: c.key, label: `${c.name} (${c.endpoints?.length || 0})` }))
    ),
    [categories, data]
  )

  const visibleCategories = useMemo(() => {
    const kw = query.trim().toLowerCase()
    const matchEndpoint = (ep) => {
      if (!kw) return true
      return [ep.method, ep.path, ep.summary, ep.description, ep.auth]
        .filter(Boolean).some((v) => String(v).toLowerCase().includes(kw))
    }
    return categories
      .filter((c) => tab === 'all' || c.key === tab)
      .map((c) => ({ ...c, endpoints: (c.endpoints || []).filter(matchEndpoint) }))
      .filter((c) => c.endpoints.length > 0)
  }, [categories, tab, query])

  const matchedCount = visibleCategories.reduce((sum, c) => sum + c.endpoints.length, 0)

  return (
    <PageContainer
      title="接口文档"
      subTitle="平台 REST API 对接说明与分类接口列表"
      extra={<Tag color="blue">{data?.total_endpoints ?? 0} 个接口</Tag>}
    >
      <Spin spinning={loading}>
        {data && (
          <>
            <Card className="docs-hero-card" title="对接方式">
              <div className="docs-connection-grid">
                <div className="docs-info-item docs-info-item--wide">
                  <span className="docs-info-label">接口 Base URL</span>
                  <Typography.Text code copyable={{ text: data.base_url }}>{data.base_url}</Typography.Text>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">登录接口</span>
                  <Typography.Text code copyable={{ text: `${data.base_url}/admin/login` }}>POST {data.base_url}/admin/login</Typography.Text>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">登录 Cookie</span>
                  <Typography.Text code>{data.cookie_name}</Typography.Text>
                  <span className="docs-info-hint">HttpOnly，30 天有效</span>
                </div>
                <div className="docs-info-item docs-info-item--wide">
                  <span className="docs-info-label">认证方式</span>
                  <span>{data.auth}</span>
                </div>
              </div>
              <div className="docs-example-grid">
                <CodeBlock
                  title="curl 登录并调用管理接口"
                  code={`# 1. 登录并保存 Cookie
curl -i -c cookie.txt -X POST '${data.base_url}/admin/login' \\
  -H 'Content-Type: application/json' \\
  -d '{"username":"admin","password":"your-password"}'

# 2. 携带 Cookie 调用管理接口
curl -b cookie.txt '${data.base_url}/admin/articles?page=1&page_size=20'`}
                />
                <CodeBlock
                  title="请求与响应约定"
                  code={`// 请求体统一为 JSON（上传接口除外）
// 列表接口响应示例
{
  "items": [],
  "total": 100,
  "page": 1,
  "page_size": 10,
  "pages": 10
}

// 错误响应
{ "error": "错误说明" }
// 管理接口未登录返回 HTTP 401`}
                />
              </div>
            </Card>

            <Card className="docs-list-card" title="接口列表">
              <div className="docs-toolbar">
                <Tabs
                  activeKey={tab}
                  onChange={setTab}
                  items={tabItems}
                  className="docs-tabs"
                />
                <Input
                  allowClear
                  prefix={<SearchOutlined />}
                  placeholder="搜索接口路径、方法、说明…"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  style={{ width: 280, maxWidth: '100%' }}
                />
              </div>

              {matchedCount === 0 ? (
                <Empty description="没有匹配的接口" />
              ) : (
                visibleCategories.map((category) => (
                  <section key={category.key} className="docs-category">
                    <div className="docs-category__head">
                      <h3>{category.name}</h3>
                      <span className="docs-category__count">{category.endpoints.length} 个接口</span>
                    </div>
                    {category.description && <p className="docs-category__desc">{category.description}</p>}
                    <div className="docs-endpoint-list">
                      {category.endpoints.map((ep) => (
                        <div key={`${ep.method} ${ep.path}`} className="docs-endpoint">
                          <div className="docs-endpoint__head">
                            <Tag color={METHOD_COLORS[ep.method] || 'default'} className="docs-method">{ep.method}</Tag>
                            <code className="docs-path">{ep.path}</code>
                            <span className="docs-endpoint__summary">{ep.summary}</span>
                            <Tag className="docs-auth-tag" color={ep.auth === '公开' ? 'default' : 'processing'}>{ep.auth}</Tag>
                          </div>
                          {ep.description && <p className="docs-desc">{ep.description}</p>}
                          {ep.params?.length > 0 && (
                            <div className="docs-params">
                              {ep.params.map((p) => (
                                <div key={p.name} className="docs-param">
                                  <code>{p.name}</code>
                                  {p.required && <span className="docs-req">必填</span>}
                                  <span className="docs-param-type">{p.type}</span>
                                  <span>{p.description}</span>
                                </div>
                              ))}
                            </div>
                          )}
                        </div>
                      ))}
                    </div>
                  </section>
                ))
              )}
            </Card>
          </>
        )}
      </Spin>
    </PageContainer>
  )
}
