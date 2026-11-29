import React, { useState, useEffect } from 'react'
import { motion, AnimatePresence, useReducedMotion } from 'framer-motion'
import { FiTerminal } from 'react-icons/fi'

const TerminalTypingDemo = () => {
  const shouldReduceMotion = useReducedMotion()
  const command = 'layerlint scan .'
  const [step, setStep] = useState(shouldReduceMotion ? 2 : 0)
  const [typedCommand, setTypedCommand] = useState(shouldReduceMotion ? command : '')

  const cliOutput = `LayerLint found 4 issue(s)

HIGH Dockerfile:5
Dependency install runs after broad source copy

This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.

Suggestion:
Copy dependency manifests first, install dependencies, then copy the rest of the source.

MEDIUM Dockerfile:1
.dockerignore file is missing

This Dockerfile has no adjacent .dockerignore, so unnecessary files may be sent in the build context.

Suggestion:
Add a .dockerignore file to exclude files like .git, node_modules, build output, logs, and secrets.

LOW Dockerfile:5
Build or dependency step does not use a cache mount

This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.

Suggestion:
Add a BuildKit cache mount for compiler or package-manager cache directories.

LOW Dockerfile:6
Build or dependency step does not use a cache mount

This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.

Suggestion:
Add a BuildKit cache mount for compiler or package-manager cache directories.

Error: found issues at or above "medium" severity`

  useEffect(() => {
    if (shouldReduceMotion) return

    if (step === 0) {
      if (typedCommand.length < command.length) {
        const timeout = setTimeout(() => {
          setTypedCommand(command.slice(0, typedCommand.length + 1))
        }, 80)
        return () => clearTimeout(timeout)
      } else {
        setTimeout(() => setStep(1), 500)
      }
    }

    if (step === 1) {
      const timeout = setTimeout(() => setStep(2), 2500)
      return () => clearTimeout(timeout)
    }

    if (step === 2) {
      const timeout = setTimeout(() => {
        setStep(0)
        setTypedCommand('')
      }, 4000)
      return () => clearTimeout(timeout)
    }
  }, [step, typedCommand, shouldReduceMotion])

  return (
    <section id="demo" className="py-24 px-6">
      <div className="max-w-4xl mx-auto">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6 }}
          viewport={{ once: true }}
          className="text-center mb-12"
        >
          <span className="text-sm font-medium text-gray-500 uppercase tracking-wider">Live Demo</span>
          <h2 className="text-4xl md:text-5xl font-serif text-gray-900 mt-4 mb-6">
            See It In Action
          </h2>
        </motion.div>

        <motion.div
          initial={{ opacity: 0, scale: 0.95 }}
          whileInView={{ opacity: 1, scale: 1 }}
          transition={{ duration: 0.6 }}
          viewport={{ once: true }}
          className="bg-gray-900 rounded-2xl shadow-2xl overflow-hidden border border-gray-800"
        >
          <div className="bg-gray-800 px-6 py-3 flex items-center gap-2 border-b border-gray-700">
            <div className="flex gap-2">
              <div className="w-3 h-3 rounded-full bg-red-500" />
              <div className="w-3 h-3 rounded-full bg-yellow-500" />
              <div className="w-3 h-3 rounded-full bg-green-500" />
            </div>
            <div className="flex items-center gap-2 ml-4">
              <FiTerminal className="text-gray-400" size={16} />
              <span className="text-gray-400 text-sm font-mono">terminal</span>
            </div>
          </div>

          <div className="p-6 font-mono text-sm min-h-[400px]">
            <div className="flex items-center gap-2 mb-4">
              <span className="text-green-400">$</span>
              <span className="text-gray-300">{typedCommand}</span>
              {step === 0 && (
                <motion.span
                  animate={{ opacity: [1, 0] }}
                  transition={{ duration: 0.5, repeat: Infinity }}
                  className="inline-block w-2 h-4 bg-green-400"
                />
              )}
            </div>

            <AnimatePresence>
              {step >= 1 && (
                <motion.div
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                >
                  <div className="text-gray-300 whitespace-pre-wrap">{cliOutput}</div>
                </motion.div>
              )}

              
            </AnimatePresence>
          </div>
        </motion.div>
      </div>
    </section>
  )
}

export default TerminalTypingDemo
