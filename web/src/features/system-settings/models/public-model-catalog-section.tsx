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
import { useQuery } from '@tanstack/react-query'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { MultiSelect } from '@/components/multi-select'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { getPricing } from '@/features/pricing/api'
import { requireServerSuccess } from '@/lib/server-error-message'

import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'

type PublicModelCatalogSectionProps = {
  defaultValues: {
    'public_model_catalog.enabled': boolean
    'public_model_catalog.vendor_ids': string
  }
}

function parseVendorIds(raw: string): string[] {
  try {
    const parsed = JSON.parse(raw || '[]') as unknown
    if (!Array.isArray(parsed)) return []
    return parsed
      .map((id) => Number(id))
      // 负 ID 为定价默认展示厂商，与 /api/pricing 同源。
      .filter((id) => Number.isInteger(id) && id !== 0)
      .map(String)
  } catch {
    return []
  }
}

export function PublicModelCatalogSection({
  defaultValues,
}: PublicModelCatalogSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const [enabled, setEnabled] = useState(
    defaultValues['public_model_catalog.enabled']
  )
  const [vendorIds, setVendorIds] = useState(() =>
    parseVendorIds(defaultValues['public_model_catalog.vendor_ids'])
  )
  const [baseline, setBaseline] = useState(() => ({
    enabled: defaultValues['public_model_catalog.enabled'],
    vendorIdsJson: JSON.stringify(
      parseVendorIds(defaultValues['public_model_catalog.vendor_ids'])
        .map(Number)
        .sort((a, b) => a - b)
    ),
  }))

  useEffect(() => {
    const nextIds = parseVendorIds(
      defaultValues['public_model_catalog.vendor_ids']
    )
    setEnabled(defaultValues['public_model_catalog.enabled'])
    setVendorIds(nextIds)
    setBaseline({
      enabled: defaultValues['public_model_catalog.enabled'],
      vendorIdsJson: JSON.stringify(
        nextIds.map(Number).sort((a, b) => a - b)
      ),
    })
  }, [defaultValues])

  const { data: pricingData } = useQuery({
    queryKey: ['pricing-vendors-public-catalog'],
    queryFn: async () => requireServerSuccess(await getPricing()),
    staleTime: 60_000,
  })

  const vendorOptions = useMemo(() => {
    const used = new Set(
      (pricingData?.data || [])
        .map((model) => model.vendor_id)
        .filter((id): id is number => typeof id === 'number' && id !== 0)
    )
    return (pricingData?.vendors || [])
      .filter((vendor) => used.has(vendor.id))
      .map((vendor) => ({
        label: vendor.name,
        value: String(vendor.id),
      }))
      .sort((a, b) => a.label.localeCompare(b.label))
  }, [pricingData])

  const currentVendorIdsJson = JSON.stringify(
    vendorIds.map(Number).sort((a, b) => a - b)
  )
  const isDirty =
    enabled !== baseline.enabled || currentVendorIdsJson !== baseline.vendorIdsJson

  const onSave = async () => {
    if (enabled && vendorIds.length === 0) {
      toast.warning(
        t(
          'Public catalog is on with an empty vendor whitelist: anonymous /api/pricing will return no models.'
        )
      )
    }
    const ops: Array<{ key: string; value: string | boolean }> = []
    if (enabled !== baseline.enabled) {
      ops.push({ key: 'public_model_catalog.enabled', value: enabled })
    }
    if (currentVendorIdsJson !== baseline.vendorIdsJson) {
      ops.push({
        key: 'public_model_catalog.vendor_ids',
        value: JSON.stringify(vendorIds.map(Number)),
      })
    }
    for (const op of ops) {
      await updateOption.mutateAsync(op)
    }
    setBaseline({ enabled, vendorIdsJson: currentVendorIdsJson })
  }

  return (
    <SettingsSection title={t('Guest Model Catalog')}>
      <div className='flex flex-col gap-4'>
        <div className='flex items-center justify-between gap-4'>
          <div className='space-y-1'>
            <Label htmlFor='public-model-catalog-enabled'>
              {t('Enable guest vendor whitelist')}
            </Label>
            <p className='text-muted-foreground text-sm'>
              {t(
                'When enabled, anonymous /api/pricing only shows models from the selected vendors. Logged-in users are unaffected.'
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
          <Label>{t('Allowed vendors for guests')}</Label>
          <MultiSelect
            options={vendorOptions}
            selected={vendorIds}
            onChange={setVendorIds}
            placeholder={t('Select vendors')}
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
            {t('Save guest catalog')}
          </Button>
        </div>
      </div>
    </SettingsSection>
  )
}
