<template>
  <HomeView v-if="settings?.home_content?.trim() || settings?.compact_home_enabled" />
  <div v-else class="orb-site orb-home">
    <header class="orb-wrap orb-top">
      <BrandLink />
      <nav>
        <a href="#connect">{{ zh ? '快速接入' : 'Quick setup' }}</a>
        <router-link v-if="!app.backendModeEnabled" to="/key-usage">{{ zh ? '用量查询' : 'Check usage' }}</router-link>
        <a v-if="docs" :href="docs" target="_blank" rel="noopener noreferrer">{{ t('home.viewDocs') }} ↗</a>
        <router-link v-if="plaza" to="/model-plaza">{{ t('nav.modelPlaza') }}</router-link>
      </nav>
      <div class="orb-actions">
        <PortalTools />
        <router-link class="orb-account" :to="account">
          {{ auth.isAuthenticated ? t('home.dashboard') : t('home.login') }}
          <svg width="16" height="16" viewBox="0 0 16 16" fill="none" aria-hidden="true">
            <path d="M3.5 12.5 12 4M4 4h8v8" stroke="currentColor" stroke-width="1.6"/>
          </svg>
        </router-link>
      </div>
    </header>

    <main class="orb-wrap">
      <section class="orb-hero">
        <Horizon />
        <div class="orb-intro">
          <p class="orb-kicker"><span></span>{{ customSubtitle || 'ORBITAL API' }}</p>
          <h1>{{ zh ? 'AI 编程中转站' : 'API relay for coding' }}</h1>
          <div class="orb-ctas">
            <router-link class="orb-button" :to="start">
              {{ auth.isAuthenticated ? (zh ? '管理密钥' : 'Manage keys') : canRegister ? (zh ? '创建账户' : 'Sign up') : (zh ? '登录控制台' : 'Sign in') }}
              <svg width="18" height="18" viewBox="0 0 20 20" fill="none" aria-hidden="true">
                <path d="M2 10h15m-6-6 6 6-6 6" stroke="currentColor" stroke-width="1.7" />
              </svg>
            </router-link>
            <router-link v-if="!app.backendModeEnabled" to="/shop" class="orb-secondary">{{ zh ? '账号商城' : 'Account store' }}</router-link>
          </div>
        </div>
      </section>

      <section id="connect" class="orb-connect">
        <div class="orb-connect-title">
          <p class="orb-eyebrow">QUICK START</p>
          <h2>{{ zh ? '快速接入' : 'Set your base URL' }}</h2>
        </div>
        <div class="orb-config">
          <div class="orb-clients" role="group" :aria-label="zh ? '客户端' : 'Client'">
            <button v-for="item in clients" :key="item.key" type="button" :aria-pressed="item.key === client" @click="client = item.key">
              {{ item.name }}
            </button>
          </div>
          <div class="orb-endpoint">
            <code>{{ endpoint }}</code>
            <button type="button" @click="copyToClipboard(endpoint)">
              <Icon :name="copied ? 'check' : 'clipboard'" size="sm" />
              {{ copied ? (zh ? '已复制' : 'Copied') : (zh ? '复制' : 'Copy') }}
            </button>
          </div>
          <p class="orb-note">{{ hint }} <router-link :to="auth.isAuthenticated ? '/keys' : '/login?redirect=/keys'">{{ zh ? '获取 API 密钥' : 'Get an API key' }} ↗</router-link></p>
        </div>
      </section>
    </main>
    <footer class="orb-wrap orb-foot">
      <span>© {{ new Date().getFullYear() }} {{ app.siteName }}</span>
      <router-link v-if="!app.backendModeEnabled" to="/key-usage">{{ zh ? '用量查询' : 'Check usage' }}</router-link>
      <a v-if="docs" :href="docs" target="_blank" rel="noopener noreferrer">{{ t('home.viewDocs') }}</a>
      <router-link v-if="plaza" to="/model-plaza">{{ t('nav.modelPlaza') }}</router-link>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import { useClipboard } from '@/composables/useClipboard'
import { sanitizeUrl } from '@/utils/url'
import Icon from '@/components/icons/Icon.vue'
import Horizon from './Horizon.vue'
import BrandLink from './BrandLink.vue'
import PortalTools from './PortalTools.vue'
import { clientEndpoint } from './endpoint'
import './portal.css'

const HomeView = defineAsyncComponent(() => import('@/views/HomeView.vue'))
const { t, locale } = useI18n()
const zh = computed(() => locale.value.startsWith('zh'))
const app = useAppStore()
const auth = useAuthStore()
const settings = computed(() => app.cachedPublicSettings)
const customSubtitle = computed(() => {
  const text = settings.value?.site_subtitle?.trim()
  return text && text !== 'API 中转服务' ? text : ''
})
const docs = computed(() => sanitizeUrl(settings.value?.doc_url || app.docUrl || ''))
const plaza = computed(() => settings.value?.model_plaza_enabled && (auth.isAuthenticated || !settings.value.model_plaza_require_auth))
const canRegister = computed(() => settings.value?.registration_enabled && !app.backendModeEnabled)
const account = computed(() => !auth.isAuthenticated ? '/login' : auth.isAdmin ? '/admin/dashboard' : '/dashboard')
const start = computed(() => auth.isAuthenticated ? '/keys' : canRegister.value ? '/register' : '/login')
const clients = [
  { key: 'codex', name: 'Codex' },
  { key: 'claude', name: 'Claude Code' },
  { key: 'openai', name: 'OpenAI SDK' },
] as const
const client = ref<typeof clients[number]['key']>('codex')
const { copied, copyToClipboard } = useClipboard()
const endpoint = computed(() => clientEndpoint(settings.value?.api_base_url?.trim() || window.location.origin, client.value))
watch(endpoint, () => { copied.value = false })
const hint = computed(() => ({
  codex: zh.value ? '填入 Codex 自定义提供商的 base_url。' : 'Set base_url for your custom Codex provider.',
  claude: zh.value ? '将 ANTHROPIC_BASE_URL 设为上方地址。' : 'Set ANTHROPIC_BASE_URL to this address.',
  openai: zh.value ? '将 OPENAI_BASE_URL 设为上方地址。' : 'Set OPENAI_BASE_URL to this address.',
})[client.value])
</script>
