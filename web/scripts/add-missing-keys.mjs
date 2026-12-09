import fs from 'node:fs/promises'
import path from 'node:path'

const LOCALES_DIR = path.resolve('src/i18n/locales')

function stableStringify(obj) {
  return JSON.stringify(obj, null, 2) + '\n'
}

const NEW_KEY =
  'Replace model and vendor keywords in user-facing lists, responses, and usage logs to support differentiated billing and make public price comparison harder. Channel storage keeps the real names.'

const OLD_KEYS = [
  'Replace non-domestic model and vendor keywords in user-facing lists, responses, and usage logs. Channel storage keeps the real names.',
  'Replace model and vendor keywords in user-facing lists, responses, and usage logs to support differentiated billing and discourage public price comparison. Channel storage keeps the real names.',
]

const newKeys = {
  en: {
    [NEW_KEY]: NEW_KEY,
  },
  zh: {
    [NEW_KEY]:
      '在面向用户的列表、响应和使用日志中替换模型与厂商关键词，便于按模型差异化计费并降低用户按公开价比价。渠道仍保存真名。',
  },
  'zh-TW': {
    [NEW_KEY]:
      '在面向使用者的列表、回應與使用紀錄中替換模型與廠商關鍵字，便於依模型差異化計費並降低使用者按公開價比價。渠道仍保存真名。',
  },
  fr: {
    [NEW_KEY]:
      'Remplace les mots-clés de modèles et de fournisseurs dans les listes, réponses et journaux visibles par les utilisateurs, pour permettre une facturation différenciée et rendre la comparaison avec les prix publics plus difficile. Les canaux conservent les vrais noms.',
  },
  ja: {
    [NEW_KEY]:
      'ユーザー向けの一覧・応答・利用ログでモデルとベンダーのキーワードを置換し、モデル別の差別料金を支え、公開価格との比較を難しくします。チャネルには本名を保持します。',
  },
  ru: {
    [NEW_KEY]:
      'Заменяет ключевые слова моделей и поставщиков в списках, ответах и журналах для пользователей, чтобы поддерживать дифференцированную тарификацию и затруднять сравнение с публичными ценами. Каналы хранят настоящие имена.',
  },
  vi: {
    [NEW_KEY]:
      'Thay thế từ khóa mô hình và nhà cung cấp trong danh sách, phản hồi và nhật ký người dùng để hỗ trợ tính phí khác nhau theo mô hình và làm khó việc so sánh với giá công khai. Kênh vẫn lưu tên thật.',
  },
}

async function main() {
  let totalApplied = 0
  let totalRemoved = 0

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

    let removed = 0
    for (const oldKey of OLD_KEYS) {
      if (Object.prototype.hasOwnProperty.call(json.translation, oldKey)) {
        delete json.translation[oldKey]
        removed++
      }
    }

    if (count > 0 || removed > 0) {
      json.translation = Object.fromEntries(
        Object.entries(json.translation).sort(([a], [b]) => a.localeCompare(b))
      )
      await fs.writeFile(filePath, stableStringify(json), 'utf8')
    }

    console.log(`${locale}: ${count} applied, ${removed} removed`)
    totalApplied += count
    totalRemoved += removed
  }

  console.log(`\nTotal: ${totalApplied} applied, ${totalRemoved} removed`)
}

main().catch((err) => {
  console.error(err)
  process.exitCode = 1
})
