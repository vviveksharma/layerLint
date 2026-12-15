import React from 'react'
import { Routes, Route } from 'react-router-dom'
import Home from './pages/Home'
import Docs from './pages/Docs'
import McpDoc from './pages/McpDoc'
import Download from './pages/Download'
import RulePage from './pages/RulePage'
import NotFound from './pages/NotFound'
import ScrollToTop from './components/ScrollToTop'

function App() {
  return (
    <>
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:fixed focus:top-4 focus:left-4 focus:z-[100] focus:rounded-lg focus:bg-gray-900 focus:px-4 focus:py-2 focus:text-white focus:outline-none"
      >
        Skip to content
      </a>
      <ScrollToTop />
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/docs" element={<Docs />} />
        <Route path="/docs/mcp" element={<McpDoc />} />
        <Route path="/download" element={<Download />} />
        <Route path="/rules/:ruleId" element={<RulePage />} />
        <Route path="*" element={<NotFound />} />
      </Routes>
    </>
  )
}

export default App
