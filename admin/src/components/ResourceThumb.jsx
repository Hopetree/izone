import { useEffect, useState } from 'react'
import { Image } from 'antd'
import { PictureOutlined } from '@ant-design/icons'
import { mediaUrl } from '../utils'

export default function ResourceThumb({
  src,
  alt = '',
  width = 36,
  height = 36,
  fit = 'cover',
  radius = 4,
  preview = false,
  icon = <PictureOutlined />,
  className = '',
}) {
  const [broken, setBroken] = useState(false)
  const [loaded, setLoaded] = useState(false)
  useEffect(() => {
    setBroken(false)
    setLoaded(false)
  }, [src])

  const url = mediaUrl(src)
  const style = { width, height, borderRadius: radius }
  const placeholder = (
    <span className="resource-thumb__placeholder" aria-hidden="true">{icon}</span>
  )
  if (!url || broken) {
    return (
      <span
        className={`resource-thumb resource-thumb--fallback ${className}`.trim()}
        style={style}
        title={alt ? `${alt}（暂无图片）` : '暂无图片'}
        aria-label={alt ? `${alt} 暂无图片` : '暂无图片'}
      >
        {icon}
      </span>
    )
  }
  if (preview) {
    return (
      <span className={`resource-thumb resource-thumb--preview ${className}`.trim()} style={style}>
        <Image
          src={url}
          alt={alt}
          width={width}
          height={height}
          placeholder={placeholder}
          onError={() => setBroken(true)}
          style={{ objectFit: fit, borderRadius: radius }}
        />
      </span>
    )
  }
  return (
    <span className={`resource-thumb resource-thumb--image ${className}`.trim()} style={style} title={alt || undefined}>
      {!loaded ? placeholder : null}
      <img
        src={url}
        alt={alt}
        loading="lazy"
        onLoad={() => setLoaded(true)}
        onError={() => setBroken(true)}
        style={{ objectFit: fit, borderRadius: radius, opacity: loaded ? 1 : 0 }}
      />
    </span>
  )
}
