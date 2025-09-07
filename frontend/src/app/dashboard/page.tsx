'use client'

import { useEffect, useState } from 'react'
import { useAuth } from '@/contexts/AuthContext'
import { useRouter } from 'next/navigation'
import Layout from '@/components/Layout'
import UsageStats from '@/components/UsageStats'
import { twitterAPI } from '@/lib/api'
import { 
  PlusIcon, 
  TrashIcon, 
  ArrowPathIcon,
  CheckCircleIcon,
  ClockIcon
} from '@heroicons/react/24/outline'
import { formatRelativeTime } from '@/lib/utils'
import toast from 'react-hot-toast'
import Image from 'next/image'

interface TwitterAccount {
  id: number
  twitter_id: string
  username: string
  display_name: string
  profile_image_url: string
  is_source_account: boolean
  last_sync_at?: string
  sync_enabled: boolean
  created_at: string
}

interface SyncJob {
  id: number
  status: 'pending' | 'processing' | 'completed' | 'failed'
  blocks_added: number
  blocks_removed: number
  error_message?: string
  started_at?: string
  completed_at?: string
  created_at: string
  twitter_account: TwitterAccount
}

export default function DashboardPage() {
  const { user, loading } = useAuth()
  const router = useRouter()
  const [accounts, setAccounts] = useState<TwitterAccount[]>([])
  const [syncHistory, setSyncHistory] = useState<SyncJob[]>([])
  const [isConnecting, setIsConnecting] = useState(false)
  const [isSyncing, setIsSyncing] = useState(false)
  const [loadingStates, setLoadingStates] = useState<{ [key: number]: boolean }>({})

  useEffect(() => {
    if (!loading && !user) {
      router.push('/auth/login')
      return
    }

    if (user) {
      loadAccounts()
      loadSyncHistory()
    }
  }, [user, loading, router])

  const loadAccounts = async () => {
    try {
      const response = await twitterAPI.getAccounts()
      setAccounts(response.data.accounts || [])
    } catch (error) {
      toast.error('Failed to load Twitter accounts')
    }
  }

  const loadSyncHistory = async () => {
    try {
      const response = await twitterAPI.getSyncHistory(10, 0)
      setSyncHistory(response.data.jobs || [])
    } catch (error) {
      console.error('Failed to load sync history:', error)
    }
  }

  const handleConnectTwitter = async () => {
    if (user && accounts.length >= user.connected_accounts_limit) {
      toast.error('Account limit reached. Upgrade your subscription to connect more accounts.')
      router.push('/pricing')
      return
    }

    setIsConnecting(true)
    try {
      const response = await twitterAPI.getAuthUrl()
      window.location.href = response.data.auth_url
    } catch (error: any) {
      const message = error.response?.data?.error || 'Failed to get Twitter authorization URL'
      toast.error(message)
    } finally {
      setIsConnecting(false)
    }
  }

  const handleDeleteAccount = async (accountId: number) => {
    if (!confirm('Are you sure you want to disconnect this Twitter account?')) {
      return
    }

    setLoadingStates(prev => ({ ...prev, [accountId]: true }))
    try {
      await twitterAPI.deleteAccount(accountId)
      await loadAccounts()
      toast.success('Twitter account disconnected')
    } catch (error) {
      toast.error('Failed to disconnect account')
    } finally {
      setLoadingStates(prev => ({ ...prev, [accountId]: false }))
    }
  }

  const handleSetSourceAccount = async (accountId: number) => {
    setLoadingStates(prev => ({ ...prev, [accountId]: true }))
    try {
      await twitterAPI.updateAccount(accountId, { is_source_account: true })
      await loadAccounts()
      toast.success('Source account updated')
    } catch (error) {
      toast.error('Failed to update source account')
    } finally {
      setLoadingStates(prev => ({ ...prev, [accountId]: false }))
    }
  }

  const handleToggleSync = async (accountId: number, enabled: boolean) => {
    setLoadingStates(prev => ({ ...prev, [accountId]: true }))
    try {
      await twitterAPI.updateAccount(accountId, { sync_enabled: enabled })
      await loadAccounts()
      toast.success(`Sync ${enabled ? 'enabled' : 'disabled'}`)
    } catch (error) {
      toast.error('Failed to update sync settings')
    } finally {
      setLoadingStates(prev => ({ ...prev, [accountId]: false }))
    }
  }

  const handleTriggerSync = async () => {
    if (accounts.length < 2) {
      toast.error('You need at least 2 connected accounts to sync')
      return
    }

    setIsSyncing(true)
    try {
      await twitterAPI.triggerSync()
      toast.success('Sync started! Check back in a few minutes.')
      setTimeout(loadSyncHistory, 2000) // Refresh history after a delay
    } catch (error: any) {
      const message = error.response?.data?.error || 'Failed to start sync'
      toast.error(message)
    } finally {
      setIsSyncing(false)
    }
  }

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
    <Layout title="Dashboard">
      <div className="space-y-8">
        {/* Account Overview */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div className="card">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-8 h-8 bg-blue-100 rounded-full flex items-center justify-center">
                  <span className="text-blue-600 font-semibold">{accounts.length}</span>
                </div>
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">Connected Accounts</p>
                <p className="text-lg font-semibold text-gray-900">
                  {accounts.length} / {user.connected_accounts_limit}
                </p>
              </div>
            </div>
          </div>

          <div className="card">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-8 h-8 bg-green-100 rounded-full flex items-center justify-center">
                  <CheckCircleIcon className="w-5 h-5 text-green-600" />
                </div>
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">Subscription</p>
                <p className="text-lg font-semibold text-gray-900 capitalize">
                  {user.subscription_tier}
                </p>
              </div>
            </div>
          </div>

          <div className="card">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <div className="w-8 h-8 bg-purple-100 rounded-full flex items-center justify-center">
                  <ClockIcon className="w-5 h-5 text-purple-600" />
                </div>
              </div>
              <div className="ml-4">
                <p className="text-sm font-medium text-gray-600">Sync Frequency</p>
                <p className="text-lg font-semibold text-gray-900">
                  {user.sync_frequency_minutes >= 1440 ? 'Daily' : 
                   user.sync_frequency_minutes >= 60 ? 'Hourly' : 'Real-time'}
                </p>
              </div>
            </div>
          </div>
        </div>

        {/* Usage Stats */}
        <UsageStats />

        {/* Twitter Accounts */}
        <div className="card">
          <div className="card-header flex items-center justify-between">
            <h2 className="text-lg font-semibold text-gray-900">Twitter Accounts</h2>
            <div className="flex space-x-3">
              {accounts.length >= 2 && (
                <button
                  onClick={handleTriggerSync}
                  disabled={isSyncing}
                  className="btn-secondary flex items-center"
                >
                  {isSyncing ? (
                    <div className="spinner mr-2"></div>
                  ) : (
                    <ArrowPathIcon className="h-4 w-4 mr-2" />
                  )}
                  {isSyncing ? 'Syncing...' : 'Sync Now'}
                </button>
              )}
              <button
                onClick={handleConnectTwitter}
                disabled={isConnecting || accounts.length >= user.connected_accounts_limit}
                className="btn-primary flex items-center"
              >
                {isConnecting ? (
                  <div className="spinner mr-2"></div>
                ) : (
                  <PlusIcon className="h-4 w-4 mr-2" />
                )}
                Connect Account
              </button>
            </div>
          </div>

          {accounts.length === 0 ? (
            <div className="text-center py-12">
              <div className="w-12 h-12 bg-gray-100 rounded-full flex items-center justify-center mx-auto mb-4">
                <PlusIcon className="h-6 w-6 text-gray-400" />
              </div>
              <h3 className="text-lg font-medium text-gray-900 mb-2">No Twitter accounts connected</h3>
              <p className="text-gray-600 mb-6">
                Connect your Twitter accounts to start syncing blocklists
              </p>
              <button
                onClick={handleConnectTwitter}
                disabled={isConnecting}
                className="btn-primary"
              >
                Connect Your First Account
              </button>
            </div>
          ) : (
            <div className="space-y-4">
              {accounts.map((account) => (
                <div key={account.id} className="border border-gray-200 rounded-lg p-4">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center space-x-4">
                      <Image
                        src={account.profile_image_url}
                        alt={account.display_name}
                        width={48}
                        height={48}
                        className="rounded-full"
                      />
                      <div>
                        <h3 className="font-semibold text-gray-900">{account.display_name}</h3>
                        <p className="text-gray-600">@{account.username}</p>
                        <div className="flex items-center space-x-3 mt-1">
                          {account.is_source_account && (
                            <span className="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                              Source Account
                            </span>
                          )}
                          {account.last_sync_at && (
                            <span className="text-sm text-gray-500">
                              Last sync: {formatRelativeTime(account.last_sync_at)}
                            </span>
                          )}
                        </div>
                      </div>
                    </div>

                    <div className="flex items-center space-x-2">
                      <label className="flex items-center">
                        <input
                          type="checkbox"
                          checked={account.sync_enabled}
                          onChange={(e) => handleToggleSync(account.id, e.target.checked)}
                          disabled={loadingStates[account.id]}
                          className="rounded border-gray-300 text-primary-600 shadow-sm focus:border-primary-300 focus:ring focus:ring-primary-200 focus:ring-opacity-50"
                        />
                        <span className="ml-2 text-sm text-gray-600">Sync enabled</span>
                      </label>

                      {!account.is_source_account && (
                        <button
                          onClick={() => handleSetSourceAccount(account.id)}
                          disabled={loadingStates[account.id]}
                          className="text-sm text-primary-600 hover:text-primary-800"
                        >
                          Make Source
                        </button>
                      )}

                      <button
                        onClick={() => handleDeleteAccount(account.id)}
                        disabled={loadingStates[account.id]}
                        className="text-red-600 hover:text-red-800 p-1"
                      >
                        <TrashIcon className="h-4 w-4" />
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Sync History */}
        {syncHistory.length > 0 && (
          <div className="card">
            <div className="card-header">
              <h2 className="text-lg font-semibold text-gray-900">Recent Sync Activity</h2>
            </div>
            <div className="space-y-3">
              {syncHistory.map((job) => (
                <div key={job.id} className="flex items-center justify-between py-3 border-b border-gray-100 last:border-b-0">
                  <div className="flex items-center space-x-3">
                    <div className={`w-2 h-2 rounded-full ${
                      job.status === 'completed' ? 'bg-green-500' :
                      job.status === 'failed' ? 'bg-red-500' :
                      job.status === 'processing' ? 'bg-yellow-500' :
                      'bg-gray-400'
                    }`}></div>
                    <div>
                      <p className="text-sm font-medium text-gray-900">
                        @{job.twitter_account.username}
                      </p>
                      {job.status === 'completed' && (
                        <p className="text-sm text-gray-600">
                          +{job.blocks_added} blocks, -{job.blocks_removed} unblocks
                        </p>
                      )}
                      {job.error_message && (
                        <p className="text-sm text-red-600">{job.error_message}</p>
                      )}
                    </div>
                  </div>
                  <div className="text-right">
                    <p className="text-sm capitalize text-gray-600">{job.status}</p>
                    <p className="text-xs text-gray-500">
                      {formatRelativeTime(job.created_at)}
                    </p>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </Layout>
  )
}