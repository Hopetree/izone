let mermaidLoading = null
let mermaidQueue = Promise.resolve()
let mermaidThemeObserver = null

const MERMAID_DARK_CONFIG = {
  startOnLoad: false,
  theme: 'dark',
  themeVariables: {
    background: '#111d31',
    primaryColor: '#15233a',
    mainBkg: '#15233a',
    primaryTextColor: '#e7eef8',
    primaryBorderColor: '#38bdf8',
    secondaryColor: '#172a46',
    tertiaryColor: '#0f1a2e',
    lineColor: '#8fa3bc',
    textColor: '#e7eef8',
    nodeBorder: '#38bdf8',
    actorBkg: '#15233a',
    actorBorder: '#38bdf8',
    actorTextColor: '#e7eef8',
    actorLineColor: '#607894',
    signalColor: '#cbd5e1',
    signalTextColor: '#e7eef8',
    labelBoxBkgColor: '#15233a',
    labelBoxBorderColor: '#38bdf8',
    labelTextColor: '#e7eef8',
    loopTextColor: '#cbd5e1',
    noteBkgColor: '#fff3b0',
    noteBorderColor: '#f59e0b',
    noteTextColor: '#3b2f0b',
    activationBkgColor: '#1e3a8a',
    activationBorderColor: '#60a5fa',
    sequenceNumberColor: '#0f172a',
    fontFamily: '-apple-system, BlinkMacSystemFont, "Inter", "Segoe UI", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif',
  },
}

const MERMAID_LABEL_DARK = { r: 15, g: 23, b: 42 }
const MERMAID_LABEL_LIGHT = { r: 248, g: 250, b: 252 }

function parseRgbColor(value) {
  const match = String(value || '').match(/rgba?\(\s*([\d.]+)[,\s]+([\d.]+)[,\s]+([\d.]+)(?:[,/\s]+([\d.]+))?\s*\)/)
  if (!match) return null
  return {
    r: Number(match[1]),
    g: Number(match[2]),
    b: Number(match[3]),
    a: match[4] === undefined ? 1 : Number(match[4]),
  }
}

function relativeLuminance({ r, g, b }) {
  const convert = (v) => {
    const c = Math.max(0, Math.min(255, v)) / 255
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  }
  return 0.2126 * convert(r) + 0.7152 * convert(g) + 0.0722 * convert(b)
}

function contrastRatio(a, b) {
  const l1 = relativeLuminance(a)
  const l2 = relativeLuminance(b)
  return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05)
}

function readableLabelColor(background) {
  return contrastRatio(background, MERMAID_LABEL_DARK) >= contrastRatio(background, MERMAID_LABEL_LIGHT)
    ? '#0f172a'
    : '#f8fafc'
}

function setMermaidLabelColor(label, color) {
  if (!label) return
  label.querySelectorAll('span, p').forEach((el) => {
    el.style.setProperty('color', color, 'important')
  })
  label.querySelectorAll('text, tspan').forEach((el) => {
    el.style.setProperty('fill', color, 'important')
  })
}

// 文章里自定义了浅色节点的流程图在暗色主题下会出现浅底白字，按实际底色修正标签颜色。
function improveMermaidContrast(root) {
  root.querySelectorAll('g.node').forEach((node) => {
    const shape = [...node.querySelectorAll('rect, polygon, circle, ellipse, path')]
      .find((el) => !el.closest('.label') && !el.closest('foreignObject'))
    if (!shape) return
    const background = parseRgbColor(getComputedStyle(shape).fill)
    if (!background || background.a < 0.5) return
    setMermaidLabelColor(node.querySelector('.label') || node, readableLabelColor(background))
  })
  root.querySelectorAll('g.cluster').forEach((cluster) => {
    const shape = [...cluster.children]
      .find((el) => el.matches?.('rect, polygon, circle, ellipse, path'))
    if (!shape) return
    const background = parseRgbColor(getComputedStyle(shape).fill)
    if (!background || background.a < 0.5) return
    setMermaidLabelColor(cluster.querySelector('.cluster-label'), readableLabelColor(background))
  })
}

function loadMermaid() {
  if (window.mermaid) return Promise.resolve(window.mermaid)
  if (mermaidLoading) return mermaidLoading
  mermaidLoading = new Promise((resolve, reject) => {
    const s = document.createElement('script')
    s.src = '/static/blog/js/mermaid/11.4.1/mermaid.min.js'
    s.onload = () => resolve(window.mermaid)
    s.onerror = reject
    document.head.appendChild(s)
  })
  return mermaidLoading
}

function renderMermaidNodes(nodes) {
  const list = Array.from(nodes || []).filter((el) => el && el.isConnected)
  if (!list.length) return mermaidQueue
  mermaidQueue = mermaidQueue.catch(() => {}).then(async () => {
    const connected = list.filter((el) => el.isConnected)
    if (!connected.length) return
    const mermaid = await loadMermaid()
    const dark = document.documentElement.getAttribute('data-theme') === 'dark'
    connected.forEach((el) => {
      if (!el.dataset.mermaidSource) el.dataset.mermaidSource = (el.textContent || '').trim()
      el.removeAttribute('data-processed')
      el.textContent = el.dataset.mermaidSource
    })
    mermaid.initialize(dark ? MERMAID_DARK_CONFIG : { startOnLoad: false })
    await mermaid.run({ nodes: connected })
    connected.forEach((el) => {
      const svg = el.querySelector('svg')
      if (svg) improveMermaidContrast(svg)
    })
  }).catch(() => {})
  return mermaidQueue
}

function ensureMermaidThemeObserver() {
  if (mermaidThemeObserver || typeof MutationObserver === 'undefined') return
  mermaidThemeObserver = new MutationObserver(() => {
    const nodes = document.querySelectorAll('pre.mermaid[data-mermaid-source]')
    if (nodes.length) renderMermaidNodes(nodes)
  })
  mermaidThemeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['data-theme'],
  })
}

function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) {
    return navigator.clipboard.writeText(text)
  }
  const ta = document.createElement('textarea')
  ta.value = text
  ta.style.position = 'fixed'
  ta.style.opacity = '0'
  document.body.appendChild(ta)
  ta.select()
  try { document.execCommand('copy') } catch {}
  ta.remove()
  return Promise.resolve()
}

// Enhance server-rendered article HTML: language label + copy button for code
// blocks, code-group tabs, mermaid rendering and image click callback.
export function enhanceArticle(root, { hasMermaid = false, onImageClick = null } = {}) {
  if (!root) return
  // code blocks
  root.querySelectorAll('.codehilite').forEach((block) => {
    if (block.dataset.enhanced) return
    block.dataset.enhanced = '1'
    const code = block.querySelector('pre code')
    if (!code) return
    let language = 'text'
    const cls = code.getAttribute('class') || ''
    const m = cls.match(/language-([^\s]+)/)
    if (m) language = m[1]
    const wrapper = document.createElement('div')
    wrapper.className = 'code-wrapper'
    const langEl = document.createElement('div')
    langEl.className = 'code-lang'
    langEl.textContent = language
    wrapper.appendChild(langEl)
    const btn = document.createElement('button')
    btn.type = 'button'
    btn.textContent = 'Copy'
    const codeText = code.textContent
    btn.addEventListener('click', (e) => {
      e.stopPropagation()
      copyText(codeText).then(() => {
        btn.textContent = 'Copied'
        setTimeout(() => { btn.textContent = 'Copy' }, 1500)
      })
    })
    block.insertBefore(btn, block.firstChild)
    block.insertBefore(wrapper, block.firstChild)
  })

  // code-group tabs
  root.querySelectorAll('.code-group').forEach((group) => {
    if (group.dataset.tabEnhanced) return
    group.dataset.tabEnhanced = '1'
    const wrap = group.closest('.code-group-wrap') || root
    const links = wrap.querySelectorAll('[data-toggle="tab"]')
    const panes = group.querySelectorAll('.tab-pane')
    links.forEach((link) => {
      link.addEventListener('click', (e) => {
        e.preventDefault()
        const target = link.getAttribute('href')
        links.forEach((l) => {
          l.classList.remove('active')
          l.setAttribute('aria-selected', 'false')
        })
        link.classList.add('active')
        link.setAttribute('aria-selected', 'true')
        panes.forEach((p) => {
          p.classList.remove('show', 'active')
          if ('#' + p.id === target) p.classList.add('show', 'active')
        })
      })
    })
  })

  // image lightbox
  if (onImageClick) {
    root.querySelectorAll('img').forEach((img) => {
      if (img.dataset.lightboxBound) return
      img.dataset.lightboxBound = '1'
      img.style.cursor = 'pointer'
      img.addEventListener('click', () => onImageClick(img.src))
    })
  }

  if (hasMermaid) {
    ensureMermaidThemeObserver()
    renderMermaidNodes(root.querySelectorAll('pre.mermaid'))
  }
}
