import { useEffect, useMemo, useState } from 'react'
import { App as AntdApp, Card, Spin, Tag, Typography } from 'antd'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import CodeBlock from '../components/CodeBlock'
import CapabilityList from '../components/CapabilityList'

export default function ApiDocs() {
  const { message } = AntdApp.useApp()
  const [data, setData] = useState(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    api.get('/admin/docs/api')
      .then((res) => setData(res || null))
      .catch((e) => message.error(e.message || '加载接口文档失败'))
      .finally(() => setLoading(false))
  }, [])

  const capabilities = useMemo(() => {
    const items = []
    for (const category of data?.categories || []) {
      for (const ep of category.endpoints || []) {
        items.push({
          key: `${ep.method} ${ep.path}`,
          name: ep.path,
          subtitle: ep.summary,
          method: ep.method,
          categoryKey: category.key,
          categoryName: category.name,
          usage: ep.description || ep.summary,
          permission: ep.permission || (ep.method === 'GET' ? '只读' : '写入'),
          minRole: ep.min_role || (ep.method === 'GET' ? '只读' : '管理'),
        })
      }
    }
    return items
  }, [data])

  const capabilityCategories = useMemo(
    () => (data?.categories || []).map((c) => ({ key: c.key, name: c.name })),
    [data]
  )

  return (
    <PageContainer
      title="接口文档"
      subTitle="平台 REST API 对接说明与分类能力清单"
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
                <div className="docs-info-item docs-info-item--wide">
                  <span className="docs-info-label">AI Agent 读取入口（OpenAPI 3.0 JSON）</span>
                  <Typography.Text code copyable={{ text: data.openapi_spec_url }}>GET {data.openapi_spec_url}</Typography.Text>
                  <span className="docs-info-hint">面向 AI Agent 的机器可读接口描述，包含全部接口的请求参数、请求体字段、响应结构与字段说明</span>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">登录接口</span>
                  <Typography.Text code copyable={{ text: `${data.base_url}/admin/login` }}>POST {data.base_url}/admin/login</Typography.Text>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">管理后台 Cookie</span>
                  <Typography.Text code>{data.cookie_name}</Typography.Text>
                  <span className="docs-info-hint">HttpOnly，30 天有效；仅用于后台登录态</span>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">访问令牌认证</span>
                  <Typography.Text code>Authorization: Bearer &lt;访问令牌&gt;</Typography.Text>
                  <span className="docs-info-hint">在管理后台「访问令牌」页面创建，支持设置过期时间</span>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">令牌角色</span>
                  <span>只读：仅可调用只读接口；管理：可调用全部接口（含写入与令牌管理）</span>
                </div>
                <div className="docs-info-item docs-info-item--wide">
                  <span className="docs-info-label">认证说明</span>
                  <span>{data.auth}</span>
                </div>
              </div>
              <div className="docs-example-grid">
                <CodeBlock
                  title="Cookie 方式（管理后台会话）"
                  code={`# 1. 登录并保存 Cookie
curl -i -c cookie.txt -X POST '${data.base_url}/admin/login' \\
  -H 'Content-Type: application/json' \\
  -d '{"username":"admin","password":"your-password"}'

# 2. 携带 Cookie 调用管理接口
curl -b cookie.txt '${data.base_url}/admin/articles?page=1&page_size=20'`}
                />
                <CodeBlock
                  title="访问令牌方式（推荐用于接口集成）"
                  code={`# 在管理后台「访问令牌」创建只读/管理令牌后使用
# 只读令牌仅可调用标记为「只读」的接口，管理令牌可调用全部接口
curl '${data.base_url}/admin/articles?page=1&page_size=20' \\
  -H 'Authorization: Bearer <YOUR_API_TOKEN>'

# 创建管理令牌（需要管理员 Cookie 或管理角色令牌）
curl -X POST '${data.base_url}/admin/tokens' \\
  -H 'Authorization: Bearer <ADMIN_TOKEN>' \\
  -H 'Content-Type: application/json' \\
  -d '{"name":"自动化脚本","role":"admin","expires_in_days":30}'`}
                />
              </div>
            </Card>

            <CapabilityList
              title="能力清单"
              nameLabel="接口"
              note="这里展示平台全部接口能力。接口与 MCP 共用访问令牌体系：只读令牌仅可调用只读接口，管理令牌可调用全部接口。需要执行写入或管理操作时，请在管理后台「访问令牌」页面创建带管理角色且设置过期时间的令牌。"
              categories={capabilityCategories}
              items={capabilities}
            />
          </>
        )}
      </Spin>
    </PageContainer>
  )
}
