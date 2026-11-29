import React from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { MotionConfig, MotionGlobalConfig } from 'framer-motion'
import { HelmetProvider } from './lib/helmet'
import App from './App.jsx'
import './index.css'

if (typeof window !== 'undefined') {
  const reducedMotionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
  MotionGlobalConfig.skipAnimations = reducedMotionQuery.matches
  reducedMotionQuery.addEventListener?.('change', (event) => {
    MotionGlobalConfig.skipAnimations = event.matches
  })
}

const rootEl = document.getElementById('root')
const app = (
  <React.StrictMode>
    <HelmetProvider>
      <MotionConfig reducedMotion="user">
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </MotionConfig>
    </HelmetProvider>
  </React.StrictMode>
)

createRoot(rootEl).render(app)

// Remove crawlable prerender markup once the SPA mounts (keeps animations intact).
queueMicrotask(() => {
  document.getElementById('prerender')?.remove()
})
