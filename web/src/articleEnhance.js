let mermaidLoading = null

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
    btn.addEventListener('click', () => {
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
    root.querySelectorAll('pre.mermaid').forEach((el) => { el.removeAttribute('data-processed') })
    loadMermaid().then((mermaid) => {
      mermaid.initialize({ startOnLoad: false })
      mermaid.run({ nodes: root.querySelectorAll('pre.mermaid') }).catch(() => {})
    }).catch(() => {})
  }
}

// Enhance note content HTML (used inside note cards / viewer).
export function enhanceNoteContent(root) {
  if (!root) return
  root.querySelectorAll('.codehilite').forEach((block) => {
    if (block.dataset.enhanced) return
    block.dataset.enhanced = '1'
    const code = block.querySelector('pre code')
    if (!code) return
    const btn = document.createElement('button')
    btn.type = 'button'
    btn.textContent = '复制'
    btn.className = 'note-copy-btn'
    btn.style.cssText = 'position:absolute;top:6px;right:10px;font-size:12px;padding:2px 8px;border-radius:6px;border:1px solid #555;background:rgba(0,0,0,.35);color:#ddd;cursor:pointer;'
    block.classList.add('has-copy')
    block.style.position = 'relative'
    btn.addEventListener('click', (e) => {
      e.stopPropagation()
      copyText(code.textContent).then(() => {
        btn.textContent = '已复制'
        setTimeout(() => { btn.textContent = '复制' }, 1500)
      })
    })
    block.appendChild(btn)
  })
}
