import { useEffect, useMemo, useState } from 'react'
import {
  App as AntdApp, Button, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Switch, Tag,
} from 'antd'
import { BookOutlined, GlobalOutlined, PictureOutlined, PlusOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons'
import { PageContainer, ProTable } from '@ant-design/pro-components'
import { api } from '../api'
import ImageInput from '../components/ImageInput'
import ResourceThumb from '../components/ResourceThumb'
import { crudConfigs } from '../crudConfigs'

function compareValue(a, b) {
  if (typeof a === 'number' && typeof b === 'number') return a - b
  if (typeof a === 'boolean' && typeof b === 'boolean') return Number(a) - Number(b)
  return String(a ?? '').localeCompare(String(b ?? ''), 'zh-CN')
}

export default function CrudPage({ configKey }) {
  const config = crudConfigs[configKey]
  const { message } = AntdApp.useApp()
  const [form] = Form.useForm()
  const [rows, setRows] = useState([])
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState(null)
  const [saving, setSaving] = useState(false)
  const [optionsMap, setOptionsMap] = useState({})
  const [keyword, setKeyword] = useState('')
  const [filterValues, setFilterValues] = useState({})
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)

  const loadData = async () => {
    setLoading(true)
    try {
      const data = await api.get(`/admin/${config.resource}`)
      setRows(Array.isArray(data) ? data : [])
    } catch (e) {
      message.error(e.message || '加载失败')
    } finally {
      setLoading(false)
    }
  }

  const loadOptions = async () => {
    const map = {}
    const optionFields = [...config.fields, ...(config.filters || [])]
    for (const f of optionFields) {
      if (f.optionsFrom?.resource) {
        const res = f.optionsFrom.resource
        if (!map[res]) {
          try { map[res] = await api.get(`/admin/${res}`) } catch { map[res] = [] }
        }
      }
    }
    setOptionsMap(map)
    return map
  }

  useEffect(() => {
    setOpen(false)
    setEditing(null)
    setKeyword('')
    setFilterValues({})
    setPage(1)
    setPageSize(10)
    form.resetFields()
    setRows([])
    loadData()
    loadOptions()
  }, [configKey])

  const getSelectOptions = (field) => {
    if (field.options) return field.options
    if (field.optionsFrom) {
      const list = optionsMap[field.optionsFrom.resource] || []
      return list.map((it) => ({ value: it[field.optionsFrom.value], label: it[field.optionsFrom.label] }))
    }
    return []
  }

  const hasActiveFilter = Boolean(keyword.trim()) || Object.values(filterValues).some((v) => v !== undefined && v !== null && v !== '')

  const filteredRows = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    return rows.filter((row) => {
      if (kw) {
        const hit = Object.values(row).some((v) => v != null && String(v).toLowerCase().includes(kw))
        if (!hit) return false
      }
      for (const [field, val] of Object.entries(filterValues)) {
        if (val === undefined || val === null || val === '') continue
        if (String(row[field]) !== String(val)) return false
      }
      return true
    })
  }, [rows, keyword, filterValues])

  const resetFilters = () => {
    setKeyword('')
    setFilterValues({})
    setPage(1)
  }

  const openCreate = async () => {
    const map = await loadOptions()
    form.resetFields()
    const defaults = { ...(config.defaults || {}) }
    for (const f of config.fields) {
      if (f.type === 'select' && f.optionsFrom) {
        if (defaults[f.name] === undefined || defaults[f.name] === '' || defaults[f.name] === null) {
          const list = map[f.optionsFrom.resource] || []
          if (list.length) defaults[f.name] = list[0][f.optionsFrom.value]
        }
      }
    }
    form.setFieldsValue(defaults)
    setEditing(null)
    setOpen(true)
  }

  const openEdit = async (record) => {
    await loadOptions()
    form.resetFields()
    form.setFieldsValue({ ...(config.defaults || {}), ...record })
    setEditing(record)
    setOpen(true)
  }

  const handleSubmit = async (values) => {
    const payload = {}
    for (const f of config.fields) {
      let v = values[f.name]
      if (f.type === 'number') {
        v = v === '' || v == null ? 0 : Number(v)
      } else if (f.type === 'switch') {
        v = !!v
      } else if (f.type === 'select' && f.valueType === 'number') {
        v = v === '' || v == null ? 0 : Number(v)
      } else if (v == null) {
        v = ''
      }
      payload[f.name] = v
    }
    setSaving(true)
    try {
      if (editing) {
        await api.put(`/admin/${config.resource}/${editing.id}`, payload)
      } else {
        await api.post(`/admin/${config.resource}`, payload)
      }
      message.success('保存成功')
      setOpen(false)
      await loadData()
    } catch (e) {
      message.error(e.message || '保存失败')
    } finally {
      setSaving(false)
    }
  }

  const handleDelete = async (record) => {
    try {
      await api.del(`/admin/${config.resource}/${record.id}`)
      message.success('删除成功')
      await loadData()
    } catch (e) {
      message.error(e.message || '删除失败')
    }
  }

  const handleQuickToggle = async (record, checked) => {
    const field = config.quickToggle?.field
    if (!field) return
    try {
      await api.put(`/admin/${config.resource}/${record.id}`, { ...record, [field]: checked })
      message.success('状态已更新')
      await loadData()
    } catch (e) {
      message.error(e.message || '更新失败')
    }
  }

  const renderField = (field) => {
    switch (field.type) {
      case 'textarea':
        return <Input.TextArea rows={field.rows || 4} placeholder={`请输入${field.label}`} />
      case 'number':
        return <InputNumber style={{ width: '100%' }} />
      case 'switch':
        return <Switch checkedChildren="是" unCheckedChildren="否" />
      case 'select':
        return (
          <Select
            options={getSelectOptions(field)}
            placeholder="请选择"
            allowClear={!field.required}
            showSearch
            optionFilterProp="label"
          />
        )
      case 'image':
        return <ImageInput />
      default:
        return <Input placeholder={`请输入${field.label}`} maxLength={field.maxLength} />
    }
  }

  const columns = [
    ...config.columns.map((col) => ({
      title: col.title,
      dataIndex: col.dataIndex,
      width: config.quickToggle?.field === col.dataIndex ? (col.width || 100) : col.width,
      ellipsis: Boolean(col.ellipsis),
      sorter: (a, b) => compareValue(a[col.dataIndex], b[col.dataIndex]),
      render: (val, record) => {
        if (config.quickToggle?.field === col.dataIndex) {
          return (
            <Switch
              size="small"
              checked={!!val}
              checkedChildren={config.quickToggle.activeText}
              unCheckedChildren={config.quickToggle.inactiveText}
              onChange={(checked) => handleQuickToggle(record, checked)}
            />
          )
        }
        if (col.image) {
          const icons = { book: <BookOutlined />, global: <GlobalOutlined />, picture: <PictureOutlined /> }
          return (
            <ResourceThumb
              src={val}
              alt={record.name || col.title}
              width={36}
              height={36}
              preview
              icon={icons[col.fallbackIcon] || icons.picture}
            />
          )
        }
        if (col.bool) {
          return <Tag color={val ? 'green' : 'default'}>{val ? '是' : '否'}</Tag>
        }
        if (col.tags) {
          const tags = Array.isArray(val) ? val : String(val || '').split(',').map((t) => t.trim()).filter(Boolean)
          return tags.length ? tags.map((t) => <Tag key={t}>{t}</Tag>) : '-'
        }
        return val ?? '-'
      },
    })),
    {
      title: '操作',
      valueType: 'option',
      width: 130,
      fixed: 'right',
      render: (_, record) => (
        <Space size={4}>
          <Button type="link" size="small" style={{ padding: 0 }} onClick={() => openEdit(record)}>编辑</Button>
          <Popconfirm title="确定删除这条记录吗？" onConfirm={() => handleDelete(record)}>
            <Button type="link" size="small" danger style={{ padding: 0 }}>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <PageContainer title={config.title}>
      <ProTable
        rowKey="id"
        columns={columns}
        dataSource={filteredRows}
        loading={loading}
        search={false}
        options={{ density: false, fullScreen: false, setting: false, reload: false }}
        pagination={{
          current: page,
          pageSize,
          showSizeChanger: true,
          pageSizeOptions: ['10', '20', '50'],
          showTotal: (t, range) => `第 ${range[0]}-${range[1]} 条 / 共 ${t} 条`,
          onChange: (p, ps) => {
            if (ps !== pageSize) {
              setPageSize(ps)
              setPage(1)
            } else {
              setPage(p)
            }
          },
        }}
        locale={{ emptyText: hasActiveFilter ? '没有匹配的记录' : '暂无数据' }}
        scroll={{ x: 'max-content' }}
        headerTitle={(
          <Space wrap size={8}>
            <Input
              allowClear
              prefix={<SearchOutlined style={{ color: 'var(--adm-text-3)' }} />}
              placeholder="搜索"
              value={keyword}
              onChange={(e) => { setKeyword(e.target.value); setPage(1) }}
              style={{ width: 200 }}
            />
            {(config.filters || []).map((f) => (
              <Select
                key={f.field}
                allowClear
                placeholder={f.label}
                options={getSelectOptions(f)}
                value={filterValues[f.field]}
                onChange={(val) => {
                  setFilterValues((prev) => ({ ...prev, [f.field]: val }))
                  setPage(1)
                }}
                style={{ width: f.width || 140 }}
                showSearch
                optionFilterProp="label"
              />
            ))}
            {hasActiveFilter ? (
              <Button type="link" size="small" onClick={resetFilters} style={{ paddingInline: 4 }}>重置</Button>
            ) : null}
          </Space>
        )}
        toolBarRender={() => [
          <Button key="refresh" icon={<ReloadOutlined />} onClick={loadData} loading={loading}>刷新</Button>,
          <Button key="add" type="primary" icon={<PlusOutlined />} onClick={openCreate}>新增</Button>,
        ]}
      />
      <Modal
        title={`${editing ? '编辑' : '新增'}${config.title}`}
        open={open}
        onOk={() => form.submit()}
        onCancel={() => setOpen(false)}
        confirmLoading={saving}
        width={720}
        forceRender
        okText="保存"
        cancelText="取消"
      >
        <Form form={form} layout="vertical" onFinish={handleSubmit} requiredMark>
          <div className="crud-form-grid">
            {config.fields.map((f) => (
              <Form.Item
                key={f.name}
                name={f.name}
                label={f.label}
                rules={f.required ? [{ required: true, message: `请填写${f.label}` }] : []}
                valuePropName={f.type === 'switch' ? 'checked' : 'value'}
                extra={f.hint}
                style={{ gridColumn: f.full || f.type === 'textarea' || f.type === 'image' ? '1 / -1' : undefined }}
              >
                {renderField(f)}
              </Form.Item>
            ))}
          </div>
        </Form>
      </Modal>
    </PageContainer>
  )
}
