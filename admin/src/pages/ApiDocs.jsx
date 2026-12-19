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

  const openapiURL = data?.openapi_spec_url || `${data?.site_url || window.location.origin}/openapi.json`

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
                  <Typography.Text code copyable={{ text: openapiURL }}>GET {openapiURL}</Typography.Text>
                  <span className="docs-info-hint">面向 AI Agent 的机器可读接口描述，包含全部接口的请求参数、请求体字段、响应结构与字段说明</span>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">访问令牌认证</span>
                  <Typography.Text code>Authorization: Bearer &lt;访问令牌&gt;</Typography.Text>
                  <span className="docs-info-hint">在管理后台「开发与对接 → 访问令牌」页面创建，支持设置过期时间、轮换与吊销</span>
                </div>
                <div className="docs-info-item">
                  <span className="docs-info-label">令牌角色权限</span>
                  <span>只读：仅可调用只读接口；管理：可调用全部接口（含写入与令牌管理）</span>
                </div>
                <div className="docs-info-item docs-info-item--wide">
                  <span className="docs-info-label">认证说明</span>
                  <span>{data.auth}</span>
                </div>
              </div>
              <div className="docs-example-grid">
                <CodeBlock
                  title="访问令牌方式（接口集成）"
                  code={`# 在管理后台「开发与对接 → 访问令牌」创建只读/管理令牌后使用
# 只读令牌仅可调用标记为「只读」的接口，管理令牌可调用全部接口
curl '${data.base_url}/admin/articles?page=1&page_size=20' \\
  -H 'Authorization: Bearer <YOUR_API_TOKEN>'

# 上传图片到当前配置的图床，返回 url 与 markdown
curl -X POST '${data.base_url}/admin/upload' \\
  -H 'Authorization: Bearer <YOUR_API_TOKEN>' \\
  -F 'file=@cover.png'`}
                />
                <CodeBlock
                  title="令牌管理（创建 / 轮换 / 吊销）"
                  code={`# 创建管理/只读令牌（需要管理角色令牌）
curl -X POST '${data.base_url}/admin/tokens' \\
  -H 'Authorization: Bearer <ADMIN_TOKEN>' \\
  -H 'Content-Type: application/json' \\
  -d '{"name":"自动化脚本","role":"admin","expires_in_days":30}'

# 轮换 token（旧令牌立即失效，返回新明文）与吊销
curl -X POST '${data.base_url}/admin/tokens/1/rotate' \\
  -H 'Authorization: Bearer <ADMIN_TOKEN>'
curl -X POST '${data.base_url}/admin/tokens/1/revoke' \\
  -H 'Authorization: Bearer <ADMIN_TOKEN>'`}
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
