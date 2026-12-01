import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from './app/App'
import { ToastProvider } from './components/Toast'
import { initTelegram } from './lib/telegram'
import { AppProvider } from './store/app'
import { CartProvider } from './store/cart'
import './styles/tokens.css'
import './styles/base.css'

initTelegram()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ToastProvider>
      <AppProvider>
        <CartProvider>
          <App />
        </CartProvider>
      </AppProvider>
    </ToastProvider>
  </StrictMode>,
)
