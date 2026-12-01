/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_SHOP_NAME?: string
  readonly VITE_PAYMENT_MINUTES?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
