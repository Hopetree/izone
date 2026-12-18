export const TOOL_CATEGORIES = [
  { key: 'office', name: '办公工具', icon: 'file-markdown', desc: '文档编辑与格式预览' },
  { key: 'auxiliary', name: '辅助工具', icon: 'calculator', desc: '个税与利率计算' },
  { key: 'develop', name: '开发工具', icon: 'code', desc: '开发与文本处理小工具' },
]

export const TOOLS = [
  {
    slug: 'markdown-editor',
    name: 'Markdown 编辑器',
    category: 'office',
    icon: 'file-markdown',
    desc: '在线 Markdown 实时编辑与预览，支持标题、列表、表格、代码块与引用等常见语法',
    metaDescription: 'Markdown 在线编辑器，实时编辑与预览，支持 GitHub 风格 Markdown 语法',
    keywords: 'Markdown,Markdown编辑器,在线编辑器,markdown在线预览',
    tips: [
      '左侧输入 Markdown 文本，右侧实时渲染预览结果',
      '支持 GFM 语法：任务列表、表格、删除线、围栏代码块等',
      '可复制渲染后的 HTML 片段用于其他页面',
    ],
  },
  {
    slug: 'tax',
    name: '综合所得年度汇算',
    category: 'auxiliary',
    icon: 'calculator',
    desc: '个人所得税综合所得年度汇算，对比年终奖单独计税与并入综合所得计税的退税差异',
    metaDescription: '个人所得税综合所得年度汇算在线计算，对比年终奖单独计税和并入综合所得税两种方案',
    keywords: '个人所得税,综合所得年度汇算,年终奖单独计税,个税计算器',
    tips: [
      '收入合计：个税 App「收入纳税明细查询」中的年度收入合计（包含年终奖）',
      '已申报税额合计：个税 App 年度收入纳税明细中已缴纳的税额合计',
      '专项扣除合计：全年五险一金个人缴纳部分的总和',
      '专项附加扣除合计：子女教育、住房租金、赡养老人等全年扣除合计',
      '全年一次性奖金收入：有年终奖时填写对应收入，否则填 0 或留空',
    ],
  },
  {
    slug: 'interest-rate',
    name: '利率计算器',
    category: 'auxiliary',
    icon: 'percentage',
    desc: '根据本金、年利率和存款天数预估利息收益，或根据收益反推年化收益率',
    metaDescription: '年利率、利息收益、年化收益率在线计算器',
    keywords: '利率计算,利息计算,年化收益率,在线工具',
    tips: [
      '计算利息收益：已知本金、年利率和存款天数，按一年 365 天预估到期收益',
      '计算年化收益率：已知本金、存款天数和利息收入，反推年化利率',
    ],
  },
  {
    slug: 'regex',
    name: '正则表达式测试',
    category: 'develop',
    icon: 'code',
    desc: '在线测试正则表达式，实时高亮匹配内容并查看全部匹配结果，支持常用修饰符',
    metaDescription: '正则表达式在线测试工具，支持 JavaScript 正则语法、常用修饰符与匹配高亮',
    keywords: '正则表达式,正则测试,Regular Expression,在线工具',
    tips: [
      '输入待匹配文本与正则表达式，点击「开始匹配」执行测试',
      '默认使用全局匹配 g，可自行填写 i、m、s、u 等修饰符',
      '本工具基于浏览器原生 JavaScript 正则引擎实现'],
  },
  {
    slug: 'base64',
    name: 'Base64 编解码',
    category: 'develop',
    icon: 'lock',
    desc: '文本与 Base64 编码相互转换，默认按 UTF-8 处理中文内容',
    metaDescription: 'Base64 编码和解码在线工具，支持 UTF-8 中文文本',
    keywords: 'Base64,编码,解码,在线工具',
    tips: [
      '输入原始文本后点击「Base64 编码」得到编码结果',
      '输入 Base64 字符串后点击「Base64 解码」还原原始文本',
      '默认使用 UTF-8 编码，支持中文与常见符号'],
  },
  {
    slug: 'json2yaml',
    name: 'JSON/YAML 互转',
    category: 'develop',
    icon: 'swap',
    desc: 'JSON 与 YAML 格式互相转换，格式化输出并支持结果复制',
    metaDescription: 'JSON 与 YAML 互相转换工具，在线格式化转换',
    keywords: 'JSON,YAML,格式转换,在线工具',
    tips: [
      '输入有效 JSON 后点击「JSON 转 YAML」生成 YAML 文本',
      '输入有效 YAML 后点击「YAML 转 JSON」生成格式化 JSON',
      '转换失败时会在结果区提示具体的解析错误'],
  },
  {
    slug: 'timestamp',
    name: '时间戳转换',
    category: 'develop',
    icon: 'clock-o',
    desc: 'Unix 时间戳与本地日期时间互相转换，支持秒与毫秒单位切换',
    metaDescription: '在线时间戳转换工具，支持秒和毫秒互换与日期时间互转',
    keywords: '时间戳,时间转换,日期转换,在线工具',
    tips: [
      '时间戳表示距 1970-01-01 00:00:00 UTC 的秒数或毫秒数',
      '时间戳转日期时间：支持秒 (s) 与毫秒 (ms) 单位',
      '日期时间转时间戳：格式为 YYYY-MM-DD HH:mm:ss，按浏览器本地时区解析'],
  },
]

export function findTool(slug) {
  return TOOLS.find((tool) => tool.slug === slug) || null
}

export function toolsByCategory(categoryKey) {
  return TOOLS.filter((tool) => tool.category === categoryKey)
}
