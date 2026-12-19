import { useCallback, useEffect, useState } from 'react'
import {
  Alert, App as AntdApp, Button, Card, Col, Form, Input, Row, Select, Spin, Switch, Typography, Upload,
} from 'antd'
import { CloudUploadOutlined, SaveOutlined, UploadOutlined } from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'

const PROVIDERS = [
  { label: '本地存储', value: 'local' },
  { label: 'S3 兼容对象存储', value: 's3' },
  { label: 'GitHub 仓库图床', value: 'github' },
  { label: '自定义上传接口', value: 'custom' },
]

const DEFAULT_VALUES = {
  provider: 'local',
  region: 'us-east-1',
  path_prefix: 'images',
  force_path_style: true,
  branch: 'main',
  api_base: 'https://api.github.com',
  file_field: 'file',
  response_url_path: 'url',
}

export default function ImageHost() {
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [provider, setProvider] = useState('local')
  const [hasSecret, setHasSecret] = useState(false)
  const [savedProvider, setSavedProvider] = useState('local')
  const [updatedAt, setUpdatedAt] = useState('')
  const [testResult, setTestResult] = useState(null)
  const [testing, setTesting] = useState(false)

  const applyResponse = (res) => {
    const cfg = res?.config || {}
    const headers = cfg.headers && typeof cfg.headers === 'object' ? cfg.headers : {}
    setProvider(res?.provider || 'local')
    setSavedProvider(res?.provider || 'local')
    setHasSecret(Boolean(res?.has_secret))
    setUpdatedAt(res?.updated_at || '')
    form.setFieldsValue({
      provider: res?.provider || 'local',
      endpoint: cfg.endpoint || '',
      region: cfg.region || 'us-east-1',
      bucket: cfg.bucket || '',
      access_key: cfg.access_key || '',
      secret_key: '',
      public_base_url: cfg.public_base_url || '',
      path_prefix: cfg.path_prefix || 'images',
      force_path_style: cfg.force_path_style !== undefined ? Boolean(cfg.force_path_style) : true,
      owner: cfg.owner || '',
      repo: cfg.repo || '',
      branch: cfg.branch || 'main',
      token: '',
      custom_url: cfg.custom_url || '',
      api_base: cfg.api_base || 'https://api.github.com',
      upload_url: cfg.upload_url || '',
      file_field: cfg.file_field || 'file',
      response_url_path: cfg.response_url_path || 'url',
      public_url_prefix: cfg.public_url_prefix || '',
      headers_text: headers && Object.keys(headers).length ? JSON.stringify(headers, null, 2) : '',
    })
  }

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await api.get('/admin/image-host')
      applyResponse(res || {})
    } catch (e) {
      message.error(e.message || '加载图床配置失败')
    } finally {
      setLoading(false)
    }
  }, [message])

  useEffect(() => {
    form.setFieldsValue(DEFAULT_VALUES)
    load()
  }, [form, load])

  const buildConfig = (values) => {
    if (provider === 'local') return {}
    if (provider === 's3') {
      return {
        endpoint: (values.endpoint || '').trim(),
        region: (values.region || 'us-east-1').trim(),
        bucket: (values.bucket || '').trim(),
        access_key: (values.access_key || '').trim(),
        secret_key: values.secret_key || '',
        public_base_url: (values.public_base_url || '').trim(),
        path_prefix: (values.path_prefix || 'images').trim(),
        force_path_style: values.force_path_style !== false,
      }
    }
    if (provider === 'github') {
      return {
        owner: (values.owner || '').trim(),
        repo: (values.repo || '').trim(),
        branch: (values.branch || 'main').trim(),
        path_prefix: (values.path_prefix || 'images').trim(),
        token: values.token || '',
        custom_url: (values.custom_url || '').trim(),
        api_base: (values.api_base || 'https://api.github.com').trim(),
      }
    }
    const cfg = {
      upload_url: (values.upload_url || '').trim(),
      file_field: (values.file_field || 'file').trim(),
      response_url_path: (values.response_url_path || 'url').trim(),
      public_url_prefix: (values.public_url_prefix || '').trim(),
    }
    const rawHeaders = (values.headers_text || '').trim()
    if (rawHeaders) {
      let parsed
      try {
        parsed = JSON.parse(rawHeaders)
      } catch {
        throw new Error('自定义请求头必须是合法的 JSON 对象，例如 {"Authorization":"Bearer xxx"}')
      }
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        throw new Error('自定义请求头必须是 JSON 对象')
      }
      cfg.headers = parsed
    } else if (!(hasSecret && savedProvider === provider)) {
      cfg.headers = {}
    }
    return cfg
  }

  const save = async () => {
    let values
    try {
      values = await form.validateFields()
    } catch {
      return
    }
    let config
    try {
      config = buildConfig(values)
    } catch (e) {
      message.error(e.message)
      return
    }
    setSaving(true)
    try {
      const res = await api.put('/admin/image-host', { provider, config })
      applyResponse(res || {})
      message.success('图床配置保存成功')
    } catch (e) {
      message.error(e.message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  const effectiveHasSecret = hasSecret && savedProvider === provider
  const secretPlaceholder = effectiveHasSecret ? '已配置密钥，留空表示保持不变' : '请输入密钥'

  return (
    <PageContainer
      title="图床配置"
      subTitle="配置平台图床，REST API /admin/upload 与 MCP upload_image 将按此配置上传并返回 URL 与 Markdown 链接"
      extra={[
        <Button key="save" type="primary" icon={<SaveOutlined />} loading={saving} onClick={save}>保存配置</Button>,
      ]}
    >
      <Spin spinning={loading}>
        <Card
          title="存储配置"
          extra={updatedAt ? <span style={{ color: 'var(--adm-text-3)', fontSize: 12 }}>最近更新：{updatedAt}</span> : null}
        >
          <Alert
            type="info"
            showIcon
            style={{ marginBottom: 16 }}
            message="上传接口 POST /api/v1/admin/upload 与 MCP 工具 upload_image 会使用当前配置的图床。支持图片格式：png / jpg / jpeg / gif / webp / ico，单张图片不超过 20MB。敏感密钥不会在读取配置时返回明文，留空保存表示保持原值。"
          />
          <Form
            form={form}
            layout="vertical"
            initialValues={DEFAULT_VALUES}
            onFinish={save}
          >
            <Form.Item label="图床提供商" name="provider" rules={[{ required: true, message: '请选择图床提供商' }]}>
              <Select
                options={PROVIDERS}
                onChange={(value) => setProvider(value)}
                style={{ maxWidth: 360 }}
              />
            </Form.Item>

            {provider === 'local' && (
              <Alert
                type="success"
                showIcon
                message="本地存储：图片保存到站点媒体目录 media/upload/YYYY/MM/DD/，通过 /media/... 访问；无需额外配置。"
              />
            )}

            {provider === 's3' && (
              <Row gutter={16}>
                <Col span={24}>
                  <Alert
                    type="info"
                    showIcon
                    style={{ marginBottom: 14 }}
                    message="S3 兼容对象存储：支持 AWS S3、Cloudflare R2、MinIO 等兼容 S3 协议的服务。"
                  />
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="endpoint" label="S3 Endpoint" rules={[{ required: true, whitespace: true, message: '请输入 S3 Endpoint' }]} extra="如 https://s3.us-east-1.amazonaws.com、R2/MinIO 地址">
                    <Input placeholder="https://..." />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="region" label="Region" rules={[{ required: true, whitespace: true, message: '请输入 Region' }]} extra="Cloudflare R2 可填写 auto">
                    <Input placeholder="us-east-1" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="bucket" label="Bucket" rules={[{ required: true, whitespace: true, message: '请输入 Bucket' }]}>
                    <Input placeholder="my-bucket" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="access_key" label="Access Key" rules={[{ required: true, whitespace: true, message: '请输入 Access Key' }]}>
                    <Input placeholder="Access Key ID" autoComplete="off" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="secret_key" label="Secret Key" rules={[{ required: !effectiveHasSecret, whitespace: true, message: '请输入 Secret Key' }]} extra={effectiveHasSecret ? '已配置密钥，留空表示保持不变' : undefined}>
                    <Input.Password placeholder={secretPlaceholder} autoComplete="new-password" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="public_base_url" label="公开访问域名" extra="可选，如 https://cdn.example.com 或同域路径 https://your-domain/cdn；留空则使用 Endpoint/Bucket 地址">
                    <Input placeholder="https://cdn.example.com" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="path_prefix" label="路径前缀" extra="默认 images">
                    <Input placeholder="images" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="force_path_style" label="Path-style URL" valuePropName="checked" extra="MinIO / R2 推荐开启；AWS 部分场景可关闭">
                    <Switch />
                  </Form.Item>
                </Col>
              </Row>
            )}

            {provider === 'github' && (
              <Row gutter={16}>
                <Col span={24}>
                  <Alert
                    type="info"
                    showIcon
                    style={{ marginBottom: 14 }}
                    message="GitHub 仓库图床：通过 GitHub Contents API 将图片提交到指定仓库，需要具备仓库 contents 写权限的 Personal Access Token。"
                  />
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="owner" label="Owner" rules={[{ required: true, whitespace: true, message: '请输入仓库 Owner' }]}>
                    <Input placeholder="例如 Hopetree" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="repo" label="Repo" rules={[{ required: true, whitespace: true, message: '请输入仓库名称' }]}>
                    <Input placeholder="例如 image-bed" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="branch" label="Branch" rules={[{ required: true, whitespace: true, message: '请输入分支' }]}>
                    <Input placeholder="main" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="path_prefix" label="路径前缀" extra="默认 images">
                    <Input placeholder="images" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="token" label="Personal Access Token" rules={[{ required: !effectiveHasSecret, whitespace: true, message: '请输入 GitHub Token' }]} extra={effectiveHasSecret ? '已配置密钥，留空表示保持不变' : '需要仓库 contents 写权限'}>
                    <Input.Password placeholder={secretPlaceholder} autoComplete="new-password" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="custom_url" label="自定义访问域名" extra="可选，需包含仓库路径前缀，如 https://cdn.jsdelivr.net/gh/owner/repo@main；留空使用 raw.githubusercontent.com">
                    <Input placeholder="https://cdn.jsdelivr.net/gh/owner/repo@main" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="api_base" label="GitHub API 地址" extra="默认 https://api.github.com">
                    <Input placeholder="https://api.github.com" />
                  </Form.Item>
                </Col>
              </Row>
            )}

            {provider === 'custom' && (
              <Row gutter={16}>
                <Col span={24}>
                  <Alert
                    type="info"
                    showIcon
                    style={{ marginBottom: 14 }}
                    message="自定义上传接口：向配置的地址发送 POST multipart/form-data 请求，并从返回的 JSON 响应中读取图片 URL。"
                  />
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="upload_url" label="上传接口地址" rules={[{ required: true, whitespace: true, message: '请输入上传接口地址' }]} extra="POST multipart/form-data，服务端返回 JSON">
                    <Input placeholder="https://example.com/api/upload" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="file_field" label="文件字段名" extra="默认 file">
                    <Input placeholder="file" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="response_url_path" label="响应 URL 路径" extra="JSON 点路径，默认 url，如 data.url">
                    <Input placeholder="url" />
                  </Form.Item>
                </Col>
                <Col xs={24} md={12}>
                  <Form.Item name="public_url_prefix" label="公开 URL 前缀" extra="可选，当接口返回相对路径时拼接此前缀">
                    <Input placeholder="https://cdn.example.com" />
                  </Form.Item>
                </Col>
                <Col span={24}>
                  <Form.Item
                    name="headers_text"
                    label="自定义请求头"
                    extra={effectiveHasSecret ? '已配置请求头，留空表示保持原值' : '可选，JSON 对象，例如 {"Authorization": "Bearer xxx"}'}
                  >
                    <Input.TextArea rows={3} placeholder={'{\n  "Authorization": "Bearer xxx"\n}'} />
                  </Form.Item>
                </Col>
              </Row>
            )}
          </Form>
        </Card>

        <Card title="上传测试" style={{ marginTop: 16 }}>
          <p style={{ marginTop: 0, color: 'var(--adm-text-3)', fontSize: 13 }}>
            使用已保存的图床配置上传一张图片，验证配置是否可用，并查看返回的直接 URL 与 Markdown 链接。
          </p>
          <Upload
            accept="image/*"
            showUploadList={false}
            customRequest={async ({ file, onSuccess, onError }) => {
              setTesting(true)
              try {
                const res = await api.upload(file)
                setTestResult(res)
                message.success('测试上传成功')
                onSuccess?.(res)
              } catch (e) {
                message.error(e.message || '测试上传失败')
                onError?.(e)
              } finally {
                setTesting(false)
              }
            }}
          >
            <Button icon={<UploadOutlined />} loading={testing}>选择图片测试上传</Button>
          </Upload>
          {testResult ? (
            <div className="image-host-test-result">
              <div><span>Provider</span><Typography.Text code>{testResult.provider}</Typography.Text></div>
              <div><span>URL</span><Typography.Text code copyable>{testResult.url}</Typography.Text></div>
              <div><span>Markdown</span><Typography.Text code copyable>{testResult.markdown}</Typography.Text></div>
            </div>
          ) : null}
        </Card>
      </Spin>
    </PageContainer>
  )
}
