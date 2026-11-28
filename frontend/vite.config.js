import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 3000,
    hmr: false
  },
  ssr: {
    noExternal: ['react-helmet-async', 'react-router', 'react-router-dom']
  }
})