import { Button, Input, Space, Upload, message } from 'antd'
import { UploadOutlined } from '@ant-design/icons'
import { api } from '../api'
import { mediaUrl } from '../utils'

export default function ImageInput({ value, onChange, placeholder = '图片地址或上传' }) {
  return (
    <div>
      <Space.Compact style={{ width: '100%' }}>
        <Input value={value || ''} onChange={(e) => onChange?.(e.target.value)} placeholder={placeholder} />
        <Upload
          accept="image/*"
          showUploadList={false}
          customRequest={async ({ file, onSuccess, onError }) => {
            try {
              const res = await api.upload(file)
              onChange?.(res.url)
              onSuccess?.(res)
              message.success('上传成功')
            } catch (e) {
              message.error(e.message || '上传失败')
              onError?.(e)
            }
          }}
        >
          <Button icon={<UploadOutlined />}>上传</Button>
        </Upload>
      </Space.Compact>
      {value ? (
        <div style={{ marginTop: 10 }}>
          <img src={mediaUrl(value)} alt="预览" style={{ maxHeight: 110, maxWidth: '100%', borderRadius: 6, border: '1px solid #f0f0f0', padding: 4 }} />
        </div>
      ) : null}
    </div>
  )
}
