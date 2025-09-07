'use client'

import { useEffect } from 'react'
import { useAuth } from '@/contexts/AuthContext'
import { useRouter } from 'next/navigation'
import Layout from '@/components/Layout'
import Link from 'next/link'
import { formatRelativeTime, getTierName, getStatusColor } from '@/lib/utils'
import { CreditCardIcon, ArrowUpRightIcon } from '@heroicons/react/24/outline'

export default function BillingPage() {
  const { user, loading } = useAuth()
  const router = useRouter()

  useEffect(() => {
    if (!loading && !user) {
      router.push('/auth/login')
    }
  }, [user, loading, router])

  if (loading) {
    return (
      <Layout>
        <div className="flex items-center justify-center min-h-64">
          <div className="spinner"></div>
        </div>
      </Layout>
    )
  }

  if (!user) {
    return null
  }

  return (
    <Layout title="Billing & Subscription">
      <div className="space-y-8">
        {/* Current Subscription */}
        <div className="card">
          <div className="card-header">
            <h2 className="text-lg font-semibold text-gray-900 flex items-center">
              <CreditCardIcon className="h-5 w-5 mr-2" />
              Current Subscription
            </h2>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div>
              <h3 className="text-sm font-medium text-gray-500">Plan</h3>
              <p className="mt-1 text-lg font-semibold text-gray-900">
                {getTierName(user.subscription_tier)}
              </p>
            </div>

            <div>
              <h3 className="text-sm font-medium text-gray-500">Status</h3>
              <div className="mt-1">
                <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border ${getStatusColor(user.subscription_status || 'active')}`}>
                  {user.subscription_status || 'Active'}
                </span>
              </div>
            </div>

            <div>
              <h3 className="text-sm font-medium text-gray-500">Account Limits</h3>
              <p className="mt-1 text-lg font-semibold text-gray-900">
                {user.connected_accounts_limit} Twitter accounts
              </p>
            </div>
          </div>

          {user.subscription_ends_at && (
            <div className="mt-6 p-4 bg-gray-50 rounded-lg">
              <p className="text-sm text-gray-600">
                {user.subscription_status === 'active' ? (
                  <>Next billing date: {formatRelativeTime(user.subscription_ends_at)}</>
                ) : (
                  <>Subscription ends: {formatRelativeTime(user.subscription_ends_at)}</>
                )}
              </p>
            </div>
          )}

          <div className="mt-6 flex space-x-4">
            {user.subscription_tier === 'free' ? (
              <Link
                href="/pricing"
                className="btn-primary flex items-center"
              >
                Upgrade Plan
                <ArrowUpRightIcon className="ml-2 h-4 w-4" />
              </Link>
            ) : (
              <div className="flex space-x-4">
                <Link
                  href="/pricing"
                  className="btn-outline"
                >
                  Change Plan
                </Link>
                <button
                  onClick={() => alert('Cancellation feature coming soon')}
                  className="text-red-600 hover:text-red-800 text-sm font-medium"
                >
                  Cancel Subscription
                </button>
              </div>
            )}
          </div>
        </div>

        {/* Usage Summary */}
        <div className="card">
          <div className="card-header">
            <h2 className="text-lg font-semibold text-gray-900">Usage Summary</h2>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div className="bg-gray-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-gray-500">Connected Accounts</h3>
              <p className="mt-2 text-2xl font-bold text-gray-900">
                {user.twitter_accounts?.length || 0}
                <span className="text-sm font-normal text-gray-500 ml-1">
                  / {user.connected_accounts_limit}
                </span>
              </p>
            </div>

            <div className="bg-gray-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-gray-500">Sync Frequency</h3>
              <p className="mt-2 text-2xl font-bold text-gray-900">
                {user.sync_frequency_minutes >= 1440 ? 'Daily' : 
                 user.sync_frequency_minutes >= 60 ? 'Hourly' : 'Real-time'}
              </p>
            </div>

            <div className="bg-gray-50 rounded-lg p-4">
              <h3 className="text-sm font-medium text-gray-500">Plan Benefits</h3>
              <p className="mt-2 text-sm text-gray-600">
                {user.subscription_tier === 'free' ? (
                  'Basic sync features'
                ) : user.subscription_tier === 'pro' ? (
                  'Advanced sync + Priority support'
                ) : (
                  'All features + API access'
                )}
              </p>
            </div>
          </div>
        </div>

        {/* Plan Comparison */}
        <div className="card">
          <div className="card-header">
            <h2 className="text-lg font-semibold text-gray-900">Compare Plans</h2>
            <p className="text-sm text-gray-600 mt-1">
              See what's included in each subscription tier
            </p>
          </div>

          <div className="overflow-x-auto">
            <table className="min-w-full">
              <thead>
                <tr className="border-b border-gray-200">
                  <th className="text-left py-3 px-4 font-medium text-gray-900">Feature</th>
                  <th className="text-center py-3 px-4 font-medium text-gray-900">Free</th>
                  <th className="text-center py-3 px-4 font-medium text-gray-900">Pro</th>
                  <th className="text-center py-3 px-4 font-medium text-gray-900">Enterprise</th>
                </tr>
              </thead>
              <tbody>
                <tr className="border-b border-gray-100">
                  <td className="py-3 px-4 text-gray-700">Connected Accounts</td>
                  <td className="text-center py-3 px-4 text-gray-600">2</td>
                  <td className="text-center py-3 px-4 text-gray-600">50</td>
                  <td className="text-center py-3 px-4 text-gray-600">Unlimited</td>
                </tr>
                <tr className="border-b border-gray-100">
                  <td className="py-3 px-4 text-gray-700">Sync Frequency</td>
                  <td className="text-center py-3 px-4 text-gray-600">Daily</td>
                  <td className="text-center py-3 px-4 text-gray-600">Hourly</td>
                  <td className="text-center py-3 px-4 text-gray-600">Real-time</td>
                </tr>
                <tr className="border-b border-gray-100">
                  <td className="py-3 px-4 text-gray-700">API Access</td>
                  <td className="text-center py-3 px-4 text-red-500">✗</td>
                  <td className="text-center py-3 px-4 text-red-500">✗</td>
                  <td className="text-center py-3 px-4 text-green-500">✓</td>
                </tr>
                <tr className="border-b border-gray-100">
                  <td className="py-3 px-4 text-gray-700">Priority Support</td>
                  <td className="text-center py-3 px-4 text-red-500">✗</td>
                  <td className="text-center py-3 px-4 text-green-500">✓</td>
                  <td className="text-center py-3 px-4 text-green-500">✓</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div className="mt-6">
            <Link
              href="/pricing"
              className="btn-primary"
            >
              View Detailed Pricing
            </Link>
          </div>
        </div>
      </div>
    </Layout>
  )
}