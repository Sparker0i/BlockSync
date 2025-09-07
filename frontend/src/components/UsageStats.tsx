'use client'

import { useEffect, useState } from 'react'
import { ChartBarIcon, ExclamationTriangleIcon } from '@heroicons/react/24/outline'
import toast from 'react-hot-toast'

interface UsageStats {
  blocks_used: number
  blocks_limit: number
  unblocks_used: number
  total_operations: number
  remaining_blocks: number
  percent_used: number
  can_add_blocks: boolean
}

interface UsageStatsProps {
  className?: string
}

export default function UsageStats({ className = '' }: UsageStatsProps) {
  const [stats, setStats] = useState<UsageStats | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadUsageStats()
  }, [])

  const loadUsageStats = async () => {
    try {
      // This would be a real API call to get usage stats
      // For now, we'll simulate the data
      const mockStats: UsageStats = {
        blocks_used: 7,
        blocks_limit: 10,
        unblocks_used: 15,
        total_operations: 22,
        remaining_blocks: 3,
        percent_used: 70,
        can_add_blocks: true
      }
      setStats(mockStats)
    } catch (error) {
      console.error('Failed to load usage stats:', error)
      toast.error('Failed to load usage statistics')
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <div className={`bg-white rounded-lg shadow-sm border border-gray-200 p-6 ${className}`}>
        <div className="animate-pulse">
          <div className="h-4 bg-gray-200 rounded w-1/3 mb-4"></div>
          <div className="h-8 bg-gray-200 rounded w-1/2 mb-2"></div>
          <div className="h-4 bg-gray-200 rounded w-3/4"></div>
        </div>
      </div>
    )
  }

  if (!stats) {
    return (
      <div className={`bg-white rounded-lg shadow-sm border border-gray-200 p-6 ${className}`}>
        <div className="text-center text-gray-500">
          <ExclamationTriangleIcon className="h-8 w-8 mx-auto mb-2" />
          <p>Unable to load usage statistics</p>
        </div>
      </div>
    )
  }

  const getUsageColor = (percent: number) => {
    if (percent >= 90) return 'text-red-600 bg-red-50'
    if (percent >= 75) return 'text-yellow-600 bg-yellow-50'
    return 'text-green-600 bg-green-50'
  }

  const getProgressColor = (percent: number) => {
    if (percent >= 90) return 'bg-red-500'
    if (percent >= 75) return 'bg-yellow-500'
    return 'bg-green-500'
  }

  const formatNumber = (num: number) => {
    if (num >= 1000) {
      return `${(num / 1000).toFixed(1)}k`
    }
    return num.toString()
  }

  return (
    <div className={`bg-white rounded-lg shadow-sm border border-gray-200 p-6 ${className}`}>
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center">
          <ChartBarIcon className="h-5 w-5 text-gray-400 mr-2" />
          <h3 className="text-lg font-medium text-gray-900">Monthly Usage</h3>
        </div>
        <div className={`px-3 py-1 rounded-full text-sm font-medium ${getUsageColor(stats.percent_used)}`}>
          {stats.percent_used.toFixed(0)}% used
        </div>
      </div>

      <div className="space-y-4">
        {/* Usage Summary */}
        <div className="grid grid-cols-2 gap-4">
          <div className="text-center p-3 bg-gray-50 rounded-lg">
            <p className="text-2xl font-bold text-gray-900">
              {formatNumber(stats.blocks_used)} / {formatNumber(stats.blocks_limit)}
            </p>
            <p className="text-sm text-gray-500">blocks used (count toward limit)</p>
          </div>
          <div className="text-center p-3 bg-green-50 rounded-lg">
            <p className="text-2xl font-bold text-green-700">
              {formatNumber(stats.unblocks_used)}
            </p>
            <p className="text-sm text-green-600">unblocks (free)</p>
          </div>
        </div>

        <div className="flex justify-between items-center pt-2 border-t border-gray-100">
          <div>
            <p className="text-lg font-semibold text-gray-700">
              {formatNumber(stats.total_operations)} total operations
            </p>
            <p className="text-sm text-gray-500">{formatNumber(stats.remaining_blocks)} blocks remaining</p>
          </div>
        </div>

        {/* Progress Bar */}
        <div className="w-full">
          <div className="flex justify-between text-sm text-gray-600 mb-1">
            <span>Usage Progress</span>
            <span>{stats.percent_used.toFixed(1)}%</span>
          </div>
          <div className="w-full bg-gray-200 rounded-full h-2">
            <div
              className={`h-2 rounded-full transition-all duration-300 ${getProgressColor(stats.percent_used)}`}
              style={{ width: `${Math.min(stats.percent_used, 100)}%` }}
            />
          </div>
        </div>

        {/* Warnings and Recommendations */}
        {stats.percent_used >= 90 && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-3">
            <div className="flex">
              <ExclamationTriangleIcon className="h-5 w-5 text-red-400 mr-2 mt-0.5" />
              <div>
                <p className="text-sm font-medium text-red-800">
                  Approaching block limit
                </p>
                <p className="text-sm text-red-600">
                  You're close to your monthly block limit. Consider upgrading your plan. (Unblocks remain free!)
                </p>
              </div>
            </div>
          </div>
        )}

        {stats.percent_used >= 75 && stats.percent_used < 90 && (
          <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-3">
            <div className="flex">
              <ExclamationTriangleIcon className="h-5 w-5 text-yellow-400 mr-2 mt-0.5" />
              <div>
                <p className="text-sm font-medium text-yellow-800">
                  High block usage
                </p>
                <p className="text-sm text-yellow-600">
                  You've used {stats.percent_used.toFixed(0)}% of your monthly block limit. (Unblocks remain unlimited!)
                </p>
              </div>
            </div>
          </div>
        )}

        {/* Upgrade Button */}
        {(stats.percent_used >= 75 || !stats.can_add_blocks) && (
          <div className="pt-2 border-t border-gray-200">
            <a
              href="/pricing"
              className="w-full inline-flex justify-center items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 transition-colors"
            >
              Upgrade Plan
            </a>
          </div>
        )}
      </div>
    </div>
  )
}