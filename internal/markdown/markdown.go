// Package markdown renders article Markdown using goldmark + Chroma while
// preserving the custom extensions used by the legacy Django blog:
//
//   - ~~del~~ (GFM strikethrough)
//   - icon:name inline Font Awesome icons
//   - ::: primary|success|danger|warning|info|secondary [title] alert blocks
//   - :::: code-group with nested ::: code-item <name> tabs
//   - ```mermaid fenced blocks -> <pre class="mermaid">
//   - tables wrapped in a horizontally scrollable container
//   - task lists, footnotes, definition lists, auto heading IDs and TOC
package markdown

import (
	"bytes"
	"fmt"
	stdhtml "html"
	"regexp"
	"strings"
	"unicode"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type Result struct {
	HTML       string `json:"html"`
	TOC        string `json:"toc"`
	HasMermaid bool   `json:"has_mermaid"`
}

type renderState struct {
	hasMermaid bool
	blockSeq   int
	blocks     map[string]string
}

var (
	alertStartRe    = regexp.MustCompile(`^\s*:{3}\s+(primary|secondary|success|danger|warning|info)(?:\s+(.*))?\s*$`)
	colonFenceRe    = regexp.MustCompile(`^\s*:{3,}\s*$`)
	codeGroupRe     = regexp.MustCompile(`^\s*:{4,}\s*code-group\s*$`)
	outerColonFence = regexp.MustCompile(`^\s*:{4,}\s*$`)
	codeItemRe      = regexp.MustCompile(`^\s*:{3,}\s*code-item\s+(.+?)\s*$`)
	iconTokenRe     = regexp.MustCompile(`^([ \t]*)icon:([a-z0-9-]+)`)
	alertIconDict   = map[string]string{
		"primary":   "info-circle",
		"secondary": "info-circle",
		"success":   "info-circle",
		"danger":    "warning",
		"warning":   "warning",
		"info":      "info-circle",
	}
)

// Render converts Markdown to HTML, TOC and mermaid flag.
func Render(src string) Result {
	st := &renderState{blocks: make(map[string]string)}
	expanded := preprocess(src, st)

	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.DefinitionList,
			extension.Linkify,
			&iconExtension{},
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			gmhtml.WithUnsafe(),
			renderer.WithNodeRenderers(util.Prioritized(&customRenderer{state: st}, 100)),
		),
	)

	doc := md.Parser().Parse(text.NewReader([]byte(expanded)))
	wrapTables(doc)
	headings := collectHeadings(doc, []byte(expanded))

	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, []byte(expanded), doc); err != nil {
		return Result{HTML: stdhtml.EscapeString(src)}
	}
	out := expandPlaceholders(buf.String(), st.blocks)
	return Result{
		HTML:       out,
		TOC:        buildTOC(headings),
		HasMermaid: st.hasMermaid,
	}
}

// preprocess extracts custom ::: blocks into placeholders and recursively
// renders their inner Markdown.
func preprocess(src string, st *renderState) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out []string
	for i := 0; i < len(lines); {
		line := lines[i]

		if codeGroupRe.MatchString(line) {
			// Collect until outer closing :::: fence.
			j := i + 1
			for j < len(lines) && !outerColonFence.MatchString(lines[j]) {
				j++
			}
			inner := strings.Join(lines[i+1:j], "\n")
			block := renderCodeGroup(inner, st)
			placeholder := fmt.Sprintf("<!--IZONEBLOCK%d-->", st.blockSeq)
			st.blockSeq++
			st.blocks[placeholder] = block
			out = append(out, "", placeholder, "")
			i = j + 1
			continue
		}

		if m := alertStartRe.FindStringSubmatch(line); m != nil {
			typ, title := m[1], strings.TrimSpace(m[2])
			j := i + 1
			for j < len(lines) && !colonFenceRe.MatchString(lines[j]) {
				j++
			}
			inner := strings.Join(lines[i+1:j], "\n")
			innerHTML := preprocess(inner, st)
			rendered := renderFragment(innerHTML, st)
			icon := alertIconDict[typ]
			var sb strings.Builder
			sb.WriteString(`<div class="alert alert-` + typ + `" role="alert">`)
			if title != "" {
				sb.WriteString(`<p><strong>` + inlineIconSVG(icon, "md-alert-icon") + `<span>` + stdhtml.EscapeString(title) + `</span></strong></p>`)
			}
			sb.WriteString(rendered)
			sb.WriteString(`</div>`)
			placeholder := fmt.Sprintf("<!--IZONEBLOCK%d-->", st.blockSeq)
			st.blockSeq++
			st.blocks[placeholder] = sb.String()
			out = append(out, "", placeholder, "")
			i = j + 1
			continue
		}

		out = append(out, line)
		i++
	}
	return strings.Join(out, "\n")
}

func renderCodeGroup(inner string, st *renderState) string {
	lines := strings.Split(strings.ReplaceAll(inner, "\r\n", "\n"), "\n")
	type item struct {
		name string
		body string
	}
	var items []item
	var curName string
	var curBody []string
	inItem := false
	inFence := false
	flush := func() {
		if inItem {
			items = append(items, item{name: curName, body: strings.Join(curBody, "\n")})
		}
		curBody = nil
		inItem = false
	}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			if inItem {
				curBody = append(curBody, line)
			}
			continue
		}
		if inFence {
			if inItem {
				curBody = append(curBody, line)
			}
			continue
		}
		if m := codeItemRe.FindStringSubmatch(line); m != nil {
			flush()
			curName = strings.TrimSpace(m[1])
			inItem = true
			continue
		}
		if inItem && strings.TrimSpace(line) == ":::" {
			flush()
			continue
		}
		if inItem {
			curBody = append(curBody, line)
		}
	}
	flush()
	if len(items) == 0 {
		return ""
	}

	st.blockSeq++
	uid := fmt.Sprintf("%d", st.blockSeq)
	var sb strings.Builder
	sb.WriteString(`<div class="code-group-wrap"><nav class="nav-code-group"><div class="nav nav-tabs" role="tablist" id="tab-list-nav-` + uid + `">`)
	for idx, it := range items {
		cls := "nav-item nav-link"
		selected := "false"
		if idx == 0 {
			cls += " active"
			selected = "true"
		}
		sb.WriteString(fmt.Sprintf(`<a class="%s" id="nav-%s-%d-tab" data-toggle="tab" href="#nav-%s-%d" role="tab" aria-controls="nav-%s-%d" aria-selected="%s">%s</a>`,
			cls, uid, idx, uid, idx, uid, idx, selected, stdhtml.EscapeString(it.name)))
	}
	sb.WriteString(`</div></nav><div class="tab-content code-group" id="nav-` + uid + `">`)
	for idx, it := range items {
		cls := "tab-pane fade"
		if idx == 0 {
			cls += " show active"
		}
		bodyHTML := renderFragment(preprocess(it.body, st), st)
		sb.WriteString(fmt.Sprintf(`<div class="%s" id="nav-%s-%d" role="tabpanel" data-code-id="%s-%d" data-code-name="%s" aria-labelledby="nav-%s-%d-tab">%s</div>`,
			cls, uid, idx, uid, idx, stdhtml.EscapeString(it.name), uid, idx, bodyHTML))
	}
	sb.WriteString(`</div></div>`)
	return sb.String()
}

// renderFragment renders an already-preprocessed Markdown fragment without
// re-running the custom block preprocessor recursively forever.
func renderFragment(src string, st *renderState) string {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Footnote,
			extension.DefinitionList,
			extension.Linkify,
			&iconExtension{},
		),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(
			gmhtml.WithUnsafe(),
			renderer.WithNodeRenderers(util.Prioritized(&customRenderer{state: st}, 100)),
		),
	)
	doc := md.Parser().Parse(text.NewReader([]byte(src)))
	wrapTables(doc)
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, []byte(src), doc); err != nil {
		return stdhtml.EscapeString(src)
	}
	out := expandPlaceholders(buf.String(), st.blocks)
	return out
}

func expandPlaceholders(s string, blocks map[string]string) string {
	// Blocks can contain nested placeholders (e.g. alerts inside code items),
	// so repeat until everything is expanded.
	for pass := 0; pass <= len(blocks); pass++ {
		changed := false
		for placeholder, block := range blocks {
			if strings.Contains(s, placeholder) {
				s = strings.ReplaceAll(s, placeholder, block)
				s = strings.ReplaceAll(s, "<p>"+placeholder+"</p>", block)
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	return s
}

// ---------- goldmark custom nodes & renderer ----------

type tableWrapNode struct {
	ast.BaseBlock
}

var kindTableWrap = ast.NewNodeKind("IZONETableWrap")

func (n *tableWrapNode) Kind() ast.NodeKind { return kindTableWrap }

func (n *tableWrapNode) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

func wrapTables(n ast.Node) {
	for c := n.FirstChild(); c != nil; {
		next := c.NextSibling()
		if c.Kind() == east.KindTable {
			wrapper := &tableWrapNode{}
			n.ReplaceChild(n, c, wrapper)
			wrapper.AppendChild(wrapper, c)
		} else {
			wrapTables(c)
		}
		c = next
	}
}

type customRenderer struct {
	state *renderState
}

func (r *customRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.renderFencedCode)
	reg.Register(ast.KindCodeBlock, r.renderCodeBlock)
	reg.Register(kindTableWrap, r.renderTableWrap)
}

func (r *customRenderer) renderTableWrap(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString(`<div class="table-wrap table-responsive">`)
	} else {
		_, _ = w.WriteString(`</div>`)
	}
	return ast.WalkContinue, nil
}

func (r *customRenderer) renderFencedCode(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)
	lang := strings.TrimSpace(string(n.Language(source)))
	var sb strings.Builder
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		sb.Write(line.Value(source))
	}
	r.writeCode(w, lang, sb.String())
	return ast.WalkContinue, nil
}

func (r *customRenderer) renderCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.CodeBlock)
	var sb strings.Builder
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		sb.Write(line.Value(source))
	}
	r.writeCode(w, "", sb.String())
	return ast.WalkContinue, nil
}

func (r *customRenderer) writeCode(w util.BufWriter, lang, code string) {
	if strings.EqualFold(lang, "mermaid") {
		r.state.hasMermaid = true
		_, _ = w.WriteString(`<pre class="mermaid">`)
		_, _ = w.WriteString(stdhtml.EscapeString(strings.TrimRight(code, "\n")))
		_, _ = w.WriteString(`</pre>`)
		return
	}
	if lang == "" {
		lang = "text"
	}
	lexer := lexers.Get(lang)
	if lexer == nil {
		// Unknown language: still show a code block with escaped plain text.
		_, _ = w.WriteString(`<div class="codehilite"><pre class="chroma"><code class="language-` + stdhtml.EscapeString(lang) + `">` + stdhtml.EscapeString(code) + `</code></pre></div>`)
		return
	}
	lexer = chroma.Coalesce(lexer)
	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		_, _ = w.WriteString(`<div class="codehilite"><pre class="chroma"><code class="language-` + stdhtml.EscapeString(lang) + `">` + stdhtml.EscapeString(code) + `</code></pre></div>`)
		return
	}
	formatter := chromahtml.New(
		chromahtml.WithClasses(true),
		chromahtml.WithPreWrapper(&codePreWrapper{lang: stdhtml.EscapeString(lang)}),
	)
	var buf bytes.Buffer
	if err := formatter.Format(&buf, styles.Fallback, iterator); err != nil {
		_, _ = w.WriteString(`<div class="codehilite"><pre class="chroma"><code class="language-` + stdhtml.EscapeString(lang) + `">` + stdhtml.EscapeString(code) + `</code></pre></div>`)
		return
	}
	_, _ = w.WriteString(buf.String())
}

type codePreWrapper struct {
	lang string
}

func (w *codePreWrapper) Start(code bool, styleAttr string) string {
	return `<div class="codehilite"><pre` + styleAttr + `><code class="language-` + w.lang + `">`
}

func (w *codePreWrapper) End(code bool) string {
	return `</code></pre></div>`
}

// ---------- inline icon extension ----------

type iconExtension struct{}

func (e *iconExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithInlineParsers(util.Prioritized(&iconParser{}, 500)))
}

type iconParser struct{}

func (p *iconParser) Trigger() []byte { return []byte{'i', ' '} }

func (p *iconParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, _ := block.PeekLine()
	m := iconTokenRe.FindSubmatch(line)
	if m == nil {
		return nil
	}
	leading := string(m[1])
	name := string(m[2])
	block.Advance(len(m[0]))
	n := ast.NewString([]byte(leading + inlineIconSVG(name, "md-icon")))
	n.SetCode(true)
	return n
}

// ---------- TOC ----------

type headingItem struct {
	level int
	id    string
	text  string
}

func collectHeadings(doc ast.Node, source []byte) []headingItem {
	var items []headingItem
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		idVal, ok := h.AttributeString("id")
		if !ok {
			return ast.WalkContinue, nil
		}
		id := ""
		switch v := idVal.(type) {
		case []byte:
			id = string(v)
		case string:
			id = v
		}
		text := headingText(h, source)
		if id != "" && text != "" {
			items = append(items, headingItem{level: h.Level, id: id, text: text})
		}
		return ast.WalkContinue, nil
	})
	return items
}

func headingText(n ast.Node, source []byte) string {
	var sb strings.Builder
	_ = ast.Walk(n, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || child == n {
			return ast.WalkContinue, nil
		}
		switch v := child.(type) {
		case *ast.Text:
			sb.Write(v.Segment.Value(source))
		case *ast.String:
			sb.Write(v.Value)
		case *ast.CodeSpan:
			// handled by children Text nodes
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(sb.String())
}

type tocNode struct {
	heading  headingItem
	children []*tocNode
}

func buildTOC(headings []headingItem) string {
	if len(headings) == 0 {
		return ""
	}
	root := &tocNode{heading: headingItem{level: 0}}
	stack := []*tocNode{root}
	for _, h := range headings {
		node := &tocNode{heading: h}
		for len(stack) > 1 && stack[len(stack)-1].heading.level >= h.level {
			stack = stack[:len(stack)-1]
		}
		parent := stack[len(stack)-1]
		parent.children = append(parent.children, node)
		stack = append(stack, node)
	}
	var sb strings.Builder
	sb.WriteString(`<div class="toc">`)
	renderTOCList(&sb, root.children)
	sb.WriteString(`</div>`)
	return sb.String()
}

func renderTOCList(sb *strings.Builder, nodes []*tocNode) {
	if len(nodes) == 0 {
		return
	}
	sb.WriteString(`<ul>`)
	for _, n := range nodes {
		sb.WriteString(`<li><a href="#` + stdhtml.EscapeString(n.heading.id) + `">` + stdhtml.EscapeString(n.heading.text) + `</a>`)
		if len(n.children) > 0 {
			renderTOCList(sb, n.children)
		}
		sb.WriteString(`</li>`)
	}
	sb.WriteString(`</ul>`)
}

// Slugify makes a URL slug for articles/categories/tags. It keeps CJK
// characters (unlike Django's ASCII-only slugify) and collapses whitespace.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_' || unicode.IsSpace(r) || r == '.':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func inlineIconSVG(name, class string) string {
	key := strings.ToLower(name)
	if strings.HasPrefix(key, "fa-") {
		key = key[3:]
	}
	ds, ok := mdIconPaths[key]
	if !ok {
		ds, ok = mdIconPaths["link"]
	}
	if !ok {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(`<svg class="` + class + `" viewBox="64 64 896 896" width="1em" height="1em" fill="currentColor" aria-hidden="true">`)
	for _, d := range ds {
		sb.WriteString(`<path d="` + stdhtml.EscapeString(d) + `"></path>`)
	}
	sb.WriteString(`</svg>`)
	return sb.String()
}
