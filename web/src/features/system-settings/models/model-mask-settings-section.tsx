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
import { Plus, Power, PowerOff, Trash2 } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'

import {
  SettingsForm,
  SettingsSwitchContent,
  SettingsSwitchItem,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'
import { safeJsonParse } from '../utils/json-parser'

export type ModelMaskScope = 'model_id' | 'vendor_text' | 'icon'

export type ModelMaskRuleRow = {
  keyword: string
  replace: string
  scope: ModelMaskScope
  enabled: boolean
}

type ModelMaskSettingsSectionProps = {
  defaultValues: {
    'model_mask_setting.enabled': boolean
    'model_mask_setting.rules_saved': boolean
    'model_mask_setting.rules': string
  }
}

const SCOPE_OPTIONS: Array<{ value: ModelMaskScope; labelKey: string }> = [
  { value: 'model_id', labelKey: 'Model ID' },
  { value: 'vendor_text', labelKey: 'Vendor & text' },
  { value: 'icon', labelKey: 'Icon only' },
]

function parseRules(raw: string): ModelMaskRuleRow[] {
  const parsed = safeJsonParse<ModelMaskRuleRow[]>(raw, {
    fallback: [],
    silent: true,
    context: 'model_mask_setting.rules',
  })
  if (!Array.isArray(parsed)) return []
  return parsed.map((row) => ({
    keyword: String(row?.keyword ?? ''),
    replace: String(row?.replace ?? ''),
    scope: (row?.scope as ModelMaskScope) || 'model_id',
    enabled: Boolean(row?.enabled),
  }))
}

function normalizeRules(rules: ModelMaskRuleRow[]): ModelMaskRuleRow[] {
  return rules.map((row) => ({
    keyword: row.keyword.trim(),
    replace: row.replace,
    scope: row.scope,
    enabled: row.enabled,
  }))
}

function looksLikeUpstreamModelID(value: string): boolean {
  const lower = value.trim().toLowerCase()
  if (!lower) return false
  if (
    /^(gpt-|chatgpt-|claude-|gemini-|grok-|deepseek-|qwen-|mistral-|mixtral-|command-|llama-|doubao-|ernie-|spark-|yi-|glm-|hunyuan-|minimax-|baichuan-|skylark-)/.test(
      lower
    )
  ) {
    return true
  }
  return /^(o1|o3|o4|moonshot|abab|sensechat)([.-]|$)/.test(lower)
}

export function ModelMaskSettingsSection({
  defaultValues,
}: ModelMaskSettingsSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()
  const [enabled, setEnabled] = useState(
    defaultValues['model_mask_setting.enabled']
  )
  const [rulesSaved, setRulesSaved] = useState(
    defaultValues['model_mask_setting.rules_saved']
  )
  const [rules, setRules] = useState(() =>
    parseRules(defaultValues['model_mask_setting.rules'])
  )
  const [selected, setSelected] = useState<Set<number>>(() => new Set())
  const [restoreOpen, setRestoreOpen] = useState(false)
  const [batchDeleteOpen, setBatchDeleteOpen] = useState(false)
  const [baseline, setBaseline] = useState(() => ({
    enabled: defaultValues['model_mask_setting.enabled'],
    rulesSaved: defaultValues['model_mask_setting.rules_saved'],
    rulesJson: JSON.stringify(
      normalizeRules(parseRules(defaultValues['model_mask_setting.rules']))
    ),
  }))

  useEffect(() => {
    const nextRules = parseRules(defaultValues['model_mask_setting.rules'])
    setEnabled(defaultValues['model_mask_setting.enabled'])
    setRulesSaved(defaultValues['model_mask_setting.rules_saved'])
    setRules(nextRules)
    setSelected(new Set())
    setBaseline({
      enabled: defaultValues['model_mask_setting.enabled'],
      rulesSaved: defaultValues['model_mask_setting.rules_saved'],
      rulesJson: JSON.stringify(normalizeRules(nextRules)),
    })
  }, [defaultValues])

  const currentRulesJson = useMemo(
    () => JSON.stringify(normalizeRules(rules)),
    [rules]
  )
  const isDirty =
    enabled !== baseline.enabled || currentRulesJson !== baseline.rulesJson

  const selectedCount = selected.size
  const allSelected = rules.length > 0 && selectedCount === rules.length
  const someSelected = selectedCount > 0 && !allSelected

  const updateRule = (index: number, patch: Partial<ModelMaskRuleRow>) => {
    setRules((prev) =>
      prev.map((row, i) => (i === index ? { ...row, ...patch } : row))
    )
  }

  const addRule = () => {
    setRules((prev) => [
      ...prev,
      { keyword: '', replace: '', scope: 'model_id', enabled: true },
    ])
  }

  const removeRule = (index: number) => {
    setRules((prev) => prev.filter((_, i) => i !== index))
    setSelected((prev) => {
      const next = new Set<number>()
      for (const i of prev) {
        if (i < index) next.add(i)
        else if (i > index) next.add(i - 1)
      }
      return next
    })
  }

  const toggleSelectAll = (checked: boolean) => {
    if (checked) {
      setSelected(new Set(rules.map((_, index) => index)))
      return
    }
    setSelected(new Set())
  }

  const toggleSelectRow = (index: number, checked: boolean) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (checked) next.add(index)
      else next.delete(index)
      return next
    })
  }

  const batchSetEnabled = (nextEnabled: boolean) => {
    if (selectedCount === 0) return
    setRules((prev) =>
      prev.map((row, index) =>
        selected.has(index) ? { ...row, enabled: nextEnabled } : row
      )
    )
  }

  const batchDeleteSelected = () => {
    if (selectedCount === 0) return
    setRules((prev) => prev.filter((_, index) => !selected.has(index)))
    setSelected(new Set())
    setBatchDeleteOpen(false)
  }

  const onSave = async () => {
    // Keyword = real channel/ability id; Replace = client-facing alias.
    // Auto-swap clearly reversed model_id rows before validate/persist.
    const directionFixed = normalizeRules(rules).map((row) => {
      if (row.scope !== 'model_id') return row
      const keyword = row.keyword.trim()
      const replace = row.replace.trim()
      if (!keyword || !replace) return row
      if (
        looksLikeUpstreamModelID(replace) &&
        !looksLikeUpstreamModelID(keyword)
      ) {
        return { ...row, keyword: replace, replace: keyword }
      }
      return row
    })
    const normalized = normalizeRules(directionFixed)
    if (normalized.some((row) => row.keyword === '')) {
      toast.error(t('Real model keyword is required'))
      return
    }
    const seen = new Set<string>()
    for (const row of normalized) {
      const key = `${row.keyword.toLowerCase()}|${row.scope}`
      if (seen.has(key)) {
        toast.error(t('Duplicate keyword for the same scope'))
        return
      }
      seen.add(key)
      if (row.keyword.toLowerCase() === row.replace.trim().toLowerCase()) {
        toast.error(
          t('Client-facing ID must differ from the real model keyword')
        )
        return
      }
    }
    const rulesJson = JSON.stringify(normalized)
    const rulesChanged = rulesJson !== baseline.rulesJson
    const hasEnabledModelID = normalized.some(
      (row) => row.enabled && row.scope === 'model_id'
    )
    // Saving model-id rules without the master switch leaves pricing and chat
    // on real names while the table looks configured — turn replacement on.
    const nextEnabled = enabled || (rulesChanged && hasEnabledModelID)
    if (nextEnabled && !enabled && rulesChanged && hasEnabledModelID) {
      toast.message(
        t(
          'Model keyword replacement was turned on so your mappings can take effect'
        )
      )
    }
    if (nextEnabled !== baseline.enabled) {
      await updateOption.mutateAsync({
        key: 'model_mask_setting.enabled',
        value: nextEnabled,
      })
    }
    // Only persist rules when the table actually changed. Saving enable alone
    // must not write rules=[] + rules_saved=true and replace server defaults.
    if (rulesChanged) {
      await updateOption.mutateAsync({
        key: 'model_mask_setting.rules',
        value: rulesJson,
      })
      await updateOption.mutateAsync({
        key: 'model_mask_setting.rules_saved',
        value: true,
      })
    }
    setEnabled(nextEnabled)
    setRules(normalized)
    setSelected(new Set())
    const nextRulesSaved = rulesChanged ? true : rulesSaved
    setRulesSaved(nextRulesSaved)
    setBaseline({
      enabled: nextEnabled,
      rulesSaved: nextRulesSaved,
      rulesJson,
    })
  }

  const onRestoreDefaults = async () => {
    // rules_saved=false restores the built-in default rows on the server.
    await updateOption.mutateAsync({
      key: 'model_mask_setting.rules_saved',
      value: false,
    })
    setSelected(new Set())
    setRestoreOpen(false)
  }

  return (
    <SettingsSection title={t('Model Keyword Replacement')}>
      <SettingsForm
        onSubmit={(event) => {
          event.preventDefault()
          void onSave()
        }}
      >
        <SettingsPageFormActions
          onSave={() => void onSave()}
          onReset={() => setRestoreOpen(true)}
          isSaving={updateOption.isPending}
          isSaveDisabled={!isDirty}
          resetLabel='Restore defaults'
          saveLabel='Save replacement rules'
        />

        <div className='space-y-6'>
          <SettingsSwitchItem>
            <SettingsSwitchContent>
              <Label className='text-sm font-medium'>
                {t('Enable model keyword replacement')}
              </Label>
              <p className='text-muted-foreground text-xs'>
                {t(
                  'Replace model and vendor keywords in user-facing lists, responses, and usage logs to support differentiated billing and make public price comparison harder. Channel storage keeps the real names.'
                )}
              </p>
              {!enabled &&
              rules.some(
                (row) =>
                  row.enabled &&
                  row.scope === 'model_id' &&
                  row.replace.trim() !== ''
              ) ? (
                <p className='text-destructive text-xs'>
                  {t(
                    'Replacement is off: Model Square and chat completions still use real model ids until you enable this switch and save.'
                  )}
                </p>
              ) : null}
            </SettingsSwitchContent>
            <Switch checked={enabled} onCheckedChange={setEnabled} />
          </SettingsSwitchItem>

          <div className='flex flex-wrap items-center gap-2'>
            {!rulesSaved ? (
              <Badge variant='secondary'>{t('Using defaults (unsaved)')}</Badge>
            ) : (
              <Badge variant='outline'>{t('Custom rules saved')}</Badge>
            )}
            <Button type='button' variant='outline' size='sm' onClick={addRule}>
              <Plus data-icon='inline-start' />
              {t('Add rule')}
            </Button>
            {selectedCount > 0 ? (
              <>
                <Badge variant='secondary'>
                  {t('{{count}} rule(s) selected', { count: selectedCount })}
                </Badge>
                <Tooltip>
                  <TooltipTrigger
                    render={
                      <Button
                        type='button'
                        variant='outline'
                        size='sm'
                        onClick={() => batchSetEnabled(true)}
                        aria-label={t('Enable selected rules')}
                      />
                    }
                  >
                    <Power data-icon='inline-start' />
                    {t('Enable')}
                  </TooltipTrigger>
                  <TooltipContent>
                    <p>{t('Enable selected rules')}</p>
                  </TooltipContent>
                </Tooltip>
                <Tooltip>
                  <TooltipTrigger
                    render={
                      <Button
                        type='button'
                        variant='outline'
                        size='sm'
                        onClick={() => batchSetEnabled(false)}
                        aria-label={t('Disable selected rules')}
                      />
                    }
                  >
                    <PowerOff data-icon='inline-start' />
                    {t('Disable')}
                  </TooltipTrigger>
                  <TooltipContent>
                    <p>{t('Disable selected rules')}</p>
                  </TooltipContent>
                </Tooltip>
                <Tooltip>
                  <TooltipTrigger
                    render={
                      <Button
                        type='button'
                        variant='outline'
                        size='sm'
                        onClick={() => setBatchDeleteOpen(true)}
                        aria-label={t('Delete selected rules')}
                      />
                    }
                  >
                    <Trash2 data-icon='inline-start' />
                    {t('Delete')}
                  </TooltipTrigger>
                  <TooltipContent>
                    <p>{t('Delete selected rules')}</p>
                  </TooltipContent>
                </Tooltip>
              </>
            ) : null}
          </div>

          <p className='text-muted-foreground text-xs'>
            {t(
              'For Model ID scope: left column is the real channel model id (example: gpt-4o-mini); right column is the client-facing alias (example: m-02 or kkkkt-5-mini).'
            )}
          </p>

          <div className='overflow-x-auto rounded-md border'>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className='w-10'>
                    <Checkbox
                      aria-label={t('Select all rules')}
                      checked={allSelected}
                      indeterminate={someSelected}
                      onCheckedChange={(checked) =>
                        toggleSelectAll(checked === true)
                      }
                      disabled={rules.length === 0}
                    />
                  </TableHead>
                  <TableHead>{t('Real model keyword')}</TableHead>
                  <TableHead>{t('Client-facing alias')}</TableHead>
                  <TableHead>{t('Scope')}</TableHead>
                  <TableHead>{t('Enabled')}</TableHead>
                  <TableHead className='w-16' />
                </TableRow>
              </TableHeader>
              <TableBody>
                {rules.length === 0 ? (
                  <TableRow>
                    <TableCell
                      colSpan={6}
                      className='text-muted-foreground text-center'
                    >
                      {t('No replacement rules yet')}
                    </TableCell>
                  </TableRow>
                ) : (
                  rules.map((row, index) => (
                    <TableRow
                      key={`${row.scope}-${index}`}
                      data-state={selected.has(index) ? 'selected' : undefined}
                    >
                      <TableCell>
                        <Checkbox
                          aria-label={t('Select rule {{index}}', {
                            index: index + 1,
                          })}
                          checked={selected.has(index)}
                          onCheckedChange={(checked) =>
                            toggleSelectRow(index, checked === true)
                          }
                        />
                      </TableCell>
                      <TableCell>
                        <Input
                          value={row.keyword}
                          onChange={(event) =>
                            updateRule(index, {
                              keyword: event.target.value,
                            })
                          }
                          placeholder={t('e.g. gpt-4o-mini')}
                        />
                      </TableCell>
                      <TableCell>
                        <Input
                          value={row.replace}
                          onChange={(event) =>
                            updateRule(index, {
                              replace: event.target.value,
                            })
                          }
                          placeholder={t('e.g. m-02')}
                        />
                      </TableCell>
                      <TableCell>
                        <Select
                          value={row.scope}
                          onValueChange={(value) => {
                            if (
                              value === 'model_id' ||
                              value === 'vendor_text' ||
                              value === 'icon'
                            ) {
                              updateRule(index, { scope: value })
                            }
                          }}
                        >
                          <SelectTrigger>
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            {SCOPE_OPTIONS.map((option) => (
                              <SelectItem
                                key={option.value}
                                value={option.value}
                              >
                                {t(option.labelKey)}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </TableCell>
                      <TableCell>
                        <Switch
                          checked={row.enabled}
                          onCheckedChange={(checked) =>
                            updateRule(index, { enabled: checked })
                          }
                        />
                      </TableCell>
                      <TableCell>
                        <Button
                          type='button'
                          variant='ghost'
                          size='icon'
                          onClick={() => removeRule(index)}
                          aria-label={t('Delete rule')}
                        >
                          <Trash2 className='h-4 w-4' />
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))
                )}
              </TableBody>
            </Table>
          </div>
        </div>
      </SettingsForm>

      <ConfirmDialog
        open={restoreOpen}
        onOpenChange={setRestoreOpen}
        title={t('Restore default replacement rules?')}
        desc={t(
          'This discards custom keyword rows and returns to the built-in defaults. The enable switch is kept as-is.'
        )}
        confirmText={t('Restore defaults')}
        destructive
        isLoading={updateOption.isPending}
        handleConfirm={() => void onRestoreDefaults()}
      />

      <ConfirmDialog
        open={batchDeleteOpen}
        onOpenChange={setBatchDeleteOpen}
        title={t('Delete selected replacement rules?')}
        desc={t(
          'Remove {{count}} selected rule(s) from the table. Save to apply the change.',
          { count: selectedCount }
        )}
        confirmText={t('Delete')}
        destructive
        handleConfirm={batchDeleteSelected}
      />
    </SettingsSection>
  )
}
