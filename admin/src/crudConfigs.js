export const crudConfigs = {
  categories: {
    title: '分类管理',
    resource: 'categories',
    columns: [
      { title: 'ID', dataIndex: 'id', width: 70 },
      { title: '名称', dataIndex: 'name' },
      { title: 'Slug', dataIndex: 'slug' },
      { title: '描述', dataIndex: 'description', ellipsis: true },
    ],
    fields: [
      { name: 'name', label: '分类名称', type: 'text', required: true },
      { name: 'slug', label: 'Slug', type: 'text', hint: '留空会自动生成' },
      { name: 'description', label: '描述（SEO description）', type: 'textarea', rows: 3 },
    ],
    defaults: { name: '', slug: '', description: '' },
  },
  tags: {
    title: '标签管理',
    resource: 'tags',
    columns: [
      { title: 'ID', dataIndex: 'id', width: 70 },
      { title: '名称', dataIndex: 'name' },
      { title: 'Slug', dataIndex: 'slug' },
      { title: '描述', dataIndex: 'description', ellipsis: true },
    ],
    fields: [
      { name: 'name', label: '标签名称', type: 'text', required: true },
      { name: 'slug', label: 'Slug', type: 'text', hint: '留空会自动生成' },
      { name: 'description', label: '描述', type: 'textarea', rows: 3 },
    ],
    defaults: { name: '', slug: '', description: '' },
  },
  subjects: {
    title: '专题管理',
    resource: 'subjects',
    columns: [
      { title: 'ID', dataIndex: 'id', width: 70 },
      { title: '封面', dataIndex: 'cover_image', width: 90, image: true },
      { title: '名称', dataIndex: 'name' },
      { title: '状态', dataIndex: 'status', width: 110 },
      { title: '排序', dataIndex: 'sort_order', width: 80 },
      { title: '描述', dataIndex: 'description', ellipsis: true },
    ],
    fields: [
      { name: 'name', label: '专题名称', type: 'text', required: true },
      {
        name: 'status', label: '状态', type: 'select', required: true,
        options: [
          { label: '未开始', value: 'not_started' },
          { label: '连载中', value: 'ongoing' },
          { label: '已完结', value: 'completed' },
        ],
      },
      { name: 'sort_order', label: '排序', type: 'number' },
      { name: 'cover_image', label: '封面图', type: 'image', full: true },
      { name: 'description', label: '专题简介', type: 'textarea', rows: 4, full: true },
    ],
    defaults: { name: '', status: 'ongoing', sort_order: 99, cover_image: '', description: '' },
    filters: [
      { field: 'status', label: '全部状态', width: 120, options: [
        { label: '未开始', value: 'not_started' },
        { label: '连载中', value: 'ongoing' },
        { label: '已完结', value: 'completed' },
      ] },
    ],
  },
  topics: {
    title: '专题主题管理',
    resource: 'topics',
    columns: [
      { title: 'ID', dataIndex: 'id', width: 70 },
      { title: '所属专题', dataIndex: 'subject_name' },
      { title: '主题名称', dataIndex: 'name' },
      { title: '排序', dataIndex: 'sort_order', width: 90 },
    ],
    fields: [
      { name: 'name', label: '主题名称', type: 'text', required: true },
      {
        name: 'subject_id', label: '所属专题', type: 'select', required: true, valueType: 'number',
        optionsFrom: { resource: 'subjects', value: 'id', label: 'name' },
      },
      { name: 'sort_order', label: '排序', type: 'number' },
    ],
    defaults: { name: '', subject_id: undefined, sort_order: 99 },
    filters: [
      { field: 'subject_id', label: '全部专题', width: 160, optionsFrom: { resource: 'subjects', value: 'id', label: 'name' } },
    ],
  },
  notes: {
    title: '便签笔记',
    resource: 'notes',
    columns: [
      { title: 'ID', dataIndex: 'id', width: 70 },
      { title: '标题', dataIndex: 'title', width: 220 },
      { title: '标签', dataIndex: 'tags', width: 220, tags: true },
      { title: '发布', dataIndex: 'is_publish', width: 80, bool: true },
      { title: '更新时间', dataIndex: 'updated_at', width: 180 },
    ],
    fields: [
      { name: 'title', label: '标题', type: 'text', required: true },
      { name: 'tags', label: '标签（英文逗号分隔）', type: 'text' },
      { name: 'is_publish', label: '发布', type: 'switch' },
      { name: 'content', label: '内容（Markdown）', type: 'textarea', rows: 12, required: true, full: true },
    ],
    defaults: { title: '', tags: '', is_publish: true, content: '' },
    filters: [
      { field: 'is_publish', label: '发布状态', width: 120, options: [
        { label: '已发布', value: 'true' },
        { label: '草稿', value: 'false' },
      ] },
    ],
    quickToggle: { field: 'is_publish', activeText: '发布', inactiveText: '草稿' },
  },
  carousels: {
    title: '首页轮播图',
    resource: 'carousels',
    columns: [
      { title: 'ID', dataIndex: 'id', width: 70 },
      { title: '序号', dataIndex: 'number', width: 80 },
      { title: '图片', dataIndex: 'img_url', width: 90, image: true },
      { title: '标题', dataIndex: 'title' },
      { title: '跳转链接', dataIndex: 'url', ellipsis: true },
    ],
    fields: [
      { name: 'number', label: '编号（越小越靠前）', type: 'number' },
      { name: 'title', label: '标题', type: 'text' },
      { name: 'content', label: '描述', type: 'text' },
      { name: 'url', label: '跳转链接', type: 'text', hint: '默认 # 表示不跳转' },
      { name: 'img_url', label: '图片地址', type: 'image', required: true, full: true },
    ],
    defaults: { number: 1, title: '', content: '', img_url: '', url: '#' },
  },
  friend_links: {
    title: '友情链接',
    resource: 'friend-links',
    columns: [
      { title: 'ID', dataIndex: 'id', width: 70 },
      { title: 'LOGO', dataIndex: 'logo', width: 90, image: true },
      { title: '名称', dataIndex: 'name' },
      { title: '链接', dataIndex: 'link', ellipsis: true },
      { title: '审核/有效', dataIndex: 'is_active', width: 100, bool: true },
      { title: '展示', dataIndex: 'is_show', width: 80, bool: true },
    ],
    fields: [
      { name: 'name', label: '网站名称', type: 'text', required: true },
      { name: 'link', label: '友链地址', type: 'text', required: true, hint: 'http/https 完整地址' },
      { name: 'description', label: '描述', type: 'text' },
      { name: 'not_show_reason', label: '隐藏原因', type: 'text' },
      { name: 'is_active', label: '审核通过/有效', type: 'switch' },
      { name: 'is_show', label: '前台展示', type: 'switch' },
      { name: 'logo', label: 'LOGO', type: 'image', full: true },
    ],
    defaults: { name: '', description: '', link: '', logo: '', is_active: false, is_show: true, not_show_reason: '' },
    filters: [
      { field: 'is_active', label: '审核状态', width: 120, options: [
        { label: '待审核', value: 'false' },
        { label: '已通过', value: 'true' },
      ] },
    ],
    quickToggle: { field: 'is_active', activeText: '通过', inactiveText: '待审' },
  },
  menu_links: {
    title: '导航个人外链',
    resource: 'menu-links',
    columns: [
      { title: 'ID', dataIndex: 'id', width: 70 },
      { title: '名称', dataIndex: 'name' },
      { title: '图标', dataIndex: 'icon' },
      { title: '链接', dataIndex: 'link', ellipsis: true },
      { title: '启用', dataIndex: 'active', width: 80, bool: true },
      { title: '排序', dataIndex: 'sort_order', width: 80 },
    ],
    fields: [
      { name: 'name', label: '名称', type: 'text', required: true },
      { name: 'icon', label: '图标 class', type: 'text', hint: '如 fa-github' },
      { name: 'link', label: '链接', type: 'text', required: true },
      { name: 'title', label: '标题描述', type: 'text' },
      { name: 'sort_order', label: '排序', type: 'number' },
      { name: 'active', label: '启用', type: 'switch' },
    ],
    defaults: { name: '', icon: '', link: '', title: '', active: true, sort_order: 99 },
    filters: [
      { field: 'active', label: '启用状态', width: 120, options: [
        { label: '已启用', value: 'true' },
        { label: '已停用', value: 'false' },
      ] },
    ],
    quickToggle: { field: 'active', activeText: '启用', inactiveText: '停用' },
  },
}
