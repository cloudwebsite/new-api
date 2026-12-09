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
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Spinner } from '@/components/ui/spinner'
import { Textarea } from '@/components/ui/textarea'
import {
  fetchSelfUpdateSource,
  updateSelfUpdateSource,
  type SelfUpdateSourceConfig,
} from '@/features/system-update/server-api'
import { handleServerError } from '@/lib/handle-server-error'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import { SettingsSection } from '../components/settings-section'

const DEFAULT_CONFIG: SelfUpdateSourceConfig = {
  mode: 'auto',
  accelerators: [
    'https://gh-proxy.com',
    'https://ghfast.top',
    'https://ghproxy.net',
  ],
  supervisor: 'auto',
}

type UpdateSourceSectionProps = {
  /** 嵌在「系统维护」内时不包 SettingsSection */
  embedded?: boolean
}

export function UpdateSourceSection(props: UpdateSourceSectionProps = {}) {
  const { t } = useTranslation()
  const isRoot = useAuthStore(
    (state) => (state.auth.user?.role ?? 0) >= ROLE.SUPER_ADMIN
  )
  const [config, setConfig] = useState<SelfUpdateSourceConfig | null>(null)
  const [accelsText, setAccelsText] = useState('')
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (!isRoot) return
    let cancelled = false
    setLoading(true)
    void fetchSelfUpdateSource()
      .then((data) => {
        if (cancelled) return
        setConfig(data)
        setAccelsText((data.accelerators || []).join('\n'))
      })
      .catch((error) => {
        if (cancelled) return
        handleServerError(error, t('Failed to load update source settings'))
        setConfig(DEFAULT_CONFIG)
        setAccelsText(DEFAULT_CONFIG.accelerators.join('\n'))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [isRoot, t])

  if (!isRoot) return null

  const save = async () => {
    if (!config) return
    const next: SelfUpdateSourceConfig = {
      ...config,
      accelerators: accelsText
        .split('\n')
        .map((line) => line.trim())
        .filter(Boolean),
    }
    setSaving(true)
    try {
      const saved = await updateSelfUpdateSource(next)
      setConfig(saved)
      setAccelsText((saved.accelerators || []).join('\n'))
      toast.success(t('Update source settings saved'))
    } catch (error) {
      handleServerError(error, t('Failed to save update source settings'))
    } finally {
      setSaving(false)
    }
  }

  const body =
    loading || !config ? (
      <div className='text-muted-foreground flex items-center gap-2 text-sm'>
        <Spinner data-icon='inline-start' aria-hidden='true' />
        {t('Loading...')}
      </div>
    ) : (
      <div className='space-y-6'>
        {props.embedded && (
          <div className='text-sm font-medium'>{t('Update source')}</div>
        )}
        <div className='space-y-3'>
          <div className='text-sm font-medium'>{t('Source mode')}</div>
          <p className='text-muted-foreground text-sm'>
            {t(
              'Auto probes GitHub first, then falls back to accelerated mirrors. Pin a mode when the network path is known.'
            )}
          </p>
          <RadioGroup
            value={config.mode}
            onValueChange={(value) =>
              setConfig({
                ...config,
                mode: value as SelfUpdateSourceConfig['mode'],
              })
            }
            className='grid gap-3 sm:grid-cols-3'
          >
            <Label
              className='flex cursor-pointer items-center gap-3 rounded-lg border p-3'
              htmlFor='update-source-auto'
            >
              <RadioGroupItem value='auto' id='update-source-auto' />
              {t('Auto')}
            </Label>
            <Label
              className='flex cursor-pointer items-center gap-3 rounded-lg border p-3'
              htmlFor='update-source-github'
            >
              <RadioGroupItem value='github' id='update-source-github' />
              {t('GitHub direct')}
            </Label>
            <Label
              className='flex cursor-pointer items-center gap-3 rounded-lg border p-3'
              htmlFor='update-source-accel'
            >
              <RadioGroupItem value='accel' id='update-source-accel' />
              {t('Accelerated mirror')}
            </Label>
          </RadioGroup>
        </div>

        {(config.mode === 'auto' || config.mode === 'accel') && (
          <div className='space-y-3'>
            <div className='text-sm font-medium'>
              {t('Accelerated mirror list')}
            </div>
            <p className='text-muted-foreground text-sm'>
              {t(
                'One URL per line. Auto mode tries GitHub first, then these mirrors in order.'
              )}
            </p>
            <Textarea
              value={accelsText}
              onChange={(event) => setAccelsText(event.target.value)}
              rows={4}
              placeholder={'https://gh-proxy.com\nhttps://ghfast.top'}
            />
          </div>
        )}

        <div className='space-y-3'>
          <div className='text-sm font-medium'>{t('Process manager')}</div>
          <p className='text-muted-foreground text-sm'>
            {t(
              'Override when auto-detection is wrong. This decides how the process restarts after an update.'
            )}
          </p>
          <RadioGroup
            value={config.supervisor}
            onValueChange={(value) =>
              setConfig({
                ...config,
                supervisor: value as SelfUpdateSourceConfig['supervisor'],
              })
            }
            className='grid gap-3 sm:grid-cols-2 lg:grid-cols-4'
          >
            <Label
              className='flex cursor-pointer items-center gap-3 rounded-lg border p-3'
              htmlFor='update-supervisor-auto'
            >
              <RadioGroupItem value='auto' id='update-supervisor-auto' />
              {t('Auto detect')}
            </Label>
            <Label
              className='flex cursor-pointer items-center gap-3 rounded-lg border p-3'
              htmlFor='update-supervisor-systemd'
            >
              <RadioGroupItem
                value='systemd'
                id='update-supervisor-systemd'
              />
              systemd
            </Label>
            <Label
              className='flex cursor-pointer items-center gap-3 rounded-lg border p-3'
              htmlFor='update-supervisor-supervisord'
            >
              <RadioGroupItem
                value='supervisord'
                id='update-supervisor-supervisord'
              />
              supervisord
            </Label>
            <Label
              className='flex cursor-pointer items-center gap-3 rounded-lg border p-3'
              htmlFor='update-supervisor-none'
            >
              <RadioGroupItem value='none' id='update-supervisor-none' />
              {t('Bare process')}
            </Label>
          </RadioGroup>
        </div>

        <Button type='button' disabled={saving} onClick={() => void save()}>
          {saving ? (
            <>
              <Spinner data-icon='inline-start' aria-hidden='true' />
              {t('Saving...')}
            </>
          ) : (
            t('Save update source settings')
          )}
        </Button>
      </div>
    )

  if (props.embedded) {
    return <div className='space-y-4 border-t pt-6'>{body}</div>
  }

  return <SettingsSection title={t('Update source')}>{body}</SettingsSection>
}
