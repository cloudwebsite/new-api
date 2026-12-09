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
import { lazy, Suspense, type ReactElement } from 'react'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { formatTimestampToDate } from '@/lib/format'

import {
  compareSystemVersions,
  parseSystemVersion,
  pickNewestSystemVersion,
} from './releases'
import { UPDATE_PHASE_LABEL_KEYS } from './server-api'
import { UpdateProgress } from './update-progress'
import {
  getUpdateErrorMessage,
  type useSystemUpdate,
} from './use-system-update'
import { useOnlineUpdate } from './use-online-update'

const ReleaseMarkdown = lazy(() =>
  import('@/components/ui/markdown').then((module) => ({
    default: module.Markdown,
  }))
)

type SystemUpdateDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  trigger: ReactElement
  update: ReturnType<typeof useSystemUpdate>
}

export function SystemUpdateDialog(props: SystemUpdateDialogProps) {
  const { t } = useTranslation()
  const update = props.update
  const online = useOnlineUpdate(props.open)
  const release = update.release
  const snapshot = update.snapshot
  const serverStatus = online.status
  const showProgress =
    online.updateDone ||
    online.connectionWaiting ||
    online.inFlight ||
    Boolean(
      serverStatus &&
        (serverStatus.busy ||
          ['backing_up', 'downloading', 'applying', 'restarting', 'verifying', 'failed', 'rolled_back'].includes(
            serverStatus.phase
          ))
    )
  const isPrerelease =
    release &&
    (release.prerelease ||
      (parseSystemVersion(release.tag_name)?.stage ?? 3) < 3)
  const canIgnore = release && (update.hasUpdate || update.comparison === null)
  // 多来源取 semver 最大，避免陈旧 serverStatus / localStorage 盖住真实最新版。
  const latestVersion = pickNewestSystemVersion(
    online.checkResult?.latest_version,
    serverStatus?.latest_version,
    release?.tag_name
  )
  const notes =
    online.checkResult?.notes || serverStatus?.notes || release?.body || ''
  const hasUpdate =
    online.checkResult?.has_update ??
    (latestVersion && update.currentVersion
      ? compareSystemVersions(update.currentVersion, latestVersion) === -1
      : (serverStatus?.has_update ?? update.hasUpdate))

  let statusText = t('Updates have not been checked yet.')
  if (update.checking || online.checking) {
    statusText = t('Checking updates...')
  } else if (latestVersion) {
    if (update.isIgnored && !online.checkResult) {
      statusText = t('This version is ignored')
    } else if (hasUpdate) {
      statusText = t('New version available: {{version}}', {
        version: latestVersion,
      })
    } else {
      statusText = t('No newer version available.')
    }
  } else if (snapshot?.lastCheckedAt || serverStatus?.checked_at) {
    statusText = t('No releases found.')
  }

  const supervisorLabel = serverStatus?.supervisor_kind
    ? t('Process manager: {{kind}}', {
        kind: serverStatus.supervisor_kind,
      })
    : ''
  let sourceModeText = t('Auto')
  if (serverStatus?.source_mode === 'github') {
    sourceModeText = t('GitHub direct')
  } else if (serverStatus?.source_mode === 'accel') {
    sourceModeText = t('Accelerated mirror')
  }

  const checkAgain = () => {
    if (online.isRoot) {
      void online.checkNow()
      return
    }
    void update.checkNow()
  }

  return (
    <Dialog
      open={props.open}
      onOpenChange={props.onOpenChange}
      trigger={props.trigger}
      title={t('System updates')}
      bodyClassName='space-y-4'
      footerClassName='sm:flex-wrap'
      footer={
        <>
          {(canIgnore || update.isIgnored) && !showProgress && (
            <Button
              type='button'
              variant='ghost'
              className='sm:me-auto'
              onClick={() => update.setIgnored(!update.isIgnored)}
            >
              {update.isIgnored
                ? t('Restore notifications')
                : t('Ignore this version')}
            </Button>
          )}
          {online.statusError && (
            <Button type='button' variant='outline' onClick={() => void online.reconnect()}>
              {t('Reconnect')}
            </Button>
          )}
          {online.isRoot && serverStatus?.rollback_ready && !showProgress && (
            <Button
              type='button'
              variant='outline'
              disabled={online.applying}
              onClick={() => void online.rollbackNow()}
            >
              {t('Roll back')}
            </Button>
          )}
          <Button
            type='button'
            variant='outline'
            disabled={
              update.checking ||
              online.checking ||
              online.applying ||
              (!online.isRoot && !update.online)
            }
            onClick={checkAgain}
          >
            {update.checking || online.checking ? (
              <>
                <Spinner data-icon='inline-start' aria-hidden='true' />
                {t('Checking updates...')}
              </>
            ) : (
              t('Check again')
            )}
          </Button>
          {online.isRoot && hasUpdate && !showProgress && (
            <Button
              type='button'
              disabled={online.applying || !serverStatus?.update_ready}
              onClick={() => void online.applyNow()}
            >
              {online.applying ? t('Starting update...') : t('Update now')}
            </Button>
          )}
        </>
      }
    >
      <dl className='grid min-w-0 gap-3 text-sm sm:grid-cols-2'>
        <div className='min-w-0'>
          <dt className='text-muted-foreground'>{t('Current version')}</dt>
          <dd className='font-medium break-all'>
            {serverStatus?.current_version ||
              update.currentVersion ||
              t('Unknown version')}
          </dd>
        </div>
        <div className='min-w-0'>
          <dt className='text-muted-foreground'>{t('Latest version')}</dt>
          <dd className='flex flex-wrap items-center gap-2 font-medium break-all'>
            {latestVersion || t('Unknown')}
            {isPrerelease && (
              <Badge variant='warning'>{t('Pre-release')}</Badge>
            )}
          </dd>
        </div>
        {release?.published_at && (
          <div>
            <dt className='text-muted-foreground'>{t('Published at')}</dt>
            <dd>
              {formatTimestampToDate(
                Date.parse(release.published_at),
                'milliseconds'
              )}
            </dd>
          </div>
        )}
        {supervisorLabel && (
          <div className='min-w-0'>
            <dt className='text-muted-foreground'>{t('Process manager')}</dt>
            <dd className='font-medium break-all'>
              {serverStatus?.supervisor_kind}
            </dd>
          </div>
        )}
        {serverStatus?.source_mode && (
          <div className='min-w-0'>
            <dt className='text-muted-foreground'>{t('Source mode')}</dt>
            <dd className='font-medium break-all'>{sourceModeText}</dd>
          </div>
        )}
        {serverStatus?.phase && serverStatus.phase !== 'idle' && (
          <div className='min-w-0'>
            <dt className='text-muted-foreground'>{t('Update status')}</dt>
            <dd className='font-medium'>
              {t(
                UPDATE_PHASE_LABEL_KEYS[serverStatus.phase] || serverStatus.phase
              )}
            </dd>
          </div>
        )}
      </dl>
      {statusText && !showProgress && (
        <p role='status' aria-live='polite' className='text-sm'>
          {statusText}
        </p>
      )}
      {serverStatus?.update_hint && !serverStatus.update_ready && (
        <Alert>
          <AlertDescription>{serverStatus.update_hint}</AlertDescription>
        </Alert>
      )}
      {online.statusError && (
        <Alert variant='destructive'>
          <AlertDescription>{online.statusError}</AlertDescription>
        </Alert>
      )}
      {!update.online && !online.isRoot && (
        <Alert>
          <AlertDescription>
            {t('You are offline. Updates will be checked when you reconnect.')}
          </AlertDescription>
        </Alert>
      )}
      {snapshot?.error && !online.isRoot && (
        <Alert variant='destructive'>
          <AlertDescription>
            {getUpdateErrorMessage(snapshot.error, t)}
            {release && (
              <p>{t('Showing the last successfully checked release.')}</p>
            )}
          </AlertDescription>
        </Alert>
      )}
      {showProgress && serverStatus && (
        <UpdateProgress
          status={serverStatus}
          done={online.updateDone}
          connectionWaiting={online.connectionWaiting}
        />
      )}
      {props.open && notes && !showProgress && (
        <Suspense fallback={<Skeleton className='h-24 w-full' />}>
          <ReleaseMarkdown>{notes}</ReleaseMarkdown>
        </Suspense>
      )}
      {props.open && !notes && !showProgress && latestVersion && (
        <p className='text-muted-foreground text-sm'>
          {t('No release notes provided.')}
        </p>
      )}
    </Dialog>
  )
}
