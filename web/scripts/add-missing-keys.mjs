import fs from 'node:fs/promises'
import path from 'node:path'

const LOCALES_DIR = path.resolve('src/i18n/locales')

function stableStringify(obj) {
  return JSON.stringify(obj, null, 2) + '\n'
}

const newKeys = {
  en: {
    'Channel group limits': 'Channel group limits',
    'Select channel groups (empty for allow all)':
      'Select channel groups (empty for allow all)',
    'Whitelist channel groups for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'Whitelist channel groups for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.',
    'API keys created': 'API keys created',
    'Copy these keys now. They will not be shown in full again.':
      'Copy these keys now. They will not be shown in full again.',
    'Copy all keys': 'Copy all keys',
    'Copy all': 'Copy all',
    'Created API keys': 'Created API keys',
    'Enable guest channel group whitelist':
      'Enable guest channel group whitelist',
    'When enabled, anonymous /api/pricing only shows models from the selected channel groups. Logged-in users are unaffected.':
      'When enabled, anonymous /api/pricing only shows models from the selected channel groups. Logged-in users are unaffected.',
    'Allowed channel groups for guests': 'Allowed channel groups for guests',
    'Select channel groups': 'Select channel groups',
    'Public catalog is on with an empty channel group whitelist: anonymous /api/pricing will return no models.':
      'Public catalog is on with an empty channel group whitelist: anonymous /api/pricing will return no models.',
  },
  zh: {
    'Channel group limits': '渠道分组限制',
    'Select channel groups (empty for allow all)':
      '选择渠道分组（空表示不限制）',
    'Whitelist channel groups for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      '为该密钥设置渠道分组白名单，与模型限制取交集。作用于 /v1/models、/v1beta/models 及真实 API 调用。',
    'API keys created': 'API 密钥已创建',
    'Copy these keys now. They will not be shown in full again.':
      '请立即复制这些密钥，之后将无法再次完整查看。',
    'Copy all keys': '复制全部密钥',
    'Copy all': '复制全部',
    'Created API keys': '已创建的 API 密钥',
    'Enable guest channel group whitelist': '启用访客渠道分组白名单',
    'When enabled, anonymous /api/pricing only shows models from the selected channel groups. Logged-in users are unaffected.':
      '开启后，匿名访问 /api/pricing 仅显示所选渠道分组的模型；已登录用户不受影响。',
    'Allowed channel groups for guests': '访客允许的渠道分组',
    'Select channel groups': '选择渠道分组',
    'Public catalog is on with an empty channel group whitelist: anonymous /api/pricing will return no models.':
      '已开启访客目录但渠道分组白名单为空：匿名 /api/pricing 将不返回任何模型。',
  },
  'zh-TW': {
    'Channel group limits': '渠道分組限制',
    'Select channel groups (empty for allow all)':
      '選擇渠道分組（空表示不限制）',
    'Whitelist channel groups for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      '為該金鑰設定渠道分組白名單，與模型限制取交集。作用於 /v1/models、/v1beta/models 及真實 API 呼叫。',
    'API keys created': 'API 金鑰已建立',
    'Copy these keys now. They will not be shown in full again.':
      '請立即複製這些金鑰，之後將無法再次完整檢視。',
    'Copy all keys': '複製全部金鑰',
    'Copy all': '複製全部',
    'Created API keys': '已建立的 API 金鑰',
    'Enable guest channel group whitelist': '啟用訪客渠道分組白名單',
    'When enabled, anonymous /api/pricing only shows models from the selected channel groups. Logged-in users are unaffected.':
      '開啟後，匿名存取 /api/pricing 僅顯示所選渠道分組的模型；已登入使用者不受影響。',
    'Allowed channel groups for guests': '訪客允許的渠道分組',
    'Select channel groups': '選擇渠道分組',
    'Public catalog is on with an empty channel group whitelist: anonymous /api/pricing will return no models.':
      '已開啟訪客目錄但渠道分組白名單為空：匿名 /api/pricing 將不回傳任何模型。',
  },
  fr: {
    'Channel group limits': 'Limites de groupes de canaux',
    'Select channel groups (empty for allow all)':
      'Sélectionnez des groupes de canaux (vide = tous autorisés)',
    'Whitelist channel groups for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'Liste blanche de groupes de canaux pour cette clé. Intersection avec les limites de modèles. S’applique à /v1/models, /v1beta/models et aux appels API.',
    'API keys created': 'Clés API créées',
    'Copy these keys now. They will not be shown in full again.':
      'Copiez ces clés maintenant. Elles ne seront plus affichées en entier.',
    'Copy all keys': 'Copier toutes les clés',
    'Copy all': 'Tout copier',
    'Created API keys': 'Clés API créées',
    'Enable guest channel group whitelist':
      'Activer la liste blanche de groupes pour les invités',
    'When enabled, anonymous /api/pricing only shows models from the selected channel groups. Logged-in users are unaffected.':
      'Une fois activé, /api/pricing anonyme n’affiche que les modèles des groupes sélectionnés. Les utilisateurs connectés ne sont pas concernés.',
    'Allowed channel groups for guests':
      'Groupes de canaux autorisés pour les invités',
    'Select channel groups': 'Sélectionner des groupes de canaux',
    'Public catalog is on with an empty channel group whitelist: anonymous /api/pricing will return no models.':
      'Catalogue public activé avec une liste blanche de groupes vide : /api/pricing anonyme ne renverra aucun modèle.',
  },
  ja: {
    'Channel group limits': 'チャネルグループ制限',
    'Select channel groups (empty for allow all)':
      'チャネルグループを選択（空＝制限なし）',
    'Whitelist channel groups for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'このキーのチャネルグループ許可リスト。モデル制限との積集合。/v1/models、/v1beta/models、API 呼び出しに適用。',
    'API keys created': 'API キーを作成しました',
    'Copy these keys now. They will not be shown in full again.':
      '今すぐキーをコピーしてください。以降は完全な表示はできません。',
    'Copy all keys': 'すべてのキーをコピー',
    'Copy all': 'すべてコピー',
    'Created API keys': '作成された API キー',
    'Enable guest channel group whitelist':
      'ゲストのチャネルグループ許可リストを有効化',
    'When enabled, anonymous /api/pricing only shows models from the selected channel groups. Logged-in users are unaffected.':
      '有効にすると、匿名の /api/pricing は選択したチャネルグループのモデルのみ表示します。ログインユーザーには影響しません。',
    'Allowed channel groups for guests': 'ゲストに許可するチャネルグループ',
    'Select channel groups': 'チャネルグループを選択',
    'Public catalog is on with an empty channel group whitelist: anonymous /api/pricing will return no models.':
      '公開カタログがオンでチャネルグループ許可リストが空です。匿名の /api/pricing はモデルを返しません。',
  },
  ru: {
    'Channel group limits': 'Ограничения групп каналов',
    'Select channel groups (empty for allow all)':
      'Выберите группы каналов (пусто = без ограничений)',
    'Whitelist channel groups for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'Белый список групп каналов для этого ключа. Пересечение с лимитами моделей. Действует на /v1/models, /v1beta/models и API-вызовы.',
    'API keys created': 'API-ключи созданы',
    'Copy these keys now. They will not be shown in full again.':
      'Скопируйте ключи сейчас. Полный текст больше не будет показан.',
    'Copy all keys': 'Скопировать все ключи',
    'Copy all': 'Скопировать все',
    'Created API keys': 'Созданные API-ключи',
    'Enable guest channel group whitelist':
      'Включить белый список групп для гостей',
    'When enabled, anonymous /api/pricing only shows models from the selected channel groups. Logged-in users are unaffected.':
      'При включении анонимный /api/pricing показывает только модели выбранных групп. Вошедшие пользователи не затрагиваются.',
    'Allowed channel groups for guests': 'Разрешённые группы каналов для гостей',
    'Select channel groups': 'Выберите группы каналов',
    'Public catalog is on with an empty channel group whitelist: anonymous /api/pricing will return no models.':
      'Публичный каталог включён, но белый список групп пуст: анонимный /api/pricing не вернёт модели.',
  },
  vi: {
    'Channel group limits': 'Giới hạn nhóm kênh',
    'Select channel groups (empty for allow all)':
      'Chọn nhóm kênh (trống = không giới hạn)',
    'Whitelist channel groups for this key. Combined with model limits as an intersection. Applies to /v1/models, /v1beta/models, and API calls.':
      'Danh sách trắng nhóm kênh cho khóa này. Giao với giới hạn mô hình. Áp dụng cho /v1/models, /v1beta/models và lời gọi API.',
    'API keys created': 'Đã tạo khóa API',
    'Copy these keys now. They will not be shown in full again.':
      'Hãy sao chép các khóa ngay. Chúng sẽ không được hiển thị đầy đủ nữa.',
    'Copy all keys': 'Sao chép tất cả khóa',
    'Copy all': 'Sao chép tất cả',
    'Created API keys': 'Khóa API đã tạo',
    'Enable guest channel group whitelist':
      'Bật danh sách trắng nhóm kênh cho khách',
    'When enabled, anonymous /api/pricing only shows models from the selected channel groups. Logged-in users are unaffected.':
      'Khi bật, /api/pricing ẩn danh chỉ hiện mô hình thuộc nhóm kênh đã chọn. Người dùng đã đăng nhập không bị ảnh hưởng.',
    'Allowed channel groups for guests': 'Nhóm kênh cho phép với khách',
    'Select channel groups': 'Chọn nhóm kênh',
    'Public catalog is on with an empty channel group whitelist: anonymous /api/pricing will return no models.':
      'Đã bật danh mục công khai nhưng danh sách trắng nhóm kênh trống: /api/pricing ẩn danh sẽ không trả về mô hình.',
  },
}

async function main() {
  let totalAdded = 0

  for (const [locale, trans] of Object.entries(newKeys)) {
    const filePath = path.join(LOCALES_DIR, `${locale}.json`)
    const json = JSON.parse(await fs.readFile(filePath, 'utf8'))

    let count = 0
    for (const [key, value] of Object.entries(trans)) {
      if (!Object.prototype.hasOwnProperty.call(json.translation, key)) {
        json.translation[key] = value
        count++
      } else if (json.translation[key] !== value) {
        json.translation[key] = value
        count++
      }
    }

    if (count > 0) {
      json.translation = Object.fromEntries(
        Object.entries(json.translation).sort(([a], [b]) => a.localeCompare(b))
      )
      await fs.writeFile(filePath, stableStringify(json), 'utf8')
    }

    console.log(`${locale}: ${count} translations applied`)
    totalAdded += count
  }

  console.log(`\nTotal: ${totalAdded} translations applied`)
}

main().catch((err) => {
  console.error(err)
  process.exitCode = 1
})
