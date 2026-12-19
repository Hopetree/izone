import { useId } from 'react'

export default function BrandMark({ size = 30, className = '' }) {
  const gradientId = `izone-brand-${useId().replace(/:/g, '')}`
  return (
    <svg
      className={`brand-mark ${className}`.trim()}
      width={size}
      height={size}
      viewBox="0 0 48 48"
      aria-hidden="true"
      focusable="false"
    >
      <defs>
        <linearGradient id={gradientId} x1="4" y1="2" x2="44" y2="46" gradientUnits="userSpaceOnUse">
          <stop stopColor="#1e3a8a" />
          <stop offset=".48" stopColor="#172554" />
          <stop offset="1" stopColor="#020617" />
        </linearGradient>
      </defs>
      <rect width="48" height="48" rx="13" fill={`url(#${gradientId})`} />
      <rect x="7" y="7" width="34" height="34" rx="9.5" fill="none" stroke="#93c5fd" strokeOpacity=".22" />
      <g transform="translate(24 25) scale(1.16) translate(-24 -25)">
        <rect x="12.8" y="12" width="22.4" height="6.1" rx="3.05" fill="#fff" />
        <path d="M20.5 18.2h7V26c0 5-1.5 8.8-3.5 12-2-3.2-3.5-7-3.5-12z" fill="#fff" />
        <circle cx="24" cy="27.2" r="2" fill="#172554" />
      </g>
    </svg>
  )
}
