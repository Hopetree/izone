import { useEffect, useState } from 'react'
import { Button, Input, Space, Upload, message } from 'antd'
import { PictureOutlined, UploadOutlined } from '@ant-design/icons'
import { api } from '../api'
import { mediaUrl } from '../utils'

export default function ImageInput({ value, onChange, placeholder = '图片地址或上传', aspectRatio, hint, imgFit = 'cover' }) {
  const [broken, setBroken] = useState(false)
  useEffect(() => { setBroken(false) }, [value])
  const url = mediaUrl(value)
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
      {value && url ? (
        <div style={{ marginTop: 10 }}>
          {aspectRatio ? (
            <div className="image-input-ratio" style={{ aspectRatio }}>
              {broken ? (
                <span className="image-input-placeholder"><PictureOutlined /><span>图片无法加载</span></span>
              ) : (
                <img src={url} alt="预览" style={{ objectFit: imgFit }} onError={() => setBroken(true)} />
              )}
            </div>
          ) : broken ? (
            <span className="image-input-placeholder image-input-placeholder--plain"><PictureOutlined /><span>图片无法加载</span></span>
          ) : (
            <img src={url} alt="预览" style={{ maxHeight: 110, maxWidth: '100%', borderRadius: 6, border: '1px solid var(--adm-border)', padding: 4 }} onError={() => setBroken(true)} />
          )}
        </div>
      ) : null}
      {hint ? <div className="image-input-hint">{hint}</div> : null}
    </div>
  )
}
