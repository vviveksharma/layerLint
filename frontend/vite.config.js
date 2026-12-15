import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { serveRepoDocs } from './scripts/vite-serve-repo-docs.mjs'

export default defineConfig({
  plugins: [serveRepoDocs(), react(), tailwindcss()],
  server: {
    port: 3000,
    hmr: false
  },
  ssr: {
    noExternal: ['react-helmet-async', 'react-router', 'react-router-dom']
  }
})