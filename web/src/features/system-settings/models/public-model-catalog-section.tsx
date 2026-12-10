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

export function PublicModelCatalogSection({
  defaultValues,
}: PublicModelCatalogSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const [enabled, setEnabled] = useState(
    defaultValues['public_model_catalog.enabled']
  )
  const [baselineEnabled, setBaselineEnabled] = useState(
    defaultValues['public_model_catalog.enabled']
  )

  useEffect(() => {
    setEnabled(defaultValues['public_model_catalog.enabled'])
    setBaselineEnabled(defaultValues['public_model_catalog.enabled'])
  }, [defaultValues])

  const isDirty = enabled !== baselineEnabled

  const onSave = async () => {
    if (enabled !== baselineEnabled) {
      await updateOption.mutateAsync({
        key: 'public_model_catalog.enabled',
        value: enabled,
      })
      setBaselineEnabled(enabled)
    }
    // group_names 已废弃：保存时清空残留白名单，避免旧配置误导运维。
    if (defaultValues['public_model_catalog.group_names'] !== '[]') {
      await updateOption.mutateAsync({
        key: 'public_model_catalog.group_names',
        value: '[]',
      })
    }
  }

  return (
    <SettingsSection title={t('Public Model Catalog')}>
      <div className='flex flex-col gap-4'>
        <div className='flex items-center justify-between gap-4'>
          <div className='space-y-1'>
            <Label htmlFor='public-model-catalog-enabled'>
              {t('Enable public catalog (channel-group-limit off view)')}
            </Label>
            <p className='text-muted-foreground text-sm'>
              {t(
                'Public catalog matches the view when channel group limits are off: models with extra vendors show only the extra card. This is not tied to whether an API key is present.'
              )}
            </p>
          </div>
          <Switch
            id='public-model-catalog-enabled'
            checked={enabled}
            onCheckedChange={setEnabled}
          />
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
