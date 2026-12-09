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

import { CopyButton } from '@/components/copy-button'
import { Dialog } from '@/components/dialog'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'

type ApiKeysCreatedDialogProps = {
  keys: string[]
  onClose: () => void
}

export function ApiKeysCreatedDialog(props: ApiKeysCreatedDialogProps) {
  const { t } = useTranslation()
  const value = props.keys.join('\n')

  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) props.onClose()
      }}
      title={t('API keys created')}
      description={t(
        'Copy these keys now. They will not be shown in full again.'
      )}
      contentClassName='sm:max-w-lg'
      contentHeight='auto'
      footer={
        <div className='flex w-full flex-wrap items-center justify-end gap-2'>
          <CopyButton
            value={value}
            variant='outline'
            size='default'
            className='gap-2 px-3'
            tooltip={t('Copy all keys')}
            aria-label={t('Copy all keys')}
          >
            {t('Copy all')}
          </CopyButton>
          <Button onClick={props.onClose}>{t('Close')}</Button>
        </div>
      }
    >
      <Textarea
        value={value}
        readOnly
        rows={Math.min(Math.max(props.keys.length, 3), 12)}
        className='font-mono text-xs'
        aria-label={t('Created API keys')}
      />
    </Dialog>
  )
}
