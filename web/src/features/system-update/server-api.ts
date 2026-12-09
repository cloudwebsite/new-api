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
import type { AxiosRequestConfig } from 'axios'

import { api } from '@/lib/api'
import { requireServerSuccess } from '@/lib/server-error-message'

export type SelfUpdateStatus = {
  phase: string
  current_version: string
  target_version: string
  progress_percent: number
  error_message: string
  supervisor_kind: string
  source_mode?: string
  source?: string
  has_update: boolean
  notes: string
  latest_version: string
  checked_at?: string
  backup_dir: string
  busy: boolean
  prev_version?: string
  update_ready?: boolean
  update_hint?: string
  rollback_ready?: boolean
}

export type SelfUpdateSourceConfig = {
  mode: 'auto' | 'github' | 'accel'
  accelerators: string[]
  supervisor: 'auto' | 'systemd' | 'supervisord' | 'pm2' | 'none'
}

export type SelfUpdateCheckResult = {
  current_version: string
  latest_version: string
  has_update: boolean
  notes: string
}

async function unwrapData<T>(
  promise: Promise<{ data: { success?: boolean; data?: T } }>
): Promise<T> {
  const res = await promise
  requireServerSuccess(res.data)
  return res.data.data as T
}

export function fetchSelfUpdateStatus(config?: AxiosRequestConfig) {
  return unwrapData<SelfUpdateStatus>(
    api.get('/api/system/update/status', {
      ...config,
      meta: { errorToast: false },
    })
  )
}

export function fetchSelfUpdateSource() {
  return unwrapData<SelfUpdateSourceConfig>(
    api.get('/api/system/update/source')
  )
}

export function updateSelfUpdateSource(config: SelfUpdateSourceConfig) {
  return unwrapData<SelfUpdateSourceConfig>(
    api.put('/api/system/update/source', config)
  )
}

export function checkSelfUpdate() {
  return unwrapData<SelfUpdateCheckResult>(
    api.post('/api/system/update/check', {})
  )
}

export function applySelfUpdate() {
  return unwrapData<SelfUpdateStatus>(api.post('/api/system/update/apply', {}))
}

export function rollbackSelfUpdate() {
  return unwrapData<SelfUpdateStatus>(
    api.post('/api/system/update/rollback', {})
  )
}

export const UPDATE_PHASE_LABEL_KEYS: Record<string, string> = {
  idle: 'Idle',
  checking: 'Checking for updates',
  backing_up: 'Backing up binary',
  downloading: 'Downloading update',
  applying: 'Applying update',
  restarting: 'Restarting service',
  verifying: 'Verifying new version',
  rolled_back: 'Rolled back to previous version',
  failed: 'Update failed',
}

export function isUpdateInFlight(phase?: string) {
  return Boolean(
    phase &&
      [
        'checking',
        'backing_up',
        'downloading',
        'applying',
        'restarting',
        'verifying',
      ].includes(phase)
  )
}

export function isUpdateComplete(status: SelfUpdateStatus) {
  return (
    !status.busy &&
    status.phase === 'idle' &&
    Boolean(
      status.target_version && status.current_version === status.target_version
    )
  )
}

export function isUpdatePending(status: SelfUpdateStatus) {
  if (status.busy) return true
  if (status.phase === 'failed' || status.phase === 'rolled_back') return false
  return (
    isUpdateInFlight(status.phase) ||
    Boolean(
      status.target_version && status.target_version !== status.current_version
    )
  )
}
