import { useEffect, useMemo, useState } from 'react'
import { App as AntdApp, Card, Spin, Tag, Typography } from 'antd'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import CodeBlock from '../components/CodeBlock'
import CapabilityList from '../components/CapabilityList'

export default function McpDocs() {
  const { message } = AntdApp.useApp()
  const [data, setData] = useState(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    api.get('/admin/docs/mcp')
      .then((res) => setData(res || null))
      .catch((e) => message.error(e.message || '加载 MCP 文档失败'))
      .finally(() => setLoading(false))
  }, [])

  const capabilities = useMemo(() => {
    const items = []
    for (const category of data?.categories || []) {
      for (const tool of category.tools || []) {
        items.push({
          key: tool.name,
          name: tool.name,
          subtitle: tool.title,
          categoryKey: category.key,
          categoryName: category.name,
          usage: tool.description,
          permission: tool.permission || (tool.read_only ? '只读' : '写入'),
          minRole: tool.min_role || (tool.read_only ? '只读' : '管理'),
        })
      }
    }
    return items
  }, [data])

  const capabilityCategories = useMemo(
    () => (data?.categories || []).map((c) => ({ key: c.key, name: c.name })),
    [data]
  )

  const clientConfig = data ? JSON.stringify({
    mcpServers: {
      izone: {
        type: 'http',
        url: data.endpoint,
        headers: { Authorization: 'Bearer <YOUR_API_TOKEN>' },
      },
    },
  }, null, 2) : ''

  const rpcExample = data ? `# 初始化
curl -X POST '${data.endpoint}' \\
  -H 'Authorization: Bearer <YOUR_API_TOKEN>' \\
  -H 'Content-Type: application/json' \\
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"${data.protocol_version}","capabilities":{},"clientInfo":{"name":"demo","version":"1.0.0"}}}'

# 列出当前令牌可见的工具（只读令牌仅返回只读工具）
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}

# 调用工具（例如获取文章列表）
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"list_articles","arguments":{"page":1,"page_size":10}}}` : ''

  return (
    <PageContainer
      title="MCP 对接"
      subTitle="Model Context Protocol 服务对接说明与分类能力清单"
      extra={<Tag color="purple">{data?.total_tools ?? 0} 个工具</Tag>}
    >
      <Spin spinning={loading}>
        {data && (
          <>
            <Card className="docs-hero-card" title="对接方式">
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

            <CapabilityList
              title="能力清单"
              nameLabel="工具"
              note="这里展示全部 MCP 能力；MCP tools/list 会按 Token 角色过滤。只读 Token 只能查询，管理 Token 可执行写入操作。需要写入时，请在管理后台「开发与对接 → 访问令牌」创建管理角色令牌，并设置合适的过期时间。令牌明文仅在创建时显示一次，请妥善保存。"
              categories={capabilityCategories}
              items={capabilities}
            />
          </>
        )}
      </Spin>
    </PageContainer>
  )
}
