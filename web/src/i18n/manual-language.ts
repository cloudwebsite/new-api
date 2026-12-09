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
import i18n from 'i18next'

import { normalizeInterfaceLanguage } from './languages'

/** Written only by the language switcher and profile language card. */
export const MANUAL_LANGUAGE_FLAG_KEY = 'newapi:i18n:manual'

export function hasManualLanguageChoice(): boolean {
  if (typeof window === 'undefined') return false
  try {
    return localStorage.getItem(MANUAL_LANGUAGE_FLAG_KEY) === '1'
  } catch {
    return false
  }
}

export function markManualLanguageChoice(): void {
  if (typeof window === 'undefined') return
  try {
    localStorage.setItem(MANUAL_LANGUAGE_FLAG_KEY, '1')
  } catch {
    // Ignore quota / private-mode failures; the in-session language still changes.
  }
}

export function applyDocumentLanguage(language: string): void {
  if (typeof document === 'undefined') return
  document.documentElement.lang = language || 'en'
}

/**
 * Apply a previously saved account language. Marks the choice as manual so
 * browser auto-detection cannot override it on the next load.
 */
export async function applySavedInterfaceLanguage(
  language: string | undefined
): Promise<void> {
  if (!language) return
  const normalized = normalizeInterfaceLanguage(language)
  markManualLanguageChoice()
  if (normalized !== i18n.language) {
    await i18n.changeLanguage(normalized)
  }
}
