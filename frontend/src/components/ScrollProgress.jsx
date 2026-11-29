import React from 'react'
import { motion, useReducedMotion, useScroll, useSpring } from 'framer-motion'

const ScrollProgress = () => {
  const shouldReduceMotion = useReducedMotion()
  const { scrollYProgress } = useScroll()
  const scaleX = useSpring(scrollYProgress, {
    stiffness: 100,
    damping: 30,
    restDelta: 0.001
  })

  if (shouldReduceMotion) return null

  return (
    <motion.div
      data-testid="scroll-progress"
      aria-hidden="true"
      className="fixed top-0 left-0 right-0 h-1 bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 origin-left z-[60] pointer-events-none"
      style={{ scaleX }}
    />
  )
}

export default ScrollProgress
