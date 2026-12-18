package markdown

import (
	"strings"
	"testing"
)

func TestRenderExtensions(t *testing.T) {
	src := "# 标题\n\nHello **world** ~~del~~ icon:star\n\n## 二级\n\n::: primary 提示标题\n这是**提示**内容\n:::\n\n```python\ndef hello():\n    return 1\n```\n\n:::: code-group\n\n::: code-item a.py\n\n```python\nprint(1)\n```\n:::\n\n::: code-item b.go\n\n```go\nfmt.Println(1)\n```\n:::\n\n::::\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```mermaid\ngraph TD; A-->B;\n```\n"
	res := Render(src)
	for _, want := range []string{`<svg class="md-icon"`, `class="md-alert-icon"`, `alert alert-primary`, `code-group`, `b.go`, `table-wrap table-responsive`, `class="mermaid"`, `<div class="toc">`} {
		if !strings.Contains(res.HTML, want) && !strings.Contains(res.TOC, want) {
			t.Errorf("missing %q in output:\n%s\nTOC:%s", want, res.HTML, res.TOC)
		}
	}
	if !res.HasMermaid {
		t.Errorf("expected HasMermaid")
	}
	if strings.Contains(res.HTML, "icon:star") {
		t.Errorf("icon syntax not converted")
	}
}
