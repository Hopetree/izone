import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  App as AntdApp, Button, Card, Empty, Form, Input, InputNumber, Modal, Segmented, Select, Space, Switch, Table, Tooltip,
} from 'antd'
import {
  CompassOutlined, DeleteOutlined, EditOutlined, ExportOutlined, EyeOutlined, HolderOutlined, PlusOutlined, ReloadOutlined,
  SearchOutlined, SettingOutlined, StarFilled, StarOutlined,
} from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { api } from '../api'
import { mediaUrl } from '../utils'
import ImageInput from '../components/ImageInput'

const ICON_PALETTE = ['#0ea5e9', '#4f46e5', '#059669', '#d97706', '#e11d48', '#7c3aed', '#0d9488', '#ea580c', '#2563eb', '#475569', '#0891b2', '#be185d']
const COLOR_RE = /^#[0-9a-fA-F]{6}$/

function hashColor(name) {
  const s = String(name || '')
  let hash = 0
  for (let i = 0; i < s.length; i += 1) hash = (hash * 31 + s.charCodeAt(i)) >>> 0
  return ICON_PALETTE[hash % ICON_PALETTE.length]
}

function singleMonogram(word) {
  const chars = Array.from(word)
  if (!chars.length) return '?'
  if (/^[A-Za-z0-9]/.test(chars[0])) {
    const uppers = chars.filter((ch) => /[A-Z]/.test(ch))
    if (uppers.length >= 2) return (uppers[0] + uppers[1]).toUpperCase()
    const letters = chars.filter((ch) => /[A-Za-z0-9]/.test(ch)).slice(0, 2).join('')
    return (letters || chars[0]).toUpperCase()
  }
  return chars.slice(0, 2).join('')
}

function monogram(name) {
  const raw = String(name || '').trim()
  if (!raw) return '?'
  const words = raw.split(/\s+/).filter(Boolean)
  if (words.length >= 2) {
    if (/^[A-Z0-9]{2,}$/.test(words[0])) return singleMonogram(words[0])
    const first = Array.from(words[0])[0]
    const second = Array.from(words[1])[0]
    if (/^[A-Za-z0-9]/.test(first) && /^[A-Za-z0-9]/.test(second)) {
      return (first + second).toUpperCase()
    }
    return singleMonogram(words[0])
  }
  return singleMonogram(words[0])
}

function displayDomain(url) {
  try {
    return new URL(url).hostname.replace(/^www\./i, '')
  } catch {
    return String(url || '').replace(/^https?:\/\//i, '').replace(/\/.*$/, '')
  }
}

function categoryPayload(c) {
  return {
    name: (c.name || '').trim(),
    color: c.color || '#38bdf8',
    description: (c.description || '').trim(),
    sort_order: Number(c.sort_order ?? 99),
    is_show: !!c.is_show,
  }
}

function linkPayload(l) {
  return {
    category_id: Number(l.category_id),
    name: (l.name || '').trim(),
    url: (l.url || '').trim(),
    icon: (l.icon || '').trim(),
    description: (l.description || '').trim(),
    is_pinned: !!l.is_pinned,
    is_show: !!l.is_show,
    sort_order: Number(l.sort_order ?? 99),
  }
}

function NavSiteIcon({ link }) {
  const [broken, setBroken] = useState(false)
  useEffect(() => { setBroken(false) }, [link?.icon])
  const src = mediaUrl(link?.icon || '')
  const hasImage = Boolean(src && !broken)
  return (
    <span className="nav-admin-site-icon" style={{ background: hasImage ? '#ffffff' : hashColor(link?.name) }}>
      {hasImage ? (
        <img src={src} alt="" loading="lazy" onError={() => setBroken(true)} />
      ) : (
        <span>{monogram(link?.name)}</span>
      )}
    </span>
  )
}

function NavPreviewIcon({ link, small = false }) {
  const [broken, setBroken] = useState(false)
  useEffect(() => { setBroken(false) }, [link?.icon])
  const src = mediaUrl(link?.icon || '')
  const hasImage = Boolean(src && !broken)
  return (
    <span
      className={`nav-site-icon${small ? ' nav-site-icon--sm' : ''}`}
      style={{ background: hasImage ? '#ffffff' : hashColor(link?.name) }}
      aria-hidden="true"
    >
      {hasImage ? (
        <img
          src={src}
          alt={link?.name || ''}
          loading="lazy"
          decoding="async"
          onError={() => setBroken(true)}
        />
      ) : (
        <span className="nav-site-icon__fallback">{monogram(link?.name)}</span>
      )}
    </span>
  )
}

function linkMatchesKeyword(link, kw) {
  if (!kw) return true
  return [link.name, displayDomain(link.url), link.description]
    .some((value) => String(value || '').toLowerCase().includes(kw))
}

function padCount(n) {
  return String(n).padStart(2, '0')
}

function NavPreview({ categories, links, loading }) {
  const [keyword, setKeyword] = useState('')
  const [activeCategory, setActiveCategory] = useState('all')
  const searchInputRef = useRef(null)

  const visibleCategories = useMemo(() => {
    const sortedLinks = [...links].sort((a, b) => (
      (Number(a.sort_order ?? 0) - Number(b.sort_order ?? 0)) || (a.id - b.id)
    ))
    return [...categories]
      .filter((cat) => cat.is_show)
      .sort((a, b) => (
        (Number(a.sort_order ?? 0) - Number(b.sort_order ?? 0)) || (a.id - b.id)
      ))
      .map((cat) => ({
        ...cat,
        links: sortedLinks.filter((link) => link.is_show && link.category_id === cat.id),
      }))
      .filter((cat) => cat.links.length > 0)
  }, [categories, links])

  const total = useMemo(
    () => visibleCategories.reduce((sum, cat) => sum + cat.links.length, 0),
    [visibleCategories]
  )
  const allLinks = useMemo(
    () => visibleCategories.flatMap((cat) => cat.links),
    [visibleCategories]
  )

  const railCategories = useMemo(() => [
    { id: 'all', name: '全部', color: '#38bdf8', count: total },
    ...visibleCategories.map((cat) => ({
      id: cat.id,
      name: cat.name,
      color: cat.color || '#38bdf8',
      count: cat.links.length,
    })),
  ], [visibleCategories, total])

  const filteredPinned = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    return allLinks.filter((link) => {
      if (!link.is_pinned) return false
      if (activeCategory !== 'all' && link.category_id !== activeCategory) return false
      return linkMatchesKeyword(link, kw)
    })
  }, [allLinks, activeCategory, keyword])

  const showPinned = filteredPinned.length > 0 && activeCategory === 'all' && !keyword.trim()

  const sections = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    return visibleCategories
      .filter((cat) => activeCategory === 'all' || cat.id === activeCategory)
      .map((cat) => ({
        ...cat,
        links: cat.links.filter((link) => linkMatchesKeyword(link, kw)),
      }))
      .filter((cat) => cat.links.length > 0)
  }, [visibleCategories, activeCategory, keyword])

  useEffect(() => {
    if (activeCategory !== 'all' && !visibleCategories.some((cat) => cat.id === activeCategory)) {
      setActiveCategory('all')
    }
  }, [visibleCategories, activeCategory])

  useEffect(() => {
    function onKeydown(e) {
      const el = e.target
      const typing = el && (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.isContentEditable)
      if ((e.key === '/' && !typing) || ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k')) {
        e.preventDefault()
        searchInputRef.current?.focus()
      } else if (e.key === 'Escape' && keyword) {
        setKeyword('')
      }
    }
    document.addEventListener('keydown', onKeydown)
    return () => document.removeEventListener('keydown', onKeydown)
  }, [keyword])

  function clearSearch() {
    setKeyword('')
    setActiveCategory('all')
    requestAnimationFrame(() => searchInputRef.current?.focus())
  }

  return (
    <div className="nav-preview">
      <div className="nav-page">
        <div className="nav-page__inner">
          <div className="nav-hero">
            <div className="nav-hero__main">
              <h1>好收藏就是要分享！</h1>
            </div>
            {!loading && total > 0 ? (
              <div className="nav-hero__meta">
                <strong>{total}</strong>
                <span>个站点 · {visibleCategories.length} 个分类</span>
              </div>
            ) : null}
          </div>

          <div className="nav-launch">
            <label className="nav-search-box">
              <SearchOutlined className="nav-search-box__icon" />
              <input
                ref={searchInputRef}
                type="search"
                value={keyword}
                onChange={(e) => setKeyword(e.target.value)}
                placeholder="搜索站点…"
                autoComplete="off"
                aria-label="搜索导航站点"
              />
              <span className="nav-keyhints" aria-hidden="true"><kbd>/</kbd><kbd>⌘ K</kbd></span>
            </label>
          </div>

          {loading ? (
            <div className="nav-state">正在加载导航…</div>
          ) : total === 0 ? (
            <div className="nav-state nav-state--empty">
              <CompassOutlined className="nav-state__icon" />
              <h2>暂无导航站点</h2>
              <a className="nav-state-btn" href="/" target="_blank" rel="noopener noreferrer">返回首页</a>
            </div>
          ) : (
            <div className="nav-layout">
              <aside className="nav-rail" aria-label="导航分类">
                <div className="nav-rail__title">分类</div>
                {railCategories.map((cat) => (
                  <button
                    key={cat.id}
                    type="button"
                    className={`nav-cat-btn${activeCategory === cat.id ? ' is-active' : ''}`}
                    onClick={() => setActiveCategory(cat.id)}
                  >
                    <span className="nav-cat-dot" style={{ background: cat.color }} />
                    <span className="nav-cat-name">{cat.name}</span>
                    <span className="nav-cat-count">{cat.count}</span>
                  </button>
                ))}
              </aside>

              <div className="nav-content">
                {sections.length ? (
                  <>
                    {showPinned ? (
                      <section className="nav-section nav-section--pinned">
                        <div className="nav-section-head">
                          <h2>常用</h2>
                          <span className="nav-section-rule" />
                        </div>
                        <div className="nav-pin-row">
                          {filteredPinned.map((link) => (
                            <a
                              key={link.id}
                              className="nav-pin-card"
                              href={link.url}
                              target="_blank"
                              rel="noopener noreferrer"
                            >
                              <NavPreviewIcon link={link} small />
                              <span className="nav-pin-text">
                                <strong>{link.name}</strong>
                                <small>{displayDomain(link.url)}</small>
                              </span>
                            </a>
                          ))}
                        </div>
                      </section>
                    ) : null}
                    {sections.map((cat) => (
                      <section key={cat.id} className="nav-section">
                        <div className="nav-section-head">
                          <h2>{cat.name}</h2>
                          <span className="nav-section-count">{padCount(cat.links.length)}</span>
                          <span className="nav-section-rule" />
                        </div>
                        <div className="nav-grid">
                          {cat.links.map((link) => (
                            <a
                              key={link.id}
                              className="nav-tile"
                              href={link.url}
                              target="_blank"
                              rel="noopener noreferrer"
                            >
                              <NavPreviewIcon link={link} />
                              <span className="nav-tile__body">
                                <span className="nav-tile__name">{link.name}</span>
                                <span className="nav-tile__domain">{displayDomain(link.url)}</span>
                                <span className="nav-tile__desc">{link.description || '常用站点'}</span>
                              </span>
                              {link.is_pinned ? (
                                <span className="nav-tile__star" title="常用推荐" aria-label="常用推荐">★</span>
                              ) : (
                                <span className="nav-tile__arrow" aria-hidden="true">↗</span>
                              )}
                            </a>
                          ))}
                        </div>
                      </section>
                    ))}
                  </>
                ) : (
                  <div className="nav-state nav-state--noresult">
                    <p>没有找到匹配的站点</p>
                    <button type="button" className="nav-state-btn" onClick={clearSearch}>清空搜索</button>
                  </div>
                )}
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

function OrderInput({ value, onCommit }) {
  const [draft, setDraft] = useState(value ?? 99)
  useEffect(() => { setDraft(value ?? 99) }, [value])
  const commit = () => {
    const next = Number(draft)
    if (!Number.isFinite(next) || next < 0) {
      setDraft(value ?? 99)
      return
    }
    if (next !== value) onCommit(Math.trunc(next))
  }
  return (
    <InputNumber
      size="small"
      min={0}
      max={999}
      value={draft}
      onChange={(v) => setDraft(v ?? 0)}
      onBlur={commit}
      onPressEnter={commit}
      style={{ width: 58 }}
    />
  )
}

export default function NavPage() {
  const { message, modal } = AntdApp.useApp()
  const [categoryForm] = Form.useForm()
  const [linkForm] = Form.useForm()
  const [categories, setCategories] = useState([])
  const [links, setLinks] = useState([])
  const [loading, setLoading] = useState(true)
  const [keyword, setKeyword] = useState('')
  const [activeCategory, setActiveCategory] = useState('all')
  const [showFilter, setShowFilter] = useState('all')
  const [dragCatId, setDragCatId] = useState(null)
  const [categoryOpen, setCategoryOpen] = useState(false)
  const [editingCategory, setEditingCategory] = useState(null)
  const [savingCategory, setSavingCategory] = useState(false)
  const [linkOpen, setLinkOpen] = useState(false)
  const [editingLink, setEditingLink] = useState(null)
  const [savingLink, setSavingLink] = useState(false)
  const [menuEnabled, setMenuEnabled] = useState(true)
  const [savingMenu, setSavingMenu] = useState(false)
  const [viewMode, setViewMode] = useState('display')

  const loadCategories = useCallback(async () => {
    const res = await api.get('/admin/nav-categories')
    const list = Array.isArray(res) ? res : []
    setCategories(list)
    return list
  }, [])

  const loadLinks = useCallback(async () => {
    const res = await api.get('/admin/nav-links')
    const list = Array.isArray(res) ? res : []
    setLinks(list)
    return list
  }, [])

  const loadMenuConfig = useCallback(async () => {
    const config = await api.get('/admin/site-config')
    setMenuEnabled(config?.site_nav_enabled !== false)
    return config
  }, [])

  const loadAll = useCallback(async () => {
    setLoading(true)
    try {
      await Promise.all([loadCategories(), loadLinks(), loadMenuConfig()])
    } catch (e) {
      message.error(e.message || '加载导航数据失败')
    } finally {
      setLoading(false)
    }
  }, [loadCategories, loadLinks, loadMenuConfig, message])

  const toggleMenuEnabled = async (checked) => {
    setSavingMenu(true)
    try {
      await api.put('/admin/site-config', { site_nav_enabled: checked })
      setMenuEnabled(checked)
      message.success(checked ? '已启用导航' : '已关闭导航')
    } catch (e) {
      message.error(e.message || '保存导航页面开关失败')
    } finally {
      setSavingMenu(false)
    }
  }

  useEffect(() => { loadAll() }, [loadAll])

  useEffect(() => {
    if (activeCategory !== 'all' && categories.length && !categories.some((c) => c.id === activeCategory)) {
      setActiveCategory('all')
    }
  }, [categories, activeCategory])

  const categoryMap = useMemo(() => new Map(categories.map((c) => [c.id, c])), [categories])
  const pinnedCount = useMemo(() => links.filter((l) => l.is_pinned).length, [links])
  const visibleCount = useMemo(() => links.filter((l) => l.is_show).length, [links])

  const filteredLinks = useMemo(() => {
    const kw = keyword.trim().toLowerCase()
    return links.filter((l) => {
      if (activeCategory !== 'all' && l.category_id !== activeCategory) return false
      if (showFilter === 'shown' && !l.is_show) return false
      if (showFilter === 'hidden' && l.is_show) return false
      if (!kw) return true
      const catName = l.category_name || categoryMap.get(l.category_id)?.name || ''
      return [l.name, l.url, l.description, catName].some((v) => String(v || '').toLowerCase().includes(kw))
    })
  }, [links, activeCategory, showFilter, keyword, categoryMap])

  const openCreateCategory = () => {
    setEditingCategory(null)
    categoryForm.resetFields()
    categoryForm.setFieldsValue({ name: '', color: '#38bdf8', description: '', sort_order: 99, is_show: true })
    setCategoryOpen(true)
  }

  const openEditCategory = (cat) => {
    setEditingCategory(cat)
    categoryForm.resetFields()
    categoryForm.setFieldsValue({
      name: cat.name,
      color: cat.color || '#38bdf8',
      description: cat.description || '',
      sort_order: cat.sort_order ?? 99,
      is_show: !!cat.is_show,
    })
    setCategoryOpen(true)
  }

  const submitCategory = async () => {
    let values
    try {
      values = await categoryForm.validateFields()
    } catch {
      return
    }
    const payload = categoryPayload(values)
    setSavingCategory(true)
    try {
      if (editingCategory) await api.put(`/admin/nav-categories/${editingCategory.id}`, payload)
      else await api.post('/admin/nav-categories', payload)
      message.success(editingCategory ? '分类更新成功' : '分类创建成功')
      setCategoryOpen(false)
      await Promise.all([loadCategories(), loadLinks()])
    } catch (e) {
      message.error(e.message || '保存分类失败')
    } finally {
      setSavingCategory(false)
    }
  }

  const removeCategory = (cat) => {
    if (!cat) return
    modal.confirm({
      title: `删除分类「${cat.name}」？`,
      content: cat.link_count > 0 ? '该分类下仍有导航站点，请先移除或修改这些站点的分类。' : '删除后不可恢复。',
      okText: '删除',
      okButtonProps: { danger: true, disabled: cat.link_count > 0 },
      onOk: async () => {
        try {
          await api.del(`/admin/nav-categories/${cat.id}`)
          message.success('分类已删除')
          setCategoryOpen(false)
          if (activeCategory === cat.id) setActiveCategory('all')
          await Promise.all([loadCategories(), loadLinks()])
        } catch (e) {
          message.error(e.message || '删除分类失败')
        }
      },
    })
  }

  const handleCategoryDrop = async (targetId) => {
    const sourceId = dragCatId
    setDragCatId(null)
    if (!sourceId || sourceId === targetId) return
    const from = categories.findIndex((c) => c.id === sourceId)
    const to = categories.findIndex((c) => c.id === targetId)
    if (from < 0 || to < 0) return
    const next = [...categories]
    const [moved] = next.splice(from, 1)
    next.splice(to, 0, moved)
    const ordered = next.map((c, idx) => ({ ...c, sort_order: idx + 1 }))
    setCategories(ordered)
    try {
      await Promise.all(ordered.map((c) => api.put(`/admin/nav-categories/${c.id}`, categoryPayload(c))))
      await loadCategories()
    } catch (e) {
      message.error(e.message || '调整分类排序失败')
      await loadCategories().catch(() => {})
    }
  }

  const openCreateLink = () => {
    if (!categories.length) {
      message.warning('请先创建导航分类')
      openCreateCategory()
      return
    }
    setEditingLink(null)
    linkForm.resetFields()
    linkForm.setFieldsValue({
      category_id: activeCategory !== 'all' ? activeCategory : categories[0].id,
      name: '',
      url: '',
      icon: '',
      description: '',
      is_pinned: false,
      is_show: true,
      sort_order: 99,
    })
    setLinkOpen(true)
  }

  const openEditLink = (record) => {
    setEditingLink(record)
    linkForm.resetFields()
    linkForm.setFieldsValue({
      category_id: record.category_id,
      name: record.name,
      url: record.url,
      icon: record.icon || '',
      description: record.description || '',
      is_pinned: !!record.is_pinned,
      is_show: !!record.is_show,
      sort_order: record.sort_order ?? 99,
    })
    setLinkOpen(true)
  }

  const submitLink = async () => {
    let values
    try {
      values = await linkForm.validateFields()
    } catch {
      return
    }
    const payload = linkPayload(values)
    setSavingLink(true)
    try {
      if (editingLink) await api.put(`/admin/nav-links/${editingLink.id}`, payload)
      else await api.post('/admin/nav-links', payload)
      message.success(editingLink ? '站点更新成功' : '站点创建成功')
      setLinkOpen(false)
      await Promise.all([loadCategories(), loadLinks()])
    } catch (e) {
      message.error(e.message || '保存站点失败')
    } finally {
      setSavingLink(false)
    }
  }

  const quickUpdateLink = async (record, patch) => {
    try {
      await api.put(`/admin/nav-links/${record.id}`, linkPayload({ ...record, ...patch }))
      await loadLinks()
    } catch (e) {
      message.error(e.message || '更新失败')
    }
  }

  const removeLink = (record) => {
    modal.confirm({
      title: `删除站点「${record.name}」？`,
      content: '删除后不可恢复。',
      okText: '删除',
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await api.del(`/admin/nav-links/${record.id}`)
          message.success('站点已删除')
          await Promise.all([loadCategories(), loadLinks()])
        } catch (e) {
          message.error(e.message || '删除站点失败')
        }
      },
    })
  }

  const columns = [
    {
      title: '站点',
      key: 'site',
      width: 245,
      render: (_, record) => (
        <a
          className="nav-admin-site-cell nav-admin-site-link"
          href={record.url}
          target="_blank"
          rel="noopener noreferrer"
          title={`打开 ${record.name}`}
        >
          <NavSiteIcon link={record} />
          <div className="nav-admin-site-text">
            <div className="nav-admin-site-name">
              {record.name}
              {record.is_pinned ? <StarFilled className="nav-admin-site-star" /> : null}
            </div>
            <div className="nav-admin-site-domain">
              <span>{displayDomain(record.url)}</span>
              <ExportOutlined className="nav-admin-site-open" />
            </div>
          </div>
        </a>
      ),
    },
    {
      title: '简介',
      dataIndex: 'description',
      width: 180,
      ellipsis: { showTitle: true },
      render: (v) => v || <span className="nav-admin-muted">—</span>,
    },
    {
      title: '分类',
      key: 'category',
      width: 118,
      render: (_, record) => {
        const cat = categoryMap.get(record.category_id)
        return (
          <span className="nav-admin-cat-pill">
            <i style={{ background: cat?.color || record.category_color || '#38bdf8' }} />
            {cat?.name || record.category_name || '未分类'}
          </span>
        )
      },
    },
    {
      title: '排序',
      key: 'sort_order',
      width: 76,
      render: (_, record) => (
        <OrderInput value={record.sort_order} onCommit={(value) => quickUpdateLink(record, { sort_order: value })} />
      ),
    },
    {
      title: '常用',
      key: 'is_pinned',
      width: 58,
      align: 'center',
      render: (_, record) => (
        <Tooltip title={record.is_pinned ? '取消常用推荐' : '设为常用推荐'}>
          <button
            type="button"
            className={`nav-admin-star-btn ${record.is_pinned ? 'is-on' : ''}`}
            aria-label={record.is_pinned ? '取消常用推荐' : '设为常用推荐'}
            onClick={() => quickUpdateLink(record, { is_pinned: !record.is_pinned })}
          >
            {record.is_pinned ? <StarFilled /> : <StarOutlined />}
          </button>
        </Tooltip>
      ),
    },
    {
      title: '展示',
      key: 'is_show',
      width: 66,
      render: (_, record) => (
        <Switch
          size="small"
          checked={!!record.is_show}
          onChange={(checked) => quickUpdateLink(record, { is_show: checked })}
        />
      ),
    },
    {
      title: '操作',
      key: 'action',
      width: 94,
      fixed: 'right',
      render: (_, record) => (
        <Space size={10} className="nav-admin-row-actions">
          <a onClick={() => openEditLink(record)}>编辑</a>
          <a className="is-danger" onClick={() => removeLink(record)}>删除</a>
        </Space>
      ),
    },
  ]

  const catOptions = categories.map((cat) => ({ value: cat.id, label: cat.name }))

  return (
    <PageContainer
      className={`nav-admin-page${viewMode === 'display' ? ' nav-admin-page--display' : ''}`}
      title="导航页面"
      extra={[
        <Segmented
          key="view-mode"
          className="nav-admin-mode-switch"
          value={viewMode}
          onChange={setViewMode}
          options={[
            { value: 'display', label: '展示模式', icon: <EyeOutlined /> },
            { value: 'manage', label: '管理模式', icon: <SettingOutlined /> },
          ]}
        />,
        <Tooltip key="menu-toggle" title="关闭后前台菜单不显示「导航」，/nav/ 页面显示「当前页面未开放」；不影响导航数据接口与后台管理">
          <span className="nav-admin-menu-toggle">
            <span>启用导航</span>
            <Switch
              size="small"
              checked={menuEnabled}
              loading={savingMenu}
              onChange={toggleMenuEnabled}
              checkedChildren="启用"
              unCheckedChildren="关闭"
            />
          </span>
        </Tooltip>,
        viewMode === 'manage' ? (
          <Button key="create-cat" icon={<PlusOutlined />} onClick={openCreateCategory}>新建分类</Button>
        ) : null,
        viewMode === 'manage' ? (
          <Button key="create-link" type="primary" icon={<PlusOutlined />} onClick={openCreateLink}>新增站点</Button>
        ) : null,
      ].filter(Boolean)}
    >
      {viewMode === 'display' ? (
        <NavPreview
          categories={categories}
          links={links}
          loading={loading}
        />
      ) : (
        <>
      <div className="nav-admin-summary">
        <div className="nav-admin-metric">
          <span className="nav-admin-metric__icon" style={{ color: '#0ea5e9', background: '#0ea5e918' }}>◈</span>
          <span className="nav-admin-metric__meta">
            <span className="nav-admin-metric__label">站点总数</span>
            <strong>{links.length}</strong>
          </span>
        </div>
        <div className="nav-admin-metric">
          <span className="nav-admin-metric__icon" style={{ color: '#10b981', background: '#10b98118' }}>▦</span>
          <span className="nav-admin-metric__meta">
            <span className="nav-admin-metric__label">分类数量</span>
            <strong>{categories.length}</strong>
          </span>
        </div>
        <div className="nav-admin-metric">
          <span className="nav-admin-metric__icon" style={{ color: '#f59e0b', background: '#f59e0b18' }}>★</span>
          <span className="nav-admin-metric__meta">
            <span className="nav-admin-metric__label">常用推荐</span>
            <strong>{pinnedCount}</strong>
          </span>
        </div>
        <div className="nav-admin-metric">
          <span className="nav-admin-metric__icon" style={{ color: '#8b5cf6', background: '#8b5cf618' }}>◉</span>
          <span className="nav-admin-metric__meta">
            <span className="nav-admin-metric__label">展示中</span>
            <strong>{visibleCount}</strong>
          </span>
        </div>
      </div>

      <div className="nav-admin-layout">
        <Card className="nav-admin-cat-card" styles={{ body: { padding: 12 } }}>
          <div className="nav-admin-cat-head">
            <h3>站点分类</h3>
            <button type="button" className="nav-admin-link-btn" onClick={openCreateCategory}>＋ 添加</button>
          </div>
          {categories.length ? (
            <div className="nav-admin-cat-list">
              <button
                type="button"
                className={`nav-admin-cat-item ${activeCategory === 'all' ? 'is-active' : ''}`}
                onClick={() => setActiveCategory('all')}
              >
                <span className="nav-admin-cat-dot" style={{ background: '#0ea5e9' }} />
                <span className="nav-admin-cat-label">全部站点</span>
                <span className="nav-admin-cat-count">{links.length}</span>
              </button>
              {categories.map((cat) => (
                <div
                  key={cat.id}
                  className={`nav-admin-cat-item ${activeCategory === cat.id ? 'is-active' : ''} ${cat.is_show ? '' : 'is-hidden'} ${dragCatId === cat.id ? 'is-dragging' : ''}`}
                  draggable
                  onDragStart={(e) => {
                    e.dataTransfer.effectAllowed = 'move'
                    setDragCatId(cat.id)
                  }}
                  onDragEnd={() => setDragCatId(null)}
                  onDragOver={(e) => e.preventDefault()}
                  onDrop={(e) => {
                    e.preventDefault()
                    handleCategoryDrop(cat.id)
                  }}
                >
                  <HolderOutlined className="nav-admin-cat-handle" />
                  <button type="button" className="nav-admin-cat-main" onClick={() => setActiveCategory(cat.id)}>
                    <span className="nav-admin-cat-dot" style={{ background: cat.color || '#38bdf8' }} />
                    <span className="nav-admin-cat-label">{cat.name}</span>
                    {!cat.is_show && <span className="nav-admin-hidden-tag">隐藏</span>}
                    <span className="nav-admin-cat-count">{cat.link_count}</span>
                  </button>
                  <Tooltip title="编辑分类">
                    <button type="button" className="nav-admin-cat-edit" onClick={() => openEditCategory(cat)} aria-label={`编辑分类 ${cat.name}`}>
                      <EditOutlined />
                    </button>
                  </Tooltip>
                </div>
              ))}
            </div>
          ) : (
            <div className="nav-admin-cat-empty">
              <p>还没有分类</p>
              <Button size="small" icon={<PlusOutlined />} onClick={openCreateCategory}>新建分类</Button>
            </div>
          )}
          <div className="nav-admin-cat-tip">分类支持拖拽排序、显隐与描述</div>
        </Card>

        <Card className="nav-admin-links-card" styles={{ body: { padding: 0 } }}>
          <div className="nav-admin-toolbar">
            <Space wrap>
              <Input
                allowClear
                prefix={<SearchOutlined />}
                placeholder="搜索站点、域名或简介…"
                value={keyword}
                onChange={(e) => setKeyword(e.target.value)}
                style={{ width: 230 }}
              />
              <Select
                value={activeCategory}
                onChange={setActiveCategory}
                style={{ width: 132 }}
                options={[{ value: 'all', label: '全部分类' }, ...catOptions]}
              />
              <Select
                value={showFilter}
                onChange={setShowFilter}
                style={{ width: 112 }}
                options={[
                  { value: 'all', label: '展示状态' },
                  { value: 'shown', label: '展示中' },
                  { value: 'hidden', label: '已隐藏' },
                ]}
              />
            </Space>
            <Tooltip title="刷新数据">
              <Button icon={<ReloadOutlined />} onClick={loadAll} aria-label="刷新导航数据" />
            </Tooltip>
          </div>
          <Table
            rowKey="id"
            loading={loading}
            columns={columns}
            dataSource={filteredLinks}
            size="middle"
            scroll={{ x: 840 }}
            pagination={{
              pageSize: 10,
              showSizeChanger: false,
              hideOnSinglePage: true,
              showTotal: (total, range) => `第 ${range[0]}-${range[1]} 条 / 共 ${total} 条`,
            }}
            locale={{
              emptyText: (
                <Empty
                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                  description={keyword || activeCategory !== 'all' || showFilter !== 'all' ? '没有符合条件的站点' : '还没有导航站点，点击右上角「新增站点」开始添加'}
                >
                  {!links.length ? <Button type="primary" icon={<PlusOutlined />} onClick={openCreateLink}>新增站点</Button> : null}
                </Empty>
              ),
            }}
          />
        </Card>
      </div>
        </>
      )}

      <Modal
        title={editingCategory ? '编辑导航分类' : '新建导航分类'}
        open={categoryOpen}
        onCancel={() => setCategoryOpen(false)}
        onOk={submitCategory}
        confirmLoading={savingCategory}
        okText="保存"
        destroyOnClose
        footer={(
          <div className="nav-admin-modal-footer">
            {editingCategory ? (
              <Button danger icon={<DeleteOutlined />} onClick={() => removeCategory(editingCategory)}>删除分类</Button>
            ) : <span />}
            <Space>
              <Button onClick={() => setCategoryOpen(false)}>取消</Button>
              <Button type="primary" loading={savingCategory} onClick={submitCategory}>保存</Button>
            </Space>
          </div>
        )}
      >
        <Form form={categoryForm} layout="vertical">
          <Form.Item label="分类名称" name="name" rules={[{ required: true, whitespace: true, message: '请输入分类名称' }]}>
            <Input placeholder="例如：开发与文档" maxLength={30} showCount />
          </Form.Item>
          <div className="nav-admin-form-row">
            <Form.Item
              label="标记颜色"
              name="color"
              rules={[{ required: true, pattern: COLOR_RE, message: '请输入 #RRGGBB 颜色值' }]}
            >
              <Input type="color" className="nav-admin-color-input" />
            </Form.Item>
            <Form.Item label="排序值" name="sort_order" style={{ flex: 1 }}>
              <InputNumber min={0} max={9999} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item label="前台展示" name="is_show" valuePropName="checked">
              <Switch checkedChildren="展示" unCheckedChildren="隐藏" />
            </Form.Item>
          </div>
          <Form.Item label="分类描述" name="description">
            <Input.TextArea rows={2} placeholder="可选，用于后台备注分类用途" maxLength={100} showCount />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={editingLink ? '编辑导航站点' : '新增导航站点'}
        open={linkOpen}
        onCancel={() => setLinkOpen(false)}
        onOk={submitLink}
        confirmLoading={savingLink}
        okText="保存"
        width={560}
        destroyOnClose
      >
        <Form form={linkForm} layout="vertical" className="nav-admin-link-form">
          <div className="nav-admin-form-row">
            <Form.Item label="站点名称" name="name" rules={[{ required: true, whitespace: true, message: '请输入站点名称' }]} style={{ flex: 1 }}>
              <Input placeholder="例如：GitHub" maxLength={40} showCount />
            </Form.Item>
            <Form.Item label="所属分类" name="category_id" rules={[{ required: true, message: '请选择分类' }]} style={{ width: 168 }}>
              <Select options={catOptions} placeholder="选择分类" />
            </Form.Item>
          </div>
          <Form.Item
            label="站点链接"
            name="url"
            rules={[
              { required: true, whitespace: true, message: '请输入站点链接' },
              { pattern: /^https?:\/\//i, message: '链接必须以 http:// 或 https:// 开头' },
            ]}
          >
            <Input placeholder="https://github.com" />
          </Form.Item>
          <Form.Item
            label="站点图标"
            name="icon"
            extra="可上传图片或填写图标 URL；留空时前台自动使用站点名称缩写和主题色图标。"
          >
            <ImageInput placeholder="图标 URL 或上传" />
          </Form.Item>
          <Form.Item label="站点简介" name="description">
            <Input.TextArea rows={2} placeholder="一句话说明这个站点适合用来做什么" maxLength={120} showCount />
          </Form.Item>
          <div className="nav-admin-form-row">
            <Form.Item label="常用推荐" name="is_pinned" valuePropName="checked">
              <Switch checkedChildren="常用" unCheckedChildren="普通" />
            </Form.Item>
            <Form.Item label="前台展示" name="is_show" valuePropName="checked">
              <Switch checkedChildren="展示" unCheckedChildren="隐藏" />
            </Form.Item>
            <Form.Item label="分类内排序" name="sort_order" style={{ flex: 1 }}>
              <InputNumber min={0} max={9999} style={{ width: '100%' }} />
            </Form.Item>
          </div>
        </Form>
      </Modal>
    </PageContainer>
  )
}
