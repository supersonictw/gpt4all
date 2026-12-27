// Lightweight i18n: locale dictionaries + a reactive composable.
// Locales: en (English), zh-TW (Traditional Chinese).
import { ref } from 'vue'

export type Locale = 'en' | 'zh-TW'

const STORAGE_KEY = 'gpt4all-wails-locale'

const messages: Record<Locale, Record<string, string>> = {
  en: {
    'app.title': 'GPT4All Wails',
    'tabs.chat': 'chat',
    'tabs.models': 'models',
    'tabs.docs': 'docs',
    'tabs.server': 'server',
    'tabs.settings': 'settings',
    'theme.light': 'Light',
    'theme.dark': 'Dark',
    'theme.system': 'System',
    'chat.newChat': '+ New chat',
    'chat.noChats': 'No chats yet',
    'chat.send': 'Send',
    'chat.generating': '…',
    'chat.placeholder': 'Type a message…',
    'chat.empty': 'Select a chat and send a message to start.',
    'chat.loadModel': 'Load model',
    'chat.modelLoaded': 'model loaded',
    'chat.noModel': 'no model loaded',
    'chat.loading': 'loading...',
    'chat.loadFailed': 'load failed',
    'chat.localDocs': 'LocalDocs:',
    'chat.none': 'None',
    'chat.citeHint': 'Answers will cite indexed documents',
    'chat.tools': 'Tools',
    'chat.sources': 'Sources:',
    'chat.modelPathPlaceholder': '/path/to/model.gguf',
    'models.installed': 'Installed models',
    'models.noInstalled': 'No models installed. Download one from the catalog below.',
    'models.catalog': 'Model catalog',
    'models.refresh': 'Refresh catalog',
    'models.download': 'Download',
    'models.use': 'Use',
    'models.delete': 'Delete',
    'models.loading': 'loading...',
    'models.count': 'models',
    'models.failed': 'failed',
    'docs.collections': 'Collections',
    'docs.newCollection': 'New collection',
    'docs.noCollections': 'No collections yet',
    'docs.addDocument': 'Add document',
    'docs.docPlaceholder': '/path/to/document.(txt|md|docx|pdf)',
    'docs.loadEmbedding': 'Load embedding model',
    'docs.embedLoaded': 'embedding model loaded',
    'docs.noEmbed': 'no embedding model loaded',
    'docs.embedPlaceholder': '/path/to/embedding-model.gguf',
    'docs.documents': 'Documents',
    'docs.noDocuments': 'No documents indexed yet.',
    'docs.selectCollection': 'Select a collection.',
    'docs.indexing': 'Indexing',
    'docs.chunks': 'chunks',
    'server.title': 'OpenAI-compatible server',
    'server.port': 'Port',
    'server.start': 'Start server',
    'server.stop': 'Stop server',
    'server.refresh': 'Refresh',
    'server.endpoints': 'Endpoints (binds to 127.0.0.1 only)',
    'server.hint': 'The server uses the chat model currently loaded in the Chat view. Load a model there first.',
    'server.stopped': 'stopped',
    'settings.title': 'Settings',
    'settings.chatModel': 'Chat model path',
    'settings.embeddingModel': 'Embedding model path',
    'settings.serverPort': 'Server port',
    'settings.maxTokens': 'Max tokens per reply',
    'settings.save': 'Save settings',
    'settings.saved': 'Settings saved',
    'settings.language': 'Language',
    'settings.theme': 'Theme',
    'settings.hint': 'Settings are stored locally in the app database.',
    'common.error': 'Error',
  },
  'zh-TW': {
    'app.title': 'GPT4All Wails',
    'tabs.chat': '聊天',
    'tabs.models': '模型',
    'tabs.docs': '文件',
    'tabs.server': '伺服器',
    'tabs.settings': '設定',
    'theme.light': '淺色',
    'theme.dark': '深色',
    'theme.system': '系統',
    'chat.newChat': '＋ 新增聊天',
    'chat.noChats': '尚無聊天',
    'chat.send': '傳送',
    'chat.generating': '…',
    'chat.placeholder': '輸入訊息…',
    'chat.empty': '選擇一個聊天並傳送訊息開始對話。',
    'chat.loadModel': '載入模型',
    'chat.modelLoaded': '模型已載入',
    'chat.noModel': '尚未載入模型',
    'chat.loading': '載入中…',
    'chat.loadFailed': '載入失敗',
    'chat.localDocs': '本地文件：',
    'chat.none': '無',
    'chat.citeHint': '回答將引用已索引的文件',
    'chat.tools': '工具',
    'chat.sources': '來源：',
    'chat.modelPathPlaceholder': '/path/to/model.gguf（模型路徑）',
    'models.installed': '已安裝模型',
    'models.noInstalled': '尚未安裝模型，請從下方目录下載。',
    'models.catalog': '模型目录',
    'models.refresh': '重新整理目录',
    'models.download': '下載',
    'models.use': '使用',
    'models.delete': '刪除',
    'models.loading': '載入中…',
    'models.count': '個模型',
    'models.failed': '失敗',
    'docs.collections': '集合',
    'docs.newCollection': '新增集合',
    'docs.noCollections': '尚無集合',
    'docs.addDocument': '新增文件',
    'docs.docPlaceholder': '/path/to/document.(txt|md|docx|pdf)（文件路徑）',
    'docs.loadEmbedding': '載入 embedding 模型',
    'docs.embedLoaded': 'embedding 模型已載入',
    'docs.noEmbed': '尚未載入 embedding 模型',
    'docs.embedPlaceholder': '/path/to/embedding-model.gguf（embedding 模型路徑）',
    'docs.documents': '文件',
    'docs.noDocuments': '尚無已索引的文件。',
    'docs.selectCollection': '請選擇集合。',
    'docs.indexing': '索引中',
    'docs.chunks': '區塊',
    'server.title': 'OpenAI 相容伺服器',
    'server.port': '埠',
    'server.start': '啟動伺服器',
    'server.stop': '停止伺服器',
    'server.refresh': '重新整理',
    'server.endpoints': '端點（僅監聽 127.0.0.1）',
    'server.hint': '伺服器使用「聊天」視圖目前載入的模型，請先在那裡載入模型。',
    'server.stopped': '已停止',
    'settings.title': '設定',
    'settings.chatModel': '聊天模型路徑',
    'settings.embeddingModel': 'Embedding 模型路徑',
    'settings.serverPort': '伺服器埠',
    'settings.maxTokens': '每則回覆最大 token 數',
    'settings.save': '儲存設定',
    'settings.saved': '設定已儲存',
    'settings.language': '語言',
    'settings.theme': '主題',
    'settings.hint': '設定儲存於本機應用程式資料庫。',
    'common.error': '錯誤',
  },
}

const locale = ref<Locale>('en')

export function initI18n(): void {
  const stored = localStorage.getItem(STORAGE_KEY)
  if (stored === 'en' || stored === 'zh-TW') {
    locale.value = stored
  } else if (navigator.language.toLowerCase().startsWith('zh')) {
    locale.value = 'zh-TW'
  }
}

export function useI18n() {
  function setLocale(l: Locale): void {
    locale.value = l
    localStorage.setItem(STORAGE_KEY, l)
  }

  function t(key: string): string {
    return messages[locale.value][key] ?? messages.en[key] ?? key
  }

  return { locale, setLocale, t }
}
