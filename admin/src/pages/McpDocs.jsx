import { useEffect, useMemo, useState } from 'react'
import { Alert, App as AntdApp, Card, Empty, Input, Spin, Tabs, Tag, Typography } from 'antd'
import { SearchOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import CodeBlock from '../components/CodeBlock'

export default function McpDocs() {
  const { message } = AntdApp.useApp()
  const [data, setData] = useState(null)
  const [loading, setLoading] = useState(true)
  const [query, setQuery] = useState('')
  const [tab, setTab] = useState('all')

  useEffect(() => {
    api.get('/admin/docs/mcp')
      .then((res) => setData(res || null))
      .catch((e) => message.error(e.message || '加载 MCP 文档失败'))
      .finally(() => setLoading(false))
  }, [])

  const categories = data?.categories || []
  const tabItems = useMemo(
    () => [{ key: 'all', label: `全部 (${data?.total_tools ?? 0})` }].concat(
      categories.map((c) => ({ key: c.key, label: `${c.name} (${c.tools?.length || 0})` }))
    ),
    [categories, data]
  )

  const visibleCategories = useMemo(() => {
    const kw = query.trim().toLowerCase()
    const matchTool = (tool) => {
      if (!kw) return true
      const params = Object.entries(tool.input_schema?.properties || {})
        .map(([name, schema]) => `${name} ${schema?.description || ''}`).join(' ')
      return [tool.name, tool.title, tool.description, params]
        .filter(Boolean).some((v) => String(v).toLowerCase().includes(kw))
    }
    return categories
      .filter((c) => tab === 'all' || c.key === tab)
      .map((c) => ({ ...c, tools: (c.tools || []).filter(matchTool) }))
      .filter((c) => c.tools.length > 0)
  }, [categories, tab, query])

  const matchedCount = visibleCategories.reduce((sum, c) => sum + c.tools.length, 0)

  const clientConfig = data ? JSON.stringify({
    mcpServers: {
      izone: {
        type: 'http',
        url: data.endpoint,
        headers: { Authorization: 'Bearer <IZONE_MCP_TOKEN>' },
      },
    },
  }, null, 2) : ''

  const rpcExample = data ? `# 初始化
curl -X POST '${data.endpoint}' \\
  -H 'Authorization: Bearer <IZONE_MCP_TOKEN>' \\
  -H 'Content-Type: application/json' \\
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"${data.protocol_version}","capabilities":{},"clientInfo":{"name":"demo","version":"1.0.0"}}}'

# 列出全部工具
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}

# 调用工具（例如获取文章列表）
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_articles","arguments":{"page":1,"page_size":10}}}` : ''

  return (
    <PageContainer
      title="MCP 对接"
      subTitle="Model Context Protocol 服务对接说明与工具分类列表"
      extra={<Tag color="purple">{data?.total_tools ?? 0} 个工具</Tag>}
    >
      <Spin spinning={loading}>
        {data && (
          <>
            <Card className="docs-hero-card" title="对接方式">
              <Alert
                type={data.token_configured ? 'success' : 'warning'}
                showIcon
                style={{ marginBottom: 16 }}
                message={data.token_configured
                  ? '服务端已配置 IZONE_MCP_TOKEN，可直接使用 Bearer Token 方式对接。'
                  : '服务端尚未配置 IZONE_MCP_TOKEN：当前仅支持携带管理后台登录 Cookie 调用；在服务端环境变量中设置 IZONE_MCP_TOKEN 后即可使用 Bearer Token。'}
              />
              <div className="docs-connection-grid">
                <div className="docs-info-item docs-info-item--wide">
                  <span className="docs-info-label">MCP 服务地址</span>
                  <Typography.Text code copyable={{ text: data.endpoint }}>{data.endpoint}</Typography.Text>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">传输方式</span>
                  <span>{data.transport}（仅 {data.method}，无 SSE 长连接）</span>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">协议版本</span>
                  <Typography.Text code>{data.protocol_version}</Typography.Text>
                  <span className="docs-info-hint">兼容 2024-11-05 / 2025-03-26 / 2025-06-18</span>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">工具数量</span>
                  <span>{data.total_tools} 个（只读 {data.read_only_tools} · 写入 {data.write_tools}）</span>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">支持方法</span>
                  <span>{data.methods.map((m) => <Typography.Text key={m} code style={{ marginRight: 4 }}>{m}</Typography.Text>)}</span>
                </div>
                <div className="docs-info-item docs-info-item--wide">
                  <span className="docs-info-label">认证方式</span>
                  <ul className="docs-auth-list">
                    {data.auth_methods.map((m) => <li key={m}>{m}</li>)}
                  </ul>
                </div>
              </div>
              <div className="docs-example-grid">
                <CodeBlock title="MCP 客户端配置示例" code={clientConfig} />
                <CodeBlock title="JSON-RPC 2.0 调用示例" code={rpcExample} />
              </div>
            </Card>

            <Card className="docs-list-card" title="MCP 工具列表">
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
                  placeholder="搜索工具名称、说明或参数…"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  style={{ width: 280, maxWidth: '100%' }}
                />
              </div>

              {matchedCount === 0 ? (
                <Empty description="没有匹配的工具" />
              ) : (
                visibleCategories.map((category) => (
                  <section key={category.key} className="docs-category">
                    <div className="docs-category__head">
                      <h3>{category.name}</h3>
                      <span className="docs-category__count">{category.tools.length} 个工具</span>
                    </div>
                    <div className="docs-endpoint-list">
                      {category.tools.map((tool) => {
                        const props = Object.entries(tool.input_schema?.properties || {})
                        const required = new Set(tool.input_schema?.required || [])
                        return (
                          <div key={tool.name} className="docs-endpoint docs-tool-card">
                            <div className="docs-endpoint__head">
                              <code className="docs-path">{tool.name}</code>
                              <span className="docs-endpoint__summary">{tool.title}</span>
                              <Tag className="docs-auth-tag" color={tool.read_only ? 'green' : 'orange'}>
                                {tool.read_only ? '只读' : '写入'}
                              </Tag>
                            </div>
                            <p className="docs-desc">{tool.description}</p>
                            {props.length > 0 && (
                              <div className="docs-params">
                                {props.map(([name, schema]) => (
                                  <div key={name} className="docs-param">
                                    <code>{name}</code>
                                    {required.has(name) && <span className="docs-req">必填</span>}
                                    <span className="docs-param-type">
                                      {Array.isArray(schema?.type) ? schema.type.join(' | ') : schema?.type}
                                    </span>
                                    <span>{schema?.description}</span>
                                  </div>
                                ))}
                              </div>
                            )}
                          </div>
                        )
                      })}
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
