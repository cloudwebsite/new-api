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
import { Layers } from 'lucide-react'
import { useEffect, useMemo } from 'react'
import type { UseFormReturn } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import {
  SideDrawerSection,
  SideDrawerSectionHeader,
} from '@/components/drawer-layout'
import { MultiSelect } from '@/components/multi-select'
import {
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { requireServerSuccess } from '@/lib/server-error-message'
import { getVendors } from '@/features/models/api'
import { vendorsQueryKeys } from '@/features/models/lib/query-keys'

import { BUILTIN_DISPLAY_VENDORS } from '../../../lib/builtin-display-vendors'
import type { ChannelFormValues } from '../../../lib/channel-form'
import { parseModelsString } from '../../../lib/model-mapping-validation'

type ChannelExtraDisplaySectionProps = {
  form: UseFormReturn<ChannelFormValues>
}

export function ChannelExtraDisplaySection(
  props: ChannelExtraDisplaySectionProps
) {
  const { t } = useTranslation()
  const modelsValue = props.form.watch('models')
  const selectedNames = props.form.watch('extra_display_model_names') ?? []
  const aliases = props.form.watch('extra_display_aliases') ?? {}

  const channelModels = useMemo(
    () => parseModelsString(modelsValue || ''),
    [modelsValue]
  )

  const modelOptions = useMemo(
    () =>
      channelModels.map((name) => ({
        label: name,
        value: name,
      })),
    [channelModels]
  )

  const { data: vendorsData } = useQuery({
    queryKey: vendorsQueryKeys.list({ page_size: 1000 }),
    queryFn: async () =>
      requireServerSuccess(await getVendors({ page_size: 1000 })),
  })

  const selectedVendorId = props.form.watch('extra_display_vendor_id') ?? 0

  const vendorOptions = useMemo(() => {
    const items = vendorsData?.data?.items ?? []
    const saved = items
      .filter((vendor) => vendor.status === 1)
      .map((vendor) => ({
        label: vendor.name,
        value: String(vendor.id),
      }))
    const savedNames = new Set(saved.map((item) => item.label.toLowerCase()))
    const builtins = BUILTIN_DISPLAY_VENDORS.filter(
      (vendor) => !savedNames.has(vendor.name.toLowerCase())
    ).map((vendor) => ({
      label: vendor.name,
      value: String(vendor.id),
    }))
    const merged = [...saved, ...builtins]
    // 已选内置 ID 若被同名库记录挤掉，仍保留当前选项以便回显。
    if (
      selectedVendorId !== 0 &&
      !merged.some((item) => item.value === String(selectedVendorId))
    ) {
      const builtin = BUILTIN_DISPLAY_VENDORS.find(
        (vendor) => vendor.id === selectedVendorId
      )
      if (builtin) {
        merged.push({ label: builtin.name, value: String(builtin.id) })
      }
    }
    return merged.sort((a, b) => a.label.localeCompare(b.label))
  }, [selectedVendorId, vendorsData?.data?.items])

  const syncSelectedNames = (next: string[]) => {
    const allowed = new Set(channelModels)
    const cleaned = next.filter((name) => allowed.has(name))
    props.form.setValue('extra_display_model_names', cleaned, {
      shouldDirty: true,
    })
    const nextAliases: Record<string, string> = {}
    for (const name of cleaned) {
      const alias = aliases[name]
      if (alias && alias.trim() && alias.trim() !== name) {
        nextAliases[name] = alias
      }
    }
    props.form.setValue('extra_display_aliases', nextAliases, {
      shouldDirty: true,
    })
    if (cleaned.length === 0) {
      props.form.setValue('extra_display_vendor_id', 0, { shouldDirty: true })
    }
  }

  // 渠道模型列表变更时，丢掉已不在列表中的勾选。
  useEffect(() => {
    const allowed = new Set(channelModels)
    if (selectedNames.some((name) => !allowed.has(name))) {
      syncSelectedNames(selectedNames.filter((name) => allowed.has(name)))
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- only prune when models change
  }, [channelModels.join(',')])

  return (
    <SideDrawerSection>
      <SideDrawerSectionHeader
        title={t('Extra vendor display')}
        description={t(
          'Show selected models again under another vendor on the model square, including built-in vendors. Change the display name only when you need an alias.'
        )}
        icon={<Layers className='h-4 w-4' aria-hidden='true' />}
        iconTone='chart-3'
      />
      <div className='space-y-4'>
        <FormField
          control={props.form.control}
          name='extra_display_model_names'
          render={({ field }) => (
            <FormItem>
              <FormLabel>{t('Models for extra display')}</FormLabel>
              <FormControl>
                <MultiSelect
                  options={modelOptions}
                  selected={field.value ?? []}
                  onChange={syncSelectedNames}
                  placeholder={t('Select models from this channel')}
                  allowCreate={false}
                />
              </FormControl>
              <FormDescription>
                {t(
                  'Tip: type a filter such as gpt in the list, then remove models you do not want.'
                )}
              </FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />

        {(selectedNames.length > 0 || selectedVendorId !== 0) && (
          <FormField
            control={props.form.control}
            name='extra_display_vendor_id'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Extra display vendor')}</FormLabel>
                <Select
                  value={
                    field.value != null && field.value !== 0
                      ? String(field.value)
                      : ''
                  }
                  onValueChange={(value) => {
                    field.onChange(value ? Number(value) : 0)
                  }}
                >
                  <FormControl>
                    <SelectTrigger>
                      <SelectValue
                        placeholder={t('Select a vendor')}
                      />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    {vendorOptions.map((option) => (
                      <SelectItem key={option.value} value={option.value}>
                        {option.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <FormMessage />
              </FormItem>
            )}
          />
        )}

        {selectedNames.length > 0 && (
          <div className='space-y-3'>
            <FormLabel>{t('Display name overrides')}</FormLabel>
            <FormDescription>
              {t(
                'Left is the real model id. Change the right side only when the extra card should use a different name.'
              )}
            </FormDescription>
            {selectedNames.map((realName) => (
              <div
                key={realName}
                className='grid grid-cols-1 gap-2 sm:grid-cols-2'
              >
                <Input value={realName} readOnly disabled />
                <Input
                  value={aliases[realName] ?? realName}
                  onChange={(event) => {
                    const next = { ...aliases }
                    const value = event.target.value
                    if (!value.trim() || value.trim() === realName) {
                      delete next[realName]
                    } else {
                      next[realName] = value
                    }
                    props.form.setValue('extra_display_aliases', next, {
                      shouldDirty: true,
                    })
                  }}
                  placeholder={realName}
                />
              </div>
            ))}
          </div>
        )}
      </div>
    </SideDrawerSection>
  )
}
