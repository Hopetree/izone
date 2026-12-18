<template>
  <div class="tool-panel">
    <div class="tool-actions">
      <div class="tool-actions__left">
        <button type="button" class="btn" @click="fillSample">
          <AppIcon name="edit" />载入示例
        </button>
        <button type="button" class="btn" @click="clearAll">
          <AppIcon name="clear" />清空
        </button>
        <button type="button" class="btn btn--primary" @click="copyHtml">
          <AppIcon name="copy" />复制 HTML
        </button>
      </div>
      <span v-if="notice" class="tool-inline-notice">
        <AppIcon name="check-circle" />{{ notice }}
      </span>
    </div>

    <div class="md-editor">
      <section class="md-editor__pane">
        <header class="md-editor__bar">
          <span>Markdown</span>
          <span>{{ input.length }} 字符</span>
        </header>
        <textarea
          v-model="input"
          class="tool-textarea md-editor__input"
          spellcheck="false"
          placeholder="在这里输入 Markdown 文本…"
        ></textarea>
      </section>
      <section class="md-editor__pane">
        <header class="md-editor__bar">
          <span>实时预览</span>
          <span>GFM</span>
        </header>
        <div class="md-editor__preview prose" v-html="html"></div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import { marked } from 'marked'
import { copyText } from '../../utils'
import { useNotice } from '../../composables/useNotice'

marked.setOptions({ gfm: true, breaks: true })

const sample = `# Markdown 在线编辑器

支持 **加粗**、*斜体*、~~删除线~~ 与 \`行内代码\`。

## 功能列表

- [x] 实时预览
- [x] GFM 表格与任务列表
- [ ] 更多自定义语法

## 代码块

\`\`\`go
package main

import "fmt"

func main() {
    fmt.Println("Hello, TendCode!")
}
\`\`\`

## 表格

| 工具 | 状态 |
| --- | --- |
| Markdown 编辑器 | 可用 |
| 正则测试 | 可用 |

> 提示：左侧内容会自动同步渲染到右侧预览区。
`

const input = ref(sample)
const { notice, showNotice } = useNotice()

const html = computed(() => marked.parse(input.value || ''))

function fillSample() {
  input.value = sample
}

function clearAll() {
  input.value = ''
}

async function copyHtml() {
  try {
    await copyText(html.value)
    showNotice('HTML 已复制到剪贴板')
  } catch {
    showNotice('复制失败，请手动复制')
  }
}
</script>
