import { App as AntdApp, Button } from 'antd'
import { CopyOutlined } from '@ant-design/icons'

export default function CodeBlock({ title, code }) {
  const { message } = AntdApp.useApp()
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(code)
      message.success('已复制到剪贴板')
    } catch {
      message.error('复制失败，请手动复制')
    }
  }
  return (
    <div className="docs-code-block">
      <div className="docs-code-block__head">
        <span>{title}</span>
        <Button size="small" type="text" icon={<CopyOutlined />} onClick={copy}>复制</Button>
      </div>
      <pre className="docs-code"><code>{code}</code></pre>
    </div>
  )
}
