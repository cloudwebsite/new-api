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
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { MultiSelect } from '@/components/multi-select'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'

import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'

type PublicModelCatalogSectionProps = {
  defaultValues: {
    'public_model_catalog.enabled': boolean
    'public_model_catalog.group_names': string
  }
  groupRatioJson?: string
}

function parseGroupNames(raw: string): string[] {
  try {
    const parsed = JSON.parse(raw || '[]') as unknown
    if (!Array.isArray(parsed)) return []
    const seen = new Set<string>()
    const names: string[] = []
    for (const item of parsed) {
      if (typeof item !== 'string') continue
      const name = item.trim()
      if (!name || name === 'auto' || seen.has(name)) continue
      seen.add(name)
      names.push(name)
    }
    return names
  } catch {
    return []
  }
}

function parseGroupRatioNames(raw: string | undefined): string[] {
  try {
    const parsed = JSON.parse(raw || '{}') as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return []
    }
    return Object.keys(parsed as Record<string, unknown>)
      .map((name) => name.trim())
      .filter((name) => name && name !== 'auto')
      .sort((a, b) => a.localeCompare(b))
  } catch {
    return []
  }
}

export function PublicModelCatalogSection({
  defaultValues,
  groupRatioJson,
}: PublicModelCatalogSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const [enabled, setEnabled] = useState(
    defaultValues['public_model_catalog.enabled']
  )
  const [groupNames, setGroupNames] = useState(() =>
    parseGroupNames(defaultValues['public_model_catalog.group_names'])
  )
  const [baseline, setBaseline] = useState(() => ({
    enabled: defaultValues['public_model_catalog.enabled'],
    groupNamesJson: JSON.stringify(
      parseGroupNames(defaultValues['public_model_catalog.group_names']).sort(
        (a, b) => a.localeCompare(b)
      )
    ),
  }))

  useEffect(() => {
    const nextNames = parseGroupNames(
      defaultValues['public_model_catalog.group_names']
    )
    setEnabled(defaultValues['public_model_catalog.enabled'])
    setGroupNames(nextNames)
    setBaseline({
      enabled: defaultValues['public_model_catalog.enabled'],
      groupNamesJson: JSON.stringify(
        [...nextNames].sort((a, b) => a.localeCompare(b))
      ),
    })
  }, [defaultValues])

  const groupOptions = useMemo(() => {
    const fromRatio = parseGroupRatioNames(groupRatioJson)
    const selected = new Set(groupNames)
    const merged = new Set([...fromRatio, ...selected])
    return [...merged]
      .sort((a, b) => a.localeCompare(b))
      .map((name) => ({
        label: name,
        value: name,
      }))
  }, [groupNames, groupRatioJson])

  const currentGroupNamesJson = JSON.stringify(
    [...groupNames].sort((a, b) => a.localeCompare(b))
  )
  const isDirty =
    enabled !== baseline.enabled ||
    currentGroupNamesJson !== baseline.groupNamesJson

  const onSave = async () => {
    if (enabled && groupNames.length === 0) {
      toast.warning(
        t(
          'Public catalog is on with an empty channel group whitelist: requests without a business API key, or keys with channel group limits off, will see an empty pricing catalog.'
        )
      )
    }
    const ops: Array<{ key: string; value: string | boolean }> = []
    if (enabled !== baseline.enabled) {
      ops.push({ key: 'public_model_catalog.enabled', value: enabled })
    }
    if (currentGroupNamesJson !== baseline.groupNamesJson) {
      ops.push({
        key: 'public_model_catalog.group_names',
        value: JSON.stringify(groupNames),
      })
    }
    for (const op of ops) {
      await updateOption.mutateAsync(op)
    }
    setBaseline({ enabled, groupNamesJson: currentGroupNamesJson })
  }

  return (
    <SettingsSection title={t('Public Model Catalog')}>
      <div className='flex flex-col gap-4'>
        <div className='flex items-center justify-between gap-4'>
          <div className='space-y-1'>
            <Label htmlFor='public-model-catalog-enabled'>
              {t('Enable public channel group whitelist')}
            </Label>
            <p className='text-muted-foreground text-sm'>
              {t(
                'Applies when there is no business API key, or the key has channel group limits off. Models with extra vendors then show only the extra card.'
              )}
            </p>
          </div>
          <Switch
            id='public-model-catalog-enabled'
            checked={enabled}
            onCheckedChange={setEnabled}
          />
        </div>

        <div className='space-y-2'>
          <Label>{t('Allowed channel groups for public catalog')}</Label>
          <MultiSelect
            options={groupOptions}
            selected={groupNames}
            onChange={setGroupNames}
            placeholder={t('Select channel groups')}
          />
          <p className='text-muted-foreground text-sm'>
            {t(
              'Empty whitelist with the switch on returns an empty pricing catalog.'
            )}
          </p>
        </div>

        <div className='flex justify-end'>
          <Button
            type='button'
            disabled={!isDirty || updateOption.isPending}
            onClick={() => void onSave()}
          >
            {t('Save public catalog')}
          </Button>
        </div>
      </div>
    </SettingsSection>
  )
}
