// Line icons for products and categories (24×24 grid, round caps).
// Strokes don't scale with size, so the same icon looks crisp on a 30px
// thumbnail and on the 120px product sheet. Add a key here and reference it
// from the catalog (`products.icon` / `categories.icon`).
import type { ReactNode } from 'react'

const ICONS: Record<string, ReactNode> = {
  headphones: (
    <>
      <path d="M4 14.5V12a8 8 0 0 1 16 0v2.5" />
      <rect x="3" y="13.5" width="4.5" height="7" rx="2" />
      <rect x="16.5" y="13.5" width="4.5" height="7" rx="2" />
    </>
  ),
  speaker: (
    <>
      <rect x="5.5" y="2.5" width="13" height="19" rx="3.5" />
      <circle cx="12" cy="14.5" r="3.6" />
      <circle cx="12" cy="7.2" r="1.3" />
    </>
  ),
  projector: (
    <>
      <rect x="2.5" y="7.5" width="19" height="10" rx="2.5" />
      <circle cx="15.5" cy="12.5" r="3" />
      <path d="M6 11h3M6 14h3M6 17.5v2M18 17.5v2" />
    </>
  ),
  camera: (
    <>
      <path d="M4 7.5h2.8l1.6-2.5h7.2l1.6 2.5H20a1.5 1.5 0 0 1 1.5 1.5v9.5A1.5 1.5 0 0 1 20 20H4a1.5 1.5 0 0 1-1.5-1.5V9A1.5 1.5 0 0 1 4 7.5Z" />
      <circle cx="12" cy="13.5" r="3.6" />
      <path d="M18 10.5h.01" />
    </>
  ),
  watch: (
    <>
      <rect x="5.5" y="6" width="13" height="12" rx="3.5" />
      <path d="m8.8 6 .7-3h5l.7 3M8.8 18l.7 3h5l.7-3M12 9.3V12l1.8 1.3" />
    </>
  ),
  charger: (
    <>
      <rect x="2.5" y="7" width="16.5" height="10" rx="2.5" />
      <path d="M21.5 10.5v3M11.6 8.8 9 12.4h3.4L9.8 16" />
    </>
  ),
  wallet: (
    <>
      <path d="M5 7.5V6.5A1.5 1.5 0 0 1 6.5 5H17a1.5 1.5 0 0 1 1.5 1.5v1" />
      <rect x="3" y="7.5" width="18" height="12" rx="2.5" />
      <path d="M21 11.5h-4a2 2 0 0 0 0 4h4" />
    </>
  ),
  cable: (
    <>
      <path d="M9 2.5v4M15 2.5v4M7 6.5h10v4a5 5 0 0 1-10 0v-4ZM12 15.5v6" />
    </>
  ),
  lamp: (
    <>
      <path d="M9.2 17.5h5.6M10 21h4M12 2.8a6.2 6.2 0 0 0-3.6 11.3c.6.4.9 1 .9 1.7v.2h5.4v-.2c0-.7.3-1.3.9-1.7A6.2 6.2 0 0 0 12 2.8Z" />
    </>
  ),
  diffuser: (
    <>
      <path d="M12 2.8s-5.5 6-5.5 10.2a5.5 5.5 0 0 0 11 0C17.5 8.8 12 2.8 12 2.8Z" />
      <path d="M9.6 13.6A2.4 2.4 0 0 0 12 16" />
    </>
  ),
  textile: (
    <>
      <path d="M3.5 7.5 12 3.8l8.5 3.7L12 11.2 3.5 7.5Z" />
      <path d="m3.5 12 8.5 3.7 8.5-3.7M3.5 16.5l8.5 3.7 8.5-3.7" />
    </>
  ),
  coffee: (
    <>
      <path d="M4.5 9h11.5v4.5a5 5 0 0 1-5 5H9.5a5 5 0 0 1-5-5V9Z" />
      <path d="M16 10.5h1.5a2.5 2.5 0 0 1 0 5H16M8 3.5v2.5M11.5 3.5v2.5M3.5 21h14" />
    </>
  ),
  devices: (
    <>
      <rect x="2.5" y="4.5" width="14" height="10" rx="1.8" />
      <path d="M1.5 18.5h11" />
      <rect x="15.5" y="8.5" width="6" height="11" rx="1.6" />
      <path d="M18.5 17h.01" />
    </>
  ),
  home: (
    <>
      <path d="M3.8 10.2 12 3.8l8.2 6.4v8.8a1.5 1.5 0 0 1-1.5 1.5H5.3a1.5 1.5 0 0 1-1.5-1.5v-8.8Z" />
      <path d="M9.5 20.5v-6h5v6" />
    </>
  ),
  box: (
    <>
      <path d="M12 3 20 7v10l-8 4-8-4V7l8-4Z" />
      <path d="m4 7 8 4 8-4M12 11v10M8 5l8 4" />
    </>
  ),
}

/** Icons offered in the product editor (category icons last). */
export const ICON_KEYS = Object.keys(ICONS)

export function hasIcon(name?: string): boolean {
  return !!name && name in ICONS
}

interface Props {
  name?: string
  size?: number | string
  className?: string
}

/** Renders a catalog icon by key; unknown keys fall back to a package. */
export function ProductIcon({ name, size = 24, className }: Props) {
  return (
    <svg
      className={className}
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {ICONS[name ?? ''] ?? ICONS.box}
    </svg>
  )
}
