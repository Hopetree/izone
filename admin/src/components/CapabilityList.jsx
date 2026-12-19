import { useEffect, useMemo, useState } from 'react'
import { Card, Empty, Input, Table, Tag } from 'antd'
import { SearchOutlined } from '@ant-design/icons'

const PERMISSION_COLORS = { 只读: 'blue', 写入: 'orange' }
const METHOD_COLORS = { GET: 'blue', POST: 'green', PUT: 'orange', DELETE: 'red', PATCH: 'purple' }

function useIsMobile() {
  const [isMobile, setIsMobile] = useState(() => (
    typeof window !== 'undefined' && window.matchMedia('(max-width: 767px)').matches
  ))
  useEffect(() => {
    const media = window.matchMedia('(max-width: 767px)')
    const onChange = (e) => setIsMobile(e.matches)
    if (media.addEventListener) media.addEventListener('change', onChange)
    else media.addListener(onChange)
    return () => {
      if (media.removeEventListener) media.removeEventListener('change', onChange)
      else media.removeListener(onChange)
    }
  }, [])
  return isMobile
}

export default function CapabilityList({ title = '能力清单', note, nameLabel = '能力', categories = [], items = [] }) {
  const [activeCategory, setActiveCategory] = useState('all')
  const [categoryQuery, setCategoryQuery] = useState('')
  const isMobile = useIsMobile()

  const categoryMap = useMemo(() => {
    const map = new Map()
    for (const cat of categories) map.set(cat.key, { key: cat.key, name: cat.name, count: 0 })
    for (const item of items) {
      if (!map.has(item.categoryKey)) map.set(item.categoryKey, { key: item.categoryKey, name: item.categoryName, count: 0 })
      map.get(item.categoryKey).count += 1
    }
    return Array.from(map.values())
  }, [categories, items])

  const filteredCategories = useMemo(() => {
    const q = categoryQuery.trim().toLowerCase()
    if (!q) return categoryMap
    return categoryMap.filter((c) => c.name.toLowerCase().includes(q))
  }, [categoryMap, categoryQuery])

  const filteredItems = useMemo(
    () => items.filter((item) => activeCategory === 'all' || item.categoryKey === activeCategory),
    [items, activeCategory]
  )

  const columns = [
    {
      title: nameLabel,
      dataIndex: 'name',
      width: 240,
      render: (_, item) => (
        <div className="cap-name">
          <div className="cap-name__top">
            {item.method ? <Tag color={METHOD_COLORS[item.method] || 'default'} className="cap-method">{item.method}</Tag> : null}
            <code className="cap-name__code">{item.name}</code>
          </div>
          {item.subtitle ? <span className="cap-name__sub">{item.subtitle}</span> : null}
        </div>
      ),
    },
    {
      title: '分类',
      dataIndex: 'categoryName',
      width: 100,
    },
    {
      title: '用途',
      dataIndex: 'usage',
      render: (v) => <span className="cap-usage">{v}</span>,
    },
    {
      title: '权限',
      dataIndex: 'permission',
      width: 78,
      render: (v) => <Tag color={PERMISSION_COLORS[v] || 'default'}>{v}</Tag>,
    },
    {
      title: '最低角色',
      dataIndex: 'minRole',
      width: 84,
      render: (v) => <span className="cap-min-role">{v}</span>,
    },
  ]

  return (
    <Card className="cap-card" title={<span>{title} <span className="cap-count">({items.length})</span></span>}>
      {note ? (
        <div className="cap-note">
          <span className="cap-note__icon">i</span>
          <span>{note}</span>
        </div>
      ) : null}
      <div className="cap-layout">
        <aside className="cap-sidebar">
          <div className="cap-sidebar__title">分类</div>
          <Input
            allowClear
            prefix={<SearchOutlined />}
            placeholder="搜索分类"
            value={categoryQuery}
            onChange={(e) => setCategoryQuery(e.target.value)}
          />
          <div className="cap-cats">
            <button
              type="button"
              className={`cap-cat ${activeCategory === 'all' ? 'is-active' : ''}`}
              onClick={() => setActiveCategory('all')}
            >
              <span>全部能力</span>
              <em>{items.length}</em>
            </button>
            {filteredCategories.map((cat) => (
              <button
                key={cat.key}
                type="button"
                className={`cap-cat ${activeCategory === cat.key ? 'is-active' : ''}`}
                onClick={() => setActiveCategory(cat.key)}
              >
                <span>{cat.name}</span>
                <em>{cat.count}</em>
              </button>
            ))}
            {filteredCategories.length === 0 ? <div className="cap-cats__empty">未找到分类</div> : null}
          </div>
        </aside>
        <div className="cap-main">
          {isMobile ? (
            filteredItems.length ? (
              <div className="cap-mobile-list">
                {filteredItems.map((item) => (
                  <article key={item.key} className="cap-mobile-card">
                    <div className="cap-mobile-card__top">
                      {item.method ? (
                        <Tag color={METHOD_COLORS[item.method] || 'default'} className="cap-method">{item.method}</Tag>
                      ) : null}
                      <code className="cap-name__code">{item.name}</code>
                      <Tag color={PERMISSION_COLORS[item.permission] || 'default'} className="cap-mobile-card__perm">{item.permission}</Tag>
                    </div>
                    {item.subtitle ? <div className="cap-mobile-card__title">{item.subtitle}</div> : null}
                    <div className="cap-mobile-card__meta">
                      <span>{item.categoryName}</span>
                      <span>最低角色：{item.minRole}</span>
                    </div>
                    <p className="cap-mobile-card__desc">{item.usage}</p>
                  </article>
                ))}
              </div>
            ) : (
              <Empty description="当前分类下暂无能力" />
            )
          ) : (
            <Table
              className="cap-table"
              rowKey="key"
              columns={columns}
              dataSource={filteredItems}
              pagination={false}
              size="middle"
              scroll={{ x: 780, y: 560 }}
              locale={{ emptyText: <Empty description="当前分类下暂无能力" /> }}
            />
          )}
        </div>
      </div>
    </Card>
  )
}
