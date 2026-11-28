import React from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { HelmetProvider } from './lib/helmet'
import App from './App.jsx'
import './index.css'

const rootEl = document.getElementById('root')
const app = (
  <React.StrictMode>
    <HelmetProvider>
      <BrowserRouter>
        <App />
      </BrowserRouter>
    </HelmetProvider>
  </React.StrictMode>
)

createRoot(rootEl).render(app)

// Remove crawlable prerender markup once the SPA mounts (keeps animations intact).
queueMicrotask(() => {
  document.getElementById('prerender')?.remove()
})
