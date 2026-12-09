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
import { useTranslation } from 'react-i18next'

import { Progress, ProgressLabel } from '@/components/ui/progress'
import { cn } from '@/lib/utils'

import {
  UPDATE_PHASE_LABEL_KEYS,
  type SelfUpdateStatus,
} from './server-api'

const STEPS = [
  { phase: 'backing_up', labelKey: 'Backing up binary' },
  { phase: 'downloading', labelKey: 'Downloading update' },
  { phase: 'applying', labelKey: 'Applying update' },
  { phase: 'restarting', labelKey: 'Restarting service' },
] as const

function stepIndex(phase: string) {
  switch (phase) {
    case 'checking':
    case 'backing_up':
      return 0
    case 'downloading':
      return 1
    case 'applying':
      return 2
    case 'restarting':
    case 'verifying':
      return 3
    case 'idle':
    case 'rolled_back':
    case 'failed':
      return phase === 'idle' ? 4 : -1
    default:
      return -1
  }
}

type UpdateProgressProps = {
  status: SelfUpdateStatus
  done?: boolean
  connectionWaiting?: boolean
}

export function UpdateProgress(props: UpdateProgressProps) {
  const { t } = useTranslation()
  const phase = props.done ? 'idle' : props.status.phase
  const active = props.done ? 4 : stepIndex(phase)
  const percent =
    phase === 'downloading' ? Math.max(0, props.status.progress_percent || 0) : 0
  const phaseLabel =
    UPDATE_PHASE_LABEL_KEYS[phase] || phase || UPDATE_PHASE_LABEL_KEYS.idle

  return (
    <div className='space-y-4' role='status' aria-live='polite'>
      <div className='flex items-center justify-between gap-3 text-sm'>
        <span className='font-medium'>{t(phaseLabel)}</span>
        {props.status.target_version && (
          <span className='text-muted-foreground font-mono text-xs'>
            {props.status.prev_version || props.status.current_version}
            {' → '}
            {props.status.target_version}
          </span>
        )}
      </div>
      <ol className='space-y-2'>
        {STEPS.map((step, index) => {
          const complete = active > index || props.done
          const current = active === index && !props.done
          return (
            <li
              key={step.phase}
              className={cn(
                'flex items-center gap-3 text-sm',
                complete && 'text-foreground',
                current && 'text-primary font-medium',
                !complete && !current && 'text-muted-foreground'
              )}
            >
              <span
                className={cn(
                  'flex size-5 shrink-0 items-center justify-center rounded-full border text-[10px]',
                  complete && 'border-primary bg-primary text-primary-foreground',
                  current && 'border-primary'
                )}
              >
                {complete ? '✓' : index + 1}
              </span>
              <span className='min-w-0 flex-1'>{t(step.labelKey)}</span>
              {current && step.phase === 'downloading' && (
                <span className='font-mono text-xs'>{percent}%</span>
              )}
            </li>
          )
        })}
      </ol>
      {phase === 'downloading' && (
        <Progress value={percent} className='w-full'>
          <ProgressLabel className='sr-only'>
            {t('Download progress')}
          </ProgressLabel>
        </Progress>
      )}
      {props.connectionWaiting && (
        <p className='text-muted-foreground text-sm'>
          {t('Waiting for the service to come back online...')}
        </p>
      )}
      {props.status.error_message &&
        (phase === 'failed' || phase === 'rolled_back') && (
          <p className='text-destructive text-sm'>{props.status.error_message}</p>
        )}
    </div>
  )
}
