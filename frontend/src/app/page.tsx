'use client'

import { useAuth } from '@/contexts/AuthContext'
import { useRouter } from 'next/navigation'
import { useEffect } from 'react'
import Link from 'next/link'
import { 
  ArrowRightIcon, 
  ShieldCheckIcon, 
  ClockIcon, 
  UsersIcon,
  CheckCircleIcon
} from '@heroicons/react/24/outline'

export default function HomePage() {
  const { user, loading } = useAuth()
  const router = useRouter()

  useEffect(() => {
    if (!loading && user) {
      router.push('/dashboard')
    }
  }, [user, loading, router])

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="spinner"></div>
      </div>
    )
  }

  if (user) {
    return null // Will redirect to dashboard
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 via-white to-purple-50">
      {/* Navigation */}
      <nav className="relative z-10 bg-white/80 backdrop-blur-md border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center h-16">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <span className="text-2xl font-bold text-primary-600">TwitterSync</span>
              </div>
            </div>
            <div className="flex items-center space-x-4">
              <Link
                href="/auth/login"
                className="text-gray-600 hover:text-gray-900 px-3 py-2 text-sm font-medium"
              >
                Sign In
              </Link>
              <Link
                href="/auth/register"
                className="btn-primary"
              >
                Get Started
              </Link>
            </div>
          </div>
        </div>
      </nav>

      {/* Hero Section */}
      <div className="relative overflow-hidden">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-20 pb-16 text-center lg:pt-32">
          <div className="mx-auto max-w-4xl">
            <h1 className="text-4xl font-bold tracking-tight text-gray-900 sm:text-6xl">
              Sync Your Twitter Blocklists
              <span className="text-primary-600"> Effortlessly</span>
            </h1>
            <p className="mt-6 text-lg leading-8 text-gray-600 max-w-2xl mx-auto">
              Keep your Twitter accounts safe and clean by synchronizing blocklists across multiple accounts. 
              Set it once, protect everywhere.
            </p>
            <div className="mt-10 flex items-center justify-center gap-x-6">
              <Link
                href="/auth/register"
                className="btn-primary text-lg px-8 py-3"
              >
                Start Free Trial
                <ArrowRightIcon className="ml-2 h-5 w-5" />
              </Link>
              <Link
                href="/pricing"
                className="text-sm font-semibold leading-6 text-gray-900 hover:text-primary-600"
              >
                View Pricing <span aria-hidden="true">→</span>
              </Link>
            </div>
          </div>
        </div>
      </div>

      {/* Features Section */}
      <div className="py-24 bg-white">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center">
            <h2 className="text-3xl font-bold tracking-tight text-gray-900 sm:text-4xl">
              Why Choose TwitterSync?
            </h2>
            <p className="mt-4 text-lg text-gray-600 max-w-2xl mx-auto">
              Powerful features designed to keep you safe across all your Twitter accounts
            </p>
          </div>
          
          <div className="mt-20">
            <div className="grid grid-cols-1 gap-12 sm:grid-cols-2 lg:grid-cols-3">
              <div className="text-center">
                <div className="mx-auto h-16 w-16 flex items-center justify-center rounded-full bg-primary-100">
                  <ShieldCheckIcon className="h-8 w-8 text-primary-600" />
                </div>
                <h3 className="mt-6 text-xl font-semibold text-gray-900">
                  Automatic Protection
                </h3>
                <p className="mt-4 text-gray-600">
                  Block unwanted users across all connected accounts automatically. 
                  One block protects everywhere.
                </p>
              </div>

              <div className="text-center">
                <div className="mx-auto h-16 w-16 flex items-center justify-center rounded-full bg-primary-100">
                  <ClockIcon className="h-8 w-8 text-primary-600" />
                </div>
                <h3 className="mt-6 text-xl font-semibold text-gray-900">
                  Real-time Sync
                </h3>
                <p className="mt-4 text-gray-600">
                  Changes sync instantly across accounts. Stay protected without delay 
                  on all your Twitter profiles.
                </p>
              </div>

              <div className="text-center">
                <div className="mx-auto h-16 w-16 flex items-center justify-center rounded-full bg-primary-100">
                  <UsersIcon className="h-8 w-8 text-primary-600" />
                </div>
                <h3 className="mt-6 text-xl font-semibold text-gray-900">
                  Multiple Accounts
                </h3>
                <p className="mt-4 text-gray-600">
                  Connect unlimited Twitter accounts (Pro+). Perfect for businesses, 
                  creators, and power users.
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* How it Works Section */}
      <div className="py-24 bg-gray-50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center">
            <h2 className="text-3xl font-bold tracking-tight text-gray-900 sm:text-4xl">
              How It Works
            </h2>
            <p className="mt-4 text-lg text-gray-600 max-w-2xl mx-auto">
              Get started in minutes with our simple three-step process
            </p>
          </div>

          <div className="mt-20">
            <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
              <div className="relative">
                <div className="flex items-center justify-center w-12 h-12 mx-auto bg-primary-600 rounded-full text-white font-bold text-lg">
                  1
                </div>
                <h3 className="mt-6 text-xl font-semibold text-gray-900 text-center">
                  Connect Your Accounts
                </h3>
                <p className="mt-4 text-gray-600 text-center">
                  Securely connect your Twitter accounts using OAuth. 
                  Your credentials are never stored.
                </p>
              </div>

              <div className="relative">
                <div className="flex items-center justify-center w-12 h-12 mx-auto bg-primary-600 rounded-full text-white font-bold text-lg">
                  2
                </div>
                <h3 className="mt-6 text-xl font-semibold text-gray-900 text-center">
                  Choose Your Source
                </h3>
                <p className="mt-4 text-gray-600 text-center">
                  Select which account's blocklist should be the master. 
                  All others will sync to match.
                </p>
              </div>

              <div className="relative">
                <div className="flex items-center justify-center w-12 h-12 mx-auto bg-primary-600 rounded-full text-white font-bold text-lg">
                  3
                </div>
                <h3 className="mt-6 text-xl font-semibold text-gray-900 text-center">
                  Automatic Sync
                </h3>
                <p className="mt-4 text-gray-600 text-center">
                  Sit back and relax. Your blocklists stay synchronized 
                  automatically across all accounts.
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* CTA Section */}
      <div className="bg-primary-600">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
          <div className="text-center">
            <h2 className="text-3xl font-bold tracking-tight text-white sm:text-4xl">
              Ready to sync your blocklists?
            </h2>
            <p className="mt-4 text-xl text-primary-100 max-w-2xl mx-auto">
              Join thousands of users who trust TwitterSync to keep their accounts safe
            </p>
            <div className="mt-8 flex items-center justify-center gap-x-6">
              <Link
                href="/auth/register"
                className="bg-white text-primary-600 hover:bg-gray-50 font-semibold py-3 px-8 rounded-lg transition-colors duration-200"
              >
                Get Started Free
              </Link>
              <Link
                href="/pricing"
                className="text-white hover:text-primary-100 font-semibold"
              >
                View Pricing <span aria-hidden="true">→</span>
              </Link>
            </div>
          </div>
        </div>
      </div>

      {/* Footer */}
      <footer className="bg-white border-t border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
          <div className="text-center">
            <div className="text-2xl font-bold text-primary-600 mb-4">TwitterSync</div>
            <p className="text-gray-500 text-sm">
              © 2024 TwitterSync. All rights reserved.
            </p>
          </div>
        </div>
      </footer>
    </div>
  )
}