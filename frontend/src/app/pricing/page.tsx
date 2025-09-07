'use client'

import { useState, useEffect } from 'react'
import { useAuth } from '@/contexts/AuthContext'
import Link from 'next/link'
import { billingAPI } from '@/lib/api'
import { redirectToCheckout } from '@/lib/stripe'
import { CheckIcon } from '@heroicons/react/24/outline'
import toast from 'react-hot-toast'

interface PricingPlan {
  id: string
  name: string
  price: number
  currency: string
  interval: string
  connected_accounts: number
  sync_frequency: string
  monthly_blocks: number
  features: string[]
  stripe_price_id: string | null
}

export default function PricingPage() {
  const { user, loading } = useAuth()
  const [plans, setPlans] = useState<PricingPlan[]>([])
  const [loadingPlan, setLoadingPlan] = useState<string | null>(null)

  useEffect(() => {
    loadPlans()
  }, [])

  const loadPlans = async () => {
    try {
      const response = await billingAPI.getPlans()
      setPlans(response.data.plans || [])
    } catch (error) {
      console.error('Failed to load pricing plans:', error)
    }
  }

  const handleUpgrade = async (plan: PricingPlan) => {
    if (!user) {
      toast.error('Please sign in to upgrade')
      return
    }

    if (!plan.stripe_price_id) {
      toast.error('This plan is not available for purchase')
      return
    }

    setLoadingPlan(plan.id)
    try {
      const response = await billingAPI.createCheckoutSession(plan.stripe_price_id)
      await redirectToCheckout(response.data.session_id)
    } catch (error: any) {
      const message = error.response?.data?.error || 'Failed to start checkout'
      toast.error(message)
    } finally {
      setLoadingPlan(null)
    }
  }

  const formatPrice = (price: number) => {
    return (price / 100).toLocaleString('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 0,
    })
  }

  const formatBlockLimit = (blocks: number) => {
    if (blocks >= 1000) {
      return `${(blocks / 1000).toFixed(0)}k blocks/month (unblocks free)`
    } else {
      return `${blocks} blocks/month (unblocks free)`
    }
  }

  const isCurrentPlan = (planId: string) => {
    return user?.subscription_tier === planId
  }

  const getButtonText = (plan: PricingPlan) => {
    if (loadingPlan === plan.id) {
      return 'Loading...'
    }
    
    if (plan.id === 'free') {
      return user ? 'Current Plan' : 'Get Started Free'
    }
    
    if (isCurrentPlan(plan.id)) {
      return 'Current Plan'
    }
    
    return `Upgrade to ${plan.name}`
  }

  const isButtonDisabled = (plan: PricingPlan) => {
    return loadingPlan !== null || isCurrentPlan(plan.id)
  }

  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 via-white to-purple-50">
      {/* Navigation */}
      <nav className="relative z-10 bg-white/80 backdrop-blur-md border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex justify-between items-center h-16">
            <div className="flex items-center">
              <Link href="/" className="text-2xl font-bold text-primary-600">
                TwitterSync
              </Link>
            </div>
            <div className="flex items-center space-x-4">
              {user ? (
                <>
                  <Link
                    href="/dashboard"
                    className="text-gray-600 hover:text-gray-900 px-3 py-2 text-sm font-medium"
                  >
                    Dashboard
                  </Link>
                  <span className="text-sm text-gray-600">
                    {user.first_name} {user.last_name}
                  </span>
                </>
              ) : (
                <>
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
                </>
              )}
            </div>
          </div>
        </div>
      </nav>

      {/* Pricing Section */}
      <div className="py-24">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="text-center">
            <h1 className="text-4xl font-bold tracking-tight text-gray-900 sm:text-6xl">
              Simple, transparent pricing
            </h1>
            <p className="mt-6 text-lg leading-8 text-gray-600 max-w-2xl mx-auto">
              Choose the perfect plan for your Twitter account management needs. 
              Start free and upgrade as you grow.
            </p>
          </div>

          <div className="mt-20 grid grid-cols-1 gap-8 lg:grid-cols-3">
            {plans.map((plan) => (
              <div
                key={plan.id}
                className={`relative rounded-2xl border p-8 ${
                  plan.id === 'pro'
                    ? 'border-primary-200 ring-2 ring-primary-600 shadow-lg scale-105'
                    : 'border-gray-200 shadow-sm'
                } bg-white`}
              >
                {plan.id === 'pro' && (
                  <div className="absolute -top-4 left-1/2 transform -translate-x-1/2">
                    <span className="bg-primary-600 text-white px-4 py-1 rounded-full text-sm font-medium">
                      Most Popular
                    </span>
                  </div>
                )}

                <div className="text-center">
                  <h3 className="text-2xl font-bold text-gray-900">{plan.name}</h3>
                  <div className="mt-4 flex items-baseline justify-center">
                    <span className="text-5xl font-bold tracking-tight text-gray-900">
                      {formatPrice(plan.price)}
                    </span>
                    {plan.price > 0 && (
                      <span className="ml-1 text-xl font-semibold text-gray-500">
                        /{plan.interval}
                      </span>
                    )}
                  </div>
                  <div className="mt-2 space-y-1">
                    <p className="text-gray-600">
                      {plan.connected_accounts === -1 
                        ? 'Unlimited accounts' 
                        : `Up to ${plan.connected_accounts} accounts`}
                    </p>
                    <p className="text-sm text-gray-500">
                      {formatBlockLimit(plan.monthly_blocks)}
                    </p>
                  </div>
                </div>

                <ul className="mt-8 space-y-3">
                  {plan.features.map((feature, index) => (
                    <li key={index} className="flex items-start">
                      <CheckIcon className="h-5 w-5 text-primary-600 shrink-0 mt-0.5" />
                      <span className="ml-3 text-gray-700">{feature}</span>
                    </li>
                  ))}
                </ul>

                <div className="mt-8">
                  {plan.id === 'free' && !user ? (
                    <Link
                      href="/auth/register"
                      className="w-full btn-primary text-center block"
                    >
                      {getButtonText(plan)}
                    </Link>
                  ) : (
                    <button
                      onClick={() => handleUpgrade(plan)}
                      disabled={isButtonDisabled(plan)}
                      className={`w-full py-3 px-4 rounded-lg font-semibold transition-colors ${
                        plan.id === 'pro'
                          ? 'bg-primary-600 text-white hover:bg-primary-700 disabled:bg-primary-400'
                          : isCurrentPlan(plan.id)
                          ? 'bg-gray-100 text-gray-500 cursor-not-allowed'
                          : 'bg-gray-900 text-white hover:bg-gray-800 disabled:bg-gray-400'
                      } disabled:cursor-not-allowed`}
                    >
                      {loadingPlan === plan.id ? (
                        <div className="flex items-center justify-center">
                          <div className="spinner mr-2"></div>
                          Loading...
                        </div>
                      ) : (
                        getButtonText(plan)
                      )}
                    </button>
                  )}
                </div>
              </div>
            ))}
          </div>

          {/* FAQ Section */}
          <div className="mt-20">
            <h2 className="text-3xl font-bold text-center text-gray-900 mb-12">
              Frequently Asked Questions
            </h2>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-8 max-w-4xl mx-auto">
              <div>
                <h3 className="text-lg font-semibold text-gray-900 mb-3">
                  How does the sync work?
                </h3>
                <p className="text-gray-600">
                  TwitterSync connects to your Twitter accounts via OAuth and synchronizes 
                  blocklists based on your chosen source account. Changes are propagated 
                  to all connected accounts automatically.
                </p>
              </div>
              <div>
                <h3 className="text-lg font-semibold text-gray-900 mb-3">
                  Is my data secure?
                </h3>
                <p className="text-gray-600">
                  Yes, we use industry-standard OAuth 2.0 for authentication and never 
                  store your Twitter passwords. All data is encrypted and stored securely.
                </p>
              </div>
              <div>
                <h3 className="text-lg font-semibold text-gray-900 mb-3">
                  Can I cancel anytime?
                </h3>
                <p className="text-gray-600">
                  Absolutely. You can cancel your subscription at any time. 
                  Your account will continue to work until the end of your billing period.
                </p>
              </div>
              <div>
                <h3 className="text-lg font-semibold text-gray-900 mb-3">
                  What happens if Twitter's API changes?
                </h3>
                <p className="text-gray-600">
                  We monitor Twitter's API closely and update our service accordingly. 
                  We'll notify you of any service disruptions and work quickly to restore functionality.
                </p>
              </div>
              <div>
                <h3 className="text-lg font-semibold text-gray-900 mb-3">
                  What counts toward my monthly block limit?
                </h3>
                <p className="text-gray-600">
                  Only blocking accounts counts toward your monthly limit - unblocks are completely free! 
                  The limit resets on the first day of each month. If you exceed your blocking limit, 
                  consider upgrading to a higher tier.
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}