import fs from 'node:fs/promises'
import path from 'node:path'

const LOCALES_DIR = path.resolve('src/i18n/locales')

function stableStringify(obj) {
  return JSON.stringify(obj, null, 2) + '\n'
}

const OLD_KEYS = []

const newKeys = {
  en: {
    'Vendor Limits': 'Vendor Limits',
    'Select vendors (empty for allow all)': 'Select vendors (empty for allow all)',
    'Whitelist vendors for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'Whitelist vendors for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.',
    'User models': 'User models',
    'This key catalog': 'This key catalog',
    'Guest Model Catalog': 'Guest Model Catalog',
    'Enable guest vendor whitelist': 'Enable guest vendor whitelist',
    'When enabled, anonymous /api/pricing only shows models from the selected vendors. Logged-in users are unaffected.':
      'When enabled, anonymous /api/pricing only shows models from the selected vendors. Logged-in users are unaffected.',
    'Allowed vendors for guests': 'Allowed vendors for guests',
    'Select vendors': 'Select vendors',
    'Empty whitelist with the switch on returns an empty pricing catalog.':
      'Empty whitelist with the switch on returns an empty pricing catalog.',
    'Save guest catalog': 'Save guest catalog',
    'Public catalog is on with an empty vendor whitelist: anonymous /api/pricing will return no models.':
      'Public catalog is on with an empty vendor whitelist: anonymous /api/pricing will return no models.',
  },
  zh: {
    'Vendor Limits': '厂商限制',
    'Select vendors (empty for allow all)': '选择厂商（空表示不限制）',
    'Whitelist vendors for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      '为该密钥设置厂商白名单，与模型限制取交集。作用于 /v1/models、/v1beta/models 及真实 API 调用。',
    'User models': '用户可用模型',
    'This key catalog': '本密钥目录',
    'Guest Model Catalog': '无密钥模型目录',
    'Enable guest vendor whitelist': '启用访客厂商白名单',
    'When enabled, anonymous /api/pricing only shows models from the selected vendors. Logged-in users are unaffected.':
      '开启后，匿名访问 /api/pricing 仅显示所选厂商的模型；已登录用户不受影响。',
    'Allowed vendors for guests': '访客允许的厂商',
    'Select vendors': '选择厂商',
    'Empty whitelist with the switch on returns an empty pricing catalog.':
      '开关开启且白名单为空时，定价目录将为空。',
    'Save guest catalog': '保存访客目录',
    'Public catalog is on with an empty vendor whitelist: anonymous /api/pricing will return no models.':
      '已开启访客目录但厂商白名单为空：匿名 /api/pricing 将不返回任何模型。',
  },
  'zh-TW': {
    'Vendor Limits': '廠商限制',
    'Select vendors (empty for allow all)': '選擇廠商（空表示不限制）',
    'Whitelist vendors for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      '為此金鑰設定廠商白名單，與模型限制取交集。作用於 /v1/models、/v1beta/models 及真實 API 呼叫。',
    'User models': '使用者可用模型',
    'This key catalog': '本金鑰目錄',
    'Guest Model Catalog': '無金鑰模型目錄',
    'Enable guest vendor whitelist': '啟用訪客廠商白名單',
    'When enabled, anonymous /api/pricing only shows models from the selected vendors. Logged-in users are unaffected.':
      '開啟後，匿名存取 /api/pricing 僅顯示所選廠商的模型；已登入使用者不受影響。',
    'Allowed vendors for guests': '訪客允許的廠商',
    'Select vendors': '選擇廠商',
    'Empty whitelist with the switch on returns an empty pricing catalog.':
      '開關開啟且白名單為空時，定價目錄將為空。',
    'Save guest catalog': '儲存訪客目錄',
    'Public catalog is on with an empty vendor whitelist: anonymous /api/pricing will return no models.':
      '已開啟訪客目錄但廠商白名單為空：匿名 /api/pricing 將不回傳任何模型。',
  },
  fr: {
    'Vendor Limits': 'Limites de fournisseur',
    'Select vendors (empty for allow all)':
      'Sélectionner les fournisseurs (vide = tous autorisés)',
    'Whitelist vendors for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'Liste blanche de fournisseurs pour cette clé, combinée aux limites de modèles (intersection). S’applique à /v1/models, /v1beta/models et aux appels API.',
    'User models': 'Modèles utilisateur',
    'This key catalog': 'Catalogue de cette clé',
    'Guest Model Catalog': 'Catalogue modèles invité',
    'Enable guest vendor whitelist':
      'Activer la liste blanche fournisseurs pour les invités',
    'When enabled, anonymous /api/pricing only shows models from the selected vendors. Logged-in users are unaffected.':
      'Une fois activé, /api/pricing anonyme n’affiche que les modèles des fournisseurs sélectionnés. Les utilisateurs connectés ne sont pas concernés.',
    'Allowed vendors for guests': 'Fournisseurs autorisés pour les invités',
    'Select vendors': 'Sélectionner les fournisseurs',
    'Empty whitelist with the switch on returns an empty pricing catalog.':
      'Liste blanche vide avec l’option activée : catalogue de tarifs vide.',
    'Save guest catalog': 'Enregistrer le catalogue invité',
    'Public catalog is on with an empty vendor whitelist: anonymous /api/pricing will return no models.':
      'Catalogue public activé avec une liste blanche vide : /api/pricing anonyme ne renverra aucun modèle.',
  },
  ja: {
    'Vendor Limits': 'ベンダー制限',
    'Select vendors (empty for allow all)':
      'ベンダーを選択（空なら制限なし）',
    'Whitelist vendors for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'このキーのベンダーホワイトリスト。モデル制限と積集合。/v1/models、/v1beta/models、API 呼び出しに適用。',
    'User models': 'ユーザー利用可能モデル',
    'This key catalog': 'このキーのカタログ',
    'Guest Model Catalog': 'ゲストモデルカタログ',
    'Enable guest vendor whitelist': 'ゲスト向けベンダーホワイトリストを有効化',
    'When enabled, anonymous /api/pricing only shows models from the selected vendors. Logged-in users are unaffected.':
      '有効時、匿名の /api/pricing は選択したベンダーのモデルのみ表示。ログインユーザーには影響しません。',
    'Allowed vendors for guests': 'ゲストに許可するベンダー',
    'Select vendors': 'ベンダーを選択',
    'Empty whitelist with the switch on returns an empty pricing catalog.':
      'スイッチ ON でホワイトリストが空の場合、料金カタログは空になります。',
    'Save guest catalog': 'ゲストカタログを保存',
    'Public catalog is on with an empty vendor whitelist: anonymous /api/pricing will return no models.':
      '公開カタログは ON ですがベンダーホワイトリストが空です。匿名 /api/pricing はモデルを返しません。',
  },
  ru: {
    'Vendor Limits': 'Ограничения вендоров',
    'Select vendors (empty for allow all)':
      'Выберите вендоров (пусто = без ограничений)',
    'Whitelist vendors for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'Белый список вендоров для ключа, пересечение с лимитами моделей. Действует на /v1/models, /v1beta/models и вызовы API.',
    'User models': 'Модели пользователя',
    'This key catalog': 'Каталог этого ключа',
    'Guest Model Catalog': 'Каталог моделей для гостей',
    'Enable guest vendor whitelist':
      'Включить белый список вендоров для гостей',
    'When enabled, anonymous /api/pricing only shows models from the selected vendors. Logged-in users are unaffected.':
      'При включении анонимный /api/pricing показывает только модели выбранных вендоров. Вошедшие пользователи не затрагиваются.',
    'Allowed vendors for guests': 'Разрешённые вендоры для гостей',
    'Select vendors': 'Выберите вендоров',
    'Empty whitelist with the switch on returns an empty pricing catalog.':
      'Пустой белый список при включённом переключателе даёт пустой каталог цен.',
    'Save guest catalog': 'Сохранить гостевой каталог',
    'Public catalog is on with an empty vendor whitelist: anonymous /api/pricing will return no models.':
      'Публичный каталог включён, но белый список вендоров пуст: анонимный /api/pricing не вернёт модели.',
  },
  vi: {
    'Vendor Limits': 'Giới hạn nhà cung cấp',
    'Select vendors (empty for allow all)':
      'Chọn nhà cung cấp (trống = không giới hạn)',
    'Whitelist vendors for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'Danh sách trắng nhà cung cấp cho khóa này, giao với giới hạn mô hình. Áp dụng cho /v1/models, /v1beta/models và lời gọi API.',
    'User models': 'Mô hình của người dùng',
    'This key catalog': 'Danh mục khóa này',
    'Guest Model Catalog': 'Danh mục mô hình khách',
    'Enable guest vendor whitelist':
      'Bật danh sách trắng nhà cung cấp cho khách',
    'When enabled, anonymous /api/pricing only shows models from the selected vendors. Logged-in users are unaffected.':
      'Khi bật, /api/pricing ẩn danh chỉ hiện mô hình của nhà cung cấp đã chọn. Người dùng đã đăng nhập không bị ảnh hưởng.',
    'Allowed vendors for guests': 'Nhà cung cấp cho phép với khách',
    'Select vendors': 'Chọn nhà cung cấp',
    'Empty whitelist with the switch on returns an empty pricing catalog.':
      'Bật công tắc nhưng danh sách trắng trống sẽ trả về danh mục giá trống.',
    'Save guest catalog': 'Lưu danh mục khách',
    'Public catalog is on with an empty vendor whitelist: anonymous /api/pricing will return no models.':
      'Danh mục công khai đang bật nhưng danh sách trắng nhà cung cấp trống: /api/pricing ẩn danh sẽ không trả về mô hình nào.',
  },
}

const localeFiles = {
  en: 'en.json',
  zh: 'zh.json',
  'zh-TW': 'zh-TW.json',
  fr: 'fr.json',
  ja: 'ja.json',
  ru: 'ru.json',
  vi: 'vi.json',
}

async function main() {
  for (const [locale, fileName] of Object.entries(localeFiles)) {
    const filePath = path.join(LOCALES_DIR, fileName)
    const raw = await fs.readFile(filePath, 'utf8')
    const json = JSON.parse(raw)
    const translation = json.translation ?? json
    for (const key of OLD_KEYS) {
      delete translation[key]
    }
    const additions = newKeys[locale] ?? {}
    for (const [key, value] of Object.entries(additions)) {
      translation[key] = value
    }
    const sorted = Object.fromEntries(
      Object.entries(translation).sort(([a], [b]) => a.localeCompare(b))
    )
    if (json.translation) {
      json.translation = sorted
      await fs.writeFile(filePath, stableStringify(json), 'utf8')
    } else {
      await fs.writeFile(filePath, stableStringify(sorted), 'utf8')
    }
    console.log(`updated ${fileName}`)
  }
}

main().catch((err) => {
  console.error(err)
  process.exit(1)
})
