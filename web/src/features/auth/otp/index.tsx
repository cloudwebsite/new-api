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
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { denyUnauthenticatedConsoleAccess } from '@/lib/site-entry'

import { AuthLayout } from '../auth-layout'
import { OtpForm } from './components/otp-form'

export function Otp() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  return (
    <AuthLayout>
      <div className='w-full space-y-8'>
        <div className='space-y-3'>
          <h2 className='text-center text-2xl font-semibold tracking-tight sm:text-left'>
            {t('Security verification')}
          </h2>
          <p className='text-muted-foreground text-left text-sm sm:text-base'>
            {t('Verify your identity to finish signing in.')}
          </p>
          <p className='text-muted-foreground text-left text-sm sm:text-base'>
            {t('Session expired?')}{' '}
            <button
              type='button'
              className='hover:text-primary font-medium underline underline-offset-4'
              onClick={() => {
                denyUnauthenticatedConsoleAccess(() => {
                  void navigate({ to: '/sign-in', replace: true })
                })
              }}
            >
              {t('Re-login')}
            </button>
            .
          </p>
        </div>

        <OtpForm />
      </div>
    </AuthLayout>
  )
}
