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

/**
 * Built-in model-square display vendors (negative ids).
 * Keep in sync with model/pricing_default.go defaultVendorDisplayIDs.
 */
export const BUILTIN_DISPLAY_VENDORS: ReadonlyArray<{
  id: number
  name: string
}> = [
  { id: -1001, name: '360' },
  { id: -1002, name: 'Anthropic' },
  { id: -1003, name: 'Cloudflare' },
  { id: -1004, name: 'Cohere' },
  { id: -1005, name: 'DeepSeek' },
  { id: -1006, name: 'Google' },
  { id: -1007, name: 'Jina' },
  { id: -1008, name: 'Meta' },
  { id: -1009, name: 'MiniMax' },
  { id: -1010, name: 'Mistral' },
  { id: -1011, name: 'Moonshot' },
  { id: -1012, name: 'OpenAI' },
  { id: -1013, name: 'Vidu' },
  { id: -1014, name: 'xAI' },
  { id: -1015, name: '即梦' },
  { id: -1016, name: '字节跳动' },
  { id: -1017, name: '快手' },
  { id: -1018, name: '智谱' },
  { id: -1019, name: '百度' },
  { id: -1020, name: '腾讯' },
  { id: -1021, name: '讯飞' },
  { id: -1022, name: '阿里巴巴' },
  { id: -1023, name: '零一万物' },
]
