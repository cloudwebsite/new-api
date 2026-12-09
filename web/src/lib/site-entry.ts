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
import { readCachedStatus } from '@/lib/status-query'
import { showSoftNotFound } from '@/stores/soft-not-found-store'

declare global {
  interface Window {
    __NEW_API_LOGIN_PAGE__?: boolean
  }
}

export function isHomePageEnabled(
  status?: Record<string, unknown> | null
): boolean {
  const source =
    status ?? (readCachedStatus() as Record<string, unknown> | null)
  if (source && typeof source.home_page_enabled === 'boolean') {
    return source.home_page_enabled
  }
  return true
}

export function isLoginPathCustomized(
  status?: Record<string, unknown> | null
): boolean {
  const source =
    status ?? (readCachedStatus() as Record<string, unknown> | null)
  return source?.login_path_customized === true
}

/** True when the current full-page HTML was marked as the hidden login page. */
export function isMarkedLoginPage(): boolean {
  return typeof window !== 'undefined' && window.__NEW_API_LOGIN_PAGE__ === true
}

/**
 * Destination for brand / footer "home" links.
 * Custom login paths are never returned here.
 */
export function resolveHomeHref(options: {
  isAuthenticated: boolean
  homePageEnabled?: boolean
  loginPathCustomized?: boolean
}): string | null {
  const homeEnabled = options.homePageEnabled ?? isHomePageEnabled()
  if (options.isAuthenticated) {
    return homeEnabled ? '/' : '/dashboard'
  }
  if (homeEnabled) {
    return '/'
  }
  if (options.loginPathCustomized ?? isLoginPathCustomized()) {
    return null
  }
  return '/sign-in'
}

export function shouldUseDefaultSignInRedirect(
  status?: Record<string, unknown> | null
): boolean {
  return !isLoginPathCustomized(status)
}

/**
 * Unauthenticated console access: keep /sign-in when it is still public;
 * otherwise stay on the current URL and show 404.
 */
export function denyUnauthenticatedConsoleAccess(
  navigateToSignIn: () => void
): void {
  if (shouldUseDefaultSignInRedirect()) {
    navigateToSignIn()
    return
  }
  showSoftNotFound()
}

/**
 * Route beforeLoad helper: send visitors to /sign-in when it is public,
 * otherwise keep the current URL and raise the shared not-found page.
 */
export function unauthenticatedRouteAction(
  redirectTo: string
): { kind: 'redirect'; to: '/sign-in'; search: { redirect: string } } | { kind: 'notFound' } {
  if (shouldUseDefaultSignInRedirect()) {
    return {
      kind: 'redirect',
      to: '/sign-in',
      search: { redirect: redirectTo },
    }
  }
  return { kind: 'notFound' }
}
