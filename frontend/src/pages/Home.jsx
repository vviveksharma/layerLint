import React, { useEffect } from 'react'
import Navbar from '../components/Navbar'
import Hero from '../components/Hero'
import Features from '../components/Features'
import HowItWorks from '../components/HowItWorks'
import McpSection from '../components/McpSection'
import DemoSection from '../components/DemoSection'
import CTASection from '../components/CTASection'
import Footer from '../components/Footer'
import ScrollProgress from '../components/ScrollProgress'
import TerminalTypingDemo from '../components/TerminalTypingDemo'
import SEO from '../components/SEO'

function Home() {
  useEffect(() => {
    if (typeof document === 'undefined') return
    document.querySelectorAll('a[href^="#"]').forEach(anchor => {
      anchor.addEventListener('click', function (e) {
        e.preventDefault()
        const target = document.querySelector(this.getAttribute('href'))
        if (target) {
          target.scrollIntoView({ behavior: 'smooth', block: 'start' })
        }
      })
    })

    if (typeof window !== 'undefined' && window.location.hash) {
      setTimeout(() => {
        const target = document.querySelector(window.location.hash)
        if (target) {
          target.scrollIntoView({ behavior: 'smooth', block: 'start' })
        }
      }, 100)
    }
  }, [])

  return (
    <div className="min-h-screen bg-white relative overflow-x-hidden">
      <SEO
        title="LayerLint — Docker layer cache linter"
        description="Dockerfile linter for Docker layer cache issues. Find cache-breaking COPY/deps patterns before they slow CI."
        path="/"
      />
      <ScrollProgress />
      <Navbar />
      <main id="main">
        <Hero />
        <Features />
        <HowItWorks />
        <McpSection />
        <TerminalTypingDemo />
        <DemoSection />
        <CTASection />
      </main>
      <Footer />
    </div>
  )
}

export default Home
