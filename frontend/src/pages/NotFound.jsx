import { Link } from 'react-router-dom'
import Navbar from '../components/Navbar'
import Footer from '../components/Footer'
import SEO from '../components/SEO'

export default function NotFound() {
  return (
    <div className="min-h-screen bg-gray-50">
      <Navbar />
      <SEO title="Page not found" description="This LayerLint page does not exist." path="/404" noindex />
      <main id="main" className="pt-32 pb-20 px-6 max-w-3xl mx-auto text-center">
        <h1 className="text-5xl font-serif text-gray-900 mb-4">404</h1>
        <p className="text-gray-600 mb-8">That page does not exist.</p>
        <Link to="/" className="text-gray-900 underline">
          Back to home
        </Link>
      </main>
      <Footer />
    </div>
  )
}
