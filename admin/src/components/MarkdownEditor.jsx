import { Col, Form, Input, Row } from 'antd'

export default function MarkdownEditor({
  name = 'body',
  textareaRef,
  placeholder,
  rules,
  previewHtml,
  emptyPreview = '点击「预览」查看渲染效果',
}) {
  return (
    <Row gutter={16}>
      <Col xs={24} lg={12}>
        <Form.Item name={name} rules={rules} style={{ marginBottom: 0 }}>
          <Input.TextArea
            ref={textareaRef}
            rows={24}
            placeholder={placeholder}
            className="markdown-editor-input"
          />
        </Form.Item>
      </Col>
      <Col xs={24} lg={12}>
        <div
          className="markdown-preview"
          dangerouslySetInnerHTML={{
            __html: previewHtml || `<div class="markdown-preview__empty">${emptyPreview}</div>`,
          }}
        />
      </Col>
    </Row>
  )
}
