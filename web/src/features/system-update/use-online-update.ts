/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { handleServerError } from '@/lib/handle-server-error'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import {
  applySelfUpdate,
  checkSelfUpdate,
  fetchSelfUpdateStatus,
  isUpdateComplete,
  isUpdateInFlight,
  isUpdatePending,
  rollbackSelfUpdate,
  type SelfUpdateCheckResult,
  type SelfUpdateStatus,
} from './server-api'

const RESTART_WAIT_MS = 5 * 60 * 1000

function isConnectionError(error: unknown) {
  if (!error || typeof error !== 'object') return false
  const err = error as {
    code?: string
    message?: string
    response?: { status?: number }
  }
  if (err.response?.status) return false
  return (
    err.code === 'ERR_NETWORK' ||
    /network|failed to fetch|econnrefused|econnreset/i.test(err.message || '')
  )
}

export function useOnlineUpdate(enabled: boolean) {
  const { t } = useTranslation()
  const role = useAuthStore((state) => state.auth.user?.role ?? 0)
  const isRoot = role >= ROLE.SUPER_ADMIN
  const active = enabled && isRoot

  const [status, setStatus] = useState<SelfUpdateStatus | null>(null)
  const [checkResult, setCheckResult] = useState<SelfUpdateCheckResult | null>(
    null
  )
  const [checking, setChecking] = useState(false)
  const [applying, setApplying] = useState(false)
  const [statusError, setStatusError] = useState('')
  const [connectionWaiting, setConnectionWaiting] = useState(false)
  const [updateDone, setUpdateDone] = useState(false)

  const waitingRestart = useRef(false)
  const waitStart = useRef(0)
  const disposed = useRef(false)
  const pollTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const reloadTimer = useRef<ReturnType<typeof setTimeout> | null>(null)

  const clearPoll = () => {
    if (pollTimer.current) {
      clearTimeout(pollTimer.current)
      pollTimer.current = null
    }
  }

  const schedulePoll = (ms: number) => {
    clearPoll()
    if (disposed.current || updateDone) return
    pollTimer.current = setTimeout(() => {
      void refreshStatus()
    }, ms)
  }

  const enterWaitIfNeeded = (st: SelfUpdateStatus | null) => {
    if (!st || waitingRestart.current || updateDone || disposed.current) return
    if (isUpdatePending(st) && (st.busy || st.phase !== 'checking')) {
      waitingRestart.current = true
      setStatusError('')
      waitStart.current = ['restarting', 'verifying'].includes(st.phase)
        ? Date.now()
        : 0
    }
  }

  const stopWaitingIfExpired = () => {
    if (!waitingRestart.current || !waitStart.current) return false
    if (Date.now() - waitStart.current < RESTART_WAIT_MS) return false
    waitingRestart.current = false
    setConnectionWaiting(false)
    setStatusError(
      t(
        'Waiting for the service to recover timed out after 5 minutes. Check the process manager, then reconnect.'
      )
    )
    toast.error(
      t(
        'Waiting for the service to recover timed out after 5 minutes. Check the process manager, then reconnect.'
      )
    )
    return true
  }

  const refreshStatus = async () => {
    if (!active || disposed.current || updateDone || stopWaitingIfExpired()) {
      return
    }
    try {
      const data = await fetchSelfUpdateStatus({
        skipErrorHandler: true,
        meta: { errorToast: false },
      })
      if (disposed.current || updateDone) return
      setStatus(data)
      setStatusError('')
      setConnectionWaiting(false)
      enterWaitIfNeeded(data)
      if (data.phase === 'failed' || data.phase === 'rolled_back') {
        waitingRestart.current = false
        waitStart.current = 0
        setConnectionWaiting(false)
      }
      if (waitingRestart.current) {
        if (isUpdateComplete(data)) {
          waitingRestart.current = false
          waitStart.current = 0
          setUpdateDone(true)
          toast.success(
            t('Update complete: {{from}} → {{to}}', {
              from: data.prev_version || t('previous version'),
              to: data.current_version,
            })
          )
          reloadTimer.current = setTimeout(() => window.location.reload(), 3000)
          return
        }
        if (['restarting', 'verifying'].includes(data.phase)) {
          if (!waitStart.current) waitStart.current = Date.now()
        } else {
          waitStart.current = 0
        }
        if (stopWaitingIfExpired()) return
      }
    } catch (error) {
      if (disposed.current || updateDone) return
      if (waitingRestart.current && isConnectionError(error)) {
        if (!waitStart.current) waitStart.current = Date.now()
        setConnectionWaiting(true)
        if (stopWaitingIfExpired()) return
      } else {
        setStatusError(
          error instanceof Error ? error.message : t('Failed to load update status')
        )
        waitingRestart.current = false
        setConnectionWaiting(false)
        return
      }
    }
    const interval = waitingRestart.current
      ? 2000
      : isUpdateInFlight(status?.phase)
        ? 1500
        : 8000
    schedulePoll(interval)
  }

  useEffect(() => {
    disposed.current = false
    if (!active) return
    void refreshStatus()
    return () => {
      disposed.current = true
      clearPoll()
      if (reloadTimer.current) clearTimeout(reloadTimer.current)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- mount/enable only
  }, [active])

  const checkNow = async () => {
    if (!active) return
    setChecking(true)
    try {
      const result = await checkSelfUpdate()
      setCheckResult(result)
      await refreshStatus()
      if (result.has_update) {
        toast.success(
          t('New version available: {{version}}', {
            version: result.latest_version,
          })
        )
      } else {
        toast.success(t('No newer version available.'))
      }
    } catch (error) {
      handleServerError(error, t('Failed to check for updates'))
    } finally {
      setChecking(false)
    }
  }

  const applyNow = async () => {
    if (!active || !status?.update_ready) {
      toast.info(status?.update_hint || t('Online update is not available'))
      return
    }
    setApplying(true)
    setUpdateDone(false)
    try {
      const data = await applySelfUpdate()
      setStatus(data)
      waitingRestart.current = false
      setStatusError('')
      enterWaitIfNeeded(data)
      clearPoll()
      void refreshStatus()
    } catch (error) {
      handleServerError(error, t('Failed to start update'))
    } finally {
      setApplying(false)
    }
  }

  const rollbackNow = async () => {
    if (!active || !status?.rollback_ready) {
      toast.info(t('No previous binary available for rollback'))
      return
    }
    setApplying(true)
    try {
      const data = await rollbackSelfUpdate()
      setStatus(data)
      waitingRestart.current = true
      waitStart.current = Date.now()
      clearPoll()
      void refreshStatus()
    } catch (error) {
      handleServerError(error, t('Failed to roll back'))
    } finally {
      setApplying(false)
    }
  }

  const reconnect = async () => {
    setStatusError('')
    waitingRestart.current = false
    waitStart.current = 0
    enterWaitIfNeeded(status)
    await refreshStatus()
  }

  return {
    isRoot,
    active,
    status,
    checkResult,
    checking,
    applying,
    statusError,
    connectionWaiting,
    updateDone,
    inFlight: isUpdateInFlight(status?.phase) || applying,
    checkNow,
    applyNow,
    rollbackNow,
    reconnect,
    refreshStatus,
  }
}
