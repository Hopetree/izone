import { Button, Modal, Spin } from 'antd'
import { sanitizePreviewHtml } from '../utils'

export default function MarkdownPreviewModal({
  open,
  title,
  heading,
  codeLabel,
  loading,
  loadingText = '加载预览内容…',
  html,
  emptyText = '暂无可预览内容',
  onCancel,
}) {
  return (
    <Modal
      open={open}
      title={title}
      onCancel={onCancel}
      width={860}
      destroyOnClose
      footer={[
        <Button key="close" onClick={onCancel}>关闭</Button>,
      ]}
    >
      <div className="prompt-preview">
        <div className="prompt-preview__head">
          <span className="prompt-preview__name">{heading}</span>
          {codeLabel ? <code className="prompt-slug-code">{codeLabel}</code> : null}
        </div>
        {loading ? (
          <div className="prompt-preview__loading"><Spin tip={loadingText} /></div>
        ) : html ? (
          <div
            className="markdown-preview prompt-preview__content"
            dangerouslySetInnerHTML={{ __html: sanitizePreviewHtml(html) }}
          />
        ) : (
          <div className="markdown-preview prompt-preview__content">
            <div className="markdown-preview__empty">{emptyText}</div>
          </div>
        )}
      </div>
    </Modal>
  )
}
