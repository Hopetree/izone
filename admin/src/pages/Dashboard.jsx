import { useEffect, useState } from 'react'
import { App as AntdApp, Card, Col, Progress, Row, Segmented, Spin, Statistic, Table, Tag, Tooltip } from 'antd'
import {
  EyeOutlined,
  TeamOutlined,
  FileTextOutlined,
  FireOutlined,
  RiseOutlined,
  ClockCircleOutlined,
  FolderOutlined,
  TagsOutlined,
  BookOutlined,
  ContainerOutlined,
  LinkOutlined,
  EditOutlined,
  FormOutlined,
  CommentOutlined,
} from '@ant-design/icons'
import { PageContainer } from '@ant-design/pro-components'
import { useNavigate } from 'react-router-dom'
import { api } from '../api'

const PAGE_LABELS = {
  home: '首页',
  archive: '归档',
  subjects: '专题列表',
  subject: '专题详情',
  notes: '便签笔记',
  friend: '友情链接',
  friend_add: '申请友链',
  about: '关于页面',
  tags: '标签云',
  search: '站内搜索',
  evolution: '模型进化史',
  category: '分类页',
  tag: '标签页',
}

const EMPTY_SUMMARY = { pv: 0, uv: 0, article_views: 0, page_views: 0 }
const EMPTY_WEEK_COMPARE = {
  current_start: '',
  current_end: '',
  previous_start: '',
  previous_end: '',
  current_pv: 0,
  previous_pv: 0,
  current_uv: 0,
  previous_uv: 0,
  elapsed_days: 0,
  elapsed_current_pv: 0,
  elapsed_previous_pv: 0,
  elapsed_current_uv: 0,
  elapsed_previous_uv: 0,
  days: [],
}
const EMPTY_STATS = {
  days: 14,
  today: EMPTY_SUMMARY,
  yesterday: EMPTY_SUMMARY,
  range: EMPTY_SUMMARY,
  total_article_views: 0,
  total_page_views: 0,
  total_visitors: 0,
  total_articles: 0,
  daily: [],
  pages: [],
  top_articles: [],
  week_compare: EMPTY_WEEK_COMPARE,
  hourly_today: Array(24).fill(0),
  hourly_yesterday: Array(24).fill(0),
  hourly_elapsed_hours: 0,
  hourly_elapsed_today_pv: 0,
  hourly_elapsed_yesterday_pv: 0,
}

function weekChange(current, previous) {
  if (!previous) {
    if (!current) return { text: '—', className: 'is-flat' }
    return { text: '新增', className: 'is-up' }
  }
  const pct = ((current - previous) / previous) * 100
  if (Math.abs(pct) < 0.05) return { text: '0.0%', className: 'is-flat' }
  return {
    text: `${pct > 0 ? '+' : ''}${pct.toFixed(1)}%`,
    className: pct > 0 ? 'is-up' : 'is-down',
  }
}

function WeekChange({ current, previous }) {
  const change = weekChange(current, previous)
  return <span className={`week-change ${change.className}`}>{change.text}</span>
}

function WeeklyCompareChart({ week, todayDate }) {
  const days = week.days || []
  const maxValue = Math.max(1, ...days.map((d) => Math.max(d.current_pv || 0, d.previous_pv || 0)))
  const yMax = Math.max(100, Math.ceil(maxValue / 100) * 100)
  const tickMid = Math.round(yMax / 2)
  const barHeight = (value) => {
    if (!value) return '0%'
    return `${Math.max(2, Math.round(value / yMax * 1000) / 10)}%`
  }
  return (
    <div className="week-chart">
      <div className="week-chart__legend">
        <span><i className="week-dot week-dot--current" />本周</span>
        <span><i className="week-dot week-dot--previous" />上周</span>
      </div>
      <div className="week-chart__body">
        <div className="week-chart__y" aria-hidden="true">
          <span>{yMax}</span>
          <span>{tickMid}</span>
          <span>0</span>
        </div>
        <div className="week-chart__plot">
          <div className="week-chart__grid" aria-hidden="true"><span /><span /><span /></div>
          <div className="week-chart__cols">
            {days.map((day) => {
              const isFuture = Boolean(todayDate && day.date > todayDate)
              const isToday = day.date === todayDate
              const change = weekChange(day.current_pv, day.previous_pv)
              return (
                <Tooltip
                  key={day.date}
                  title={(
                    <div className="week-tooltip">
                      <strong>{day.weekday} · 本周 {day.date.slice(5)} / 上周 {day.previous_date.slice(5)}</strong>
                      <span>本周：{isFuture ? '—' : `${day.current_pv} PV · UV ${day.current_uv}`}</span>
                      <span>上周：{day.previous_pv} PV · UV {day.previous_uv}</span>
                      <span>变化：{isFuture ? '—' : change.text}</span>
                    </div>
                  )}
                >
                  <div className={`week-col ${isFuture ? 'is-future' : ''} ${isToday ? 'is-today' : ''}`}>
                    <div className="week-bars">
                      <span className="week-bar week-bar--current" style={{ height: isFuture ? '0%' : barHeight(day.current_pv) }} />
                      <span className="week-bar week-bar--previous" style={{ height: barHeight(day.previous_pv) }} />
                    </div>
                  </div>
                </Tooltip>
              )
            })}
          </div>
        </div>
        <div className="week-chart__labels">
          {days.map((day) => {
            const isFuture = Boolean(todayDate && day.date > todayDate)
            const isToday = day.date === todayDate
            return (
              <div key={day.date} className={`week-x ${isFuture ? 'is-future' : ''} ${isToday ? 'is-today' : ''}`}>
                <span>{day.weekday}</span>
                <small>{day.date.slice(5)}</small>
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}

const contentItems = [
  { key: 'articles', label: '文章总数', icon: <FileTextOutlined />, color: '#0ea5e9', to: '/articles' },
  { key: 'drafts', label: '草稿数量', icon: <EditOutlined />, color: '#f59e0b', to: '/articles' },
  { key: 'categories', label: '分类数量', icon: <FolderOutlined />, color: '#06b6d4', to: '/categories' },
  { key: 'tags', label: '标签数量', icon: <TagsOutlined />, color: '#8b5cf6', to: '/tags' },
  { key: 'subjects', label: '专题数量', icon: <BookOutlined />, color: '#ec4899', to: '/subjects' },
  { key: 'notes', label: '便签笔记', icon: <ContainerOutlined />, color: '#10b981', to: '/notes' },
  { key: 'friends', label: '友链数量', icon: <LinkOutlined />, color: '#f97316', to: '/friend-links' },
  { key: 'article_prompts', label: '写作提示词', icon: <FormOutlined />, color: '#14b8a6', to: '/article-prompts' },
  { key: 'feedback', label: '问题反馈', icon: <CommentOutlined />, color: '#ef4444', to: '/feedback' },
]

function HourlyChart({ today, yesterday }) {
  const max = Math.max(1, ...today, ...yesterday)
  return (
    <div>
      <div className="hourly-legend">
        <span><i className="hourly-dot hourly-dot--today" />今日</span>
        <span><i className="hourly-dot hourly-dot--yesterday" />昨日</span>
      </div>
      <div className="hourly-chart">
        {Array.from({ length: 24 }).map((_, h) => (
          <Tooltip
            key={h}
            title={`${String(h).padStart(2, '0')}:00  今日 ${today[h] || 0} · 昨日 ${yesterday[h] || 0}`}
          >
            <div className="hourly-col">
              <div className="hourly-bars">
                <span className="hourly-bar hourly-bar--today" style={{ height: `${Math.max(2, Math.round((today[h] || 0) / max * 100))}%` }} />
                <span className="hourly-bar hourly-bar--yesterday" style={{ height: `${Math.max(2, Math.round((yesterday[h] || 0) / max * 100))}%` }} />
              </div>
              <span className="hourly-label">{h % 3 === 0 ? h : ''}</span>
            </div>
          </Tooltip>
        ))}
      </div>
    </div>
  )
}

export default function Dashboard() {
  const navigate = useNavigate()
  const { message } = AntdApp.useApp()
  const [counts, setCounts] = useState({})
  const [stats, setStats] = useState(EMPTY_STATS)
  const [days, setDays] = useState(14)
  const [loadingCounts, setLoadingCounts] = useState(true)
  const [loadingStats, setLoadingStats] = useState(true)

  useEffect(() => {
    api.get('/admin/dashboard')
      .then((res) => setCounts(res || {}))
      .catch((e) => message.error(e.message || '加载内容统计失败'))
      .finally(() => setLoadingCounts(false))
  }, [])

  useEffect(() => {
    setLoadingStats(true)
    api.get(`/admin/stats/overview?days=${days}`)
      .then((res) => setStats({ ...EMPTY_STATS, ...(res || {}) }))
      .catch((e) => message.error(e.message || '加载访问统计失败'))
      .finally(() => setLoadingStats(false))
  }, [days])

  const { today, yesterday, range, daily, pages, top_articles: topArticles } = stats
  const weekCompare = stats.week_compare || EMPTY_WEEK_COMPARE
  const todayDate = daily.length ? daily[daily.length - 1].date : ''
  const totalPagesPv = Math.max(1, range.page_views || 0)
  const maxPv = Math.max(1, ...daily.map((d) => d.pv))
  const dailyData = [...daily].reverse().map((d, idx) => ({
    ...d,
    key: d.date,
    isToday: idx === 0,
    isYesterday: idx === 1,
  }))
  const dailyColumns = [
    {
      title: '日期',
      dataIndex: 'date',
      width: 150,
      render: (v, r) => (
        <span style={{ whiteSpace: 'nowrap' }}>
          {v}
          {r.isToday ? <Tag color="blue" style={{ marginLeft: 6 }}>今天</Tag> : null}
          {r.isYesterday ? <Tag style={{ marginLeft: 6 }}>昨天</Tag> : null}
        </span>
      ),
    },
    { title: '浏览量 PV', dataIndex: 'pv', align: 'right', render: (v) => <strong>{v}</strong> },
    { title: '独立访客 UV', dataIndex: 'uv', align: 'right' },
    { title: '文章阅读', dataIndex: 'article_views', align: 'right' },
    { title: '页面浏览', dataIndex: 'page_views', align: 'right' },
    {
      title: '趋势',
      key: 'trend',
      render: (_, r) => (
        <div className="dash-bar">
          <span style={{ width: `${Math.max(2, Math.round(r.pv / maxPv * 100))}%` }} />
        </div>
      ),
    },
  ]
  const topArticleColumns = [
    {
      title: '排名',
      key: 'rank',
      width: 62,
      align: 'center',
      render: (_, __, idx) => <span className={`dash-rank ${idx < 3 ? 'is-top' : ''}`}>{idx + 1}</span>,
    },
    { title: '文章', dataIndex: 'title', ellipsis: true },
    { title: '分类', dataIndex: 'category', width: 130, render: (v) => (v ? <Tag>{v}</Tag> : '-') },
    { title: '区间阅读', dataIndex: 'range_views', width: 95, align: 'right' },
    { title: '累计阅读', dataIndex: 'total_views', width: 95, align: 'right' },
  ]
  const pageColumns = [
    {
      title: '页面',
      dataIndex: 'page',
      render: (v) => <span>{PAGE_LABELS[v] || v}</span>,
    },
    { title: '浏览量', dataIndex: 'views', width: 80, align: 'right' },
    {
      title: '占比',
      key: 'ratio',
      width: 170,
      render: (_, r) => {
        const pct = Math.min(100, Math.round(r.views / totalPagesPv * 1000) / 10)
        return (
          <div className="dash-ratio">
            <Progress percent={pct} size="small" showInfo={false} strokeColor="#0ea5e9" />
            <span>{pct}%</span>
          </div>
        )
      },
    },
  ]

  return (
    <PageContainer title="管理总览">
      <div style={{ marginBottom: 12 }}>
        <Spin spinning={loadingCounts}>
          <div className="dash-content-stats">
            {contentItems.map((it) => (
              <button type="button" className="dash-content-stat" key={it.key} onClick={() => navigate(it.to)}>
                <span className="dash-content-stat__icon" style={{ color: it.color, background: `${it.color}18` }}>{it.icon}</span>
                <span className="dash-content-stat__meta">
                  <span className="dash-content-stat__label">{it.label}</span>
                  <strong>{counts[it.key] ?? 0}</strong>
                </span>
              </button>
            ))}
          </div>
        </Spin>
      </div>
      <Spin spinning={loadingStats}>
        <Row gutter={[16, 16]}>
          <Col xs={24} sm={12} lg={6}>
            <Card className="dash-kpi">
              <Statistic title="今日访问" value={today.pv} suffix="PV" prefix={<EyeOutlined style={{ color: '#0ea5e9' }} />} />
              <div className="dash-kpi__sub">
                <span><TeamOutlined /> 访客 {today.uv}</span>
                <span>文章 {today.article_views} · 页面 {today.page_views}</span>
              </div>
            </Card>
          </Col>
          <Col xs={24} sm={12} lg={6}>
            <Card className="dash-kpi">
              <Statistic title="昨日访问" value={yesterday.pv} suffix="PV" prefix={<ClockCircleOutlined style={{ color: '#8b5cf6' }} />} />
              <div className="dash-kpi__sub">
                <span><TeamOutlined /> 访客 {yesterday.uv}</span>
                <span>文章 {yesterday.article_views} · 页面 {yesterday.page_views}</span>
              </div>
            </Card>
          </Col>
          <Col xs={24} sm={12} lg={6}>
            <Card className="dash-kpi">
              <Statistic title={`近 ${days} 天访问`} value={range.pv} suffix="PV" prefix={<RiseOutlined style={{ color: '#10b981' }} />} />
              <div className="dash-kpi__sub">
                <span><TeamOutlined /> 累计访客 {range.uv}</span>
                <span>文章 {range.article_views} · 页面 {range.page_views}</span>
              </div>
            </Card>
          </Col>
          <Col xs={24} sm={12} lg={6}>
            <Card className="dash-kpi">
              <Statistic title="累计文章阅读" value={stats.total_article_views} suffix="次" prefix={<FireOutlined style={{ color: '#f97316' }} />} />
              <div className="dash-kpi__sub">
                <span><FileTextOutlined /> 共 {stats.total_articles} 篇文章</span>
                <span>独立访客累计 {stats.total_visitors}</span>
              </div>
            </Card>
          </Col>
        </Row>

        <div className="dash-stats-grid">
          <div className="dash-daily-pane">
            <Card
              className="dash-daily-card"
              title="每日访问统计"
              extra={(
                <Segmented
                  size="small"
                  value={days}
                  onChange={(v) => setDays(Number(v))}
                  options={[
                    { label: '近 7 天', value: 7 },
                    { label: '近 14 天', value: 14 },
                    { label: '近 30 天', value: 30 },
                  ]}
                />
              )}
            >
              <div className="dash-daily-table">
                <Table
                  size="small"
                  rowKey="date"
                  columns={dailyColumns}
                  dataSource={dailyData}
                  pagination={false}
                  tableLayout="fixed"
                />
              </div>
            </Card>
          </div>
          <div className="dash-side-pane">
            <div className="dash-side-stack">
              <Card className="dash-hourly-card" title="时段访问分布（今日 / 昨日）">
                <HourlyChart today={stats.hourly_today || []} yesterday={stats.hourly_yesterday || []} />
                <div className="dash-hourly-note">
                  <span>今日已过 <strong>{stats.hourly_elapsed_today_pv ?? 0}</strong> PV</span>
                  <span>昨日同时 <strong>{stats.hourly_elapsed_yesterday_pv ?? 0}</strong> PV</span>
                  <span>环比 <WeekChange current={stats.hourly_elapsed_today_pv ?? 0} previous={stats.hourly_elapsed_yesterday_pv ?? 0} /></span>
                </div>
              </Card>
              <Card
                className="dash-week-card"
                title="两周访问对比（本周 / 上周）"
              >
                <WeeklyCompareChart week={weekCompare} todayDate={todayDate} />
                <div className="dash-week-summary">
                  <span>本周已过 <strong>{weekCompare.elapsed_current_pv ?? 0}</strong> PV</span>
                  <span>上周同期 <strong>{weekCompare.elapsed_previous_pv ?? 0}</strong> PV</span>
                  <span>环比 <WeekChange current={weekCompare.elapsed_current_pv ?? 0} previous={weekCompare.elapsed_previous_pv ?? 0} /></span>
                </div>
              </Card>
            </div>
          </div>
        </div>

        <div className="dash-ranking-grid">
          <Card title={`文章阅读排行（近 ${days} 天）`} style={{ height: '100%' }}>
            <div className="dash-ranking-table">
              <Table
                size="small"
                rowKey="id"
                columns={topArticleColumns}
                dataSource={(topArticles || []).slice(0, 10)}
                pagination={false}
                scroll={{ x: 560 }}
              />
            </div>
          </Card>
          <Card title={`页面访问排行（近 ${days} 天）`} style={{ height: '100%' }}>
            <div className="dash-ranking-table">
              <Table
                size="small"
                rowKey="page"
                columns={pageColumns}
                dataSource={pages || []}
                pagination={false}
                locale={{ emptyText: '暂无页面访问数据' }}
              />
            </div>
          </Card>
        </div>
      </Spin>

    </PageContainer>
  )
}
