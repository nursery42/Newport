<template>
  <BaseDialog :show="true" :title="t('home.quickSetup')" @close="$emit('close')">
    <div class="space-y-4">
      <div class="flex flex-wrap gap-2">
        <button v-for="item in clients" :key="item.id" type="button"
          class="btn btn-sm" :class="client === item.id ? 'btn-primary' : 'btn-secondary'"
          :aria-pressed="client === item.id" @click="client = item.id">
          {{ item.name }}
        </button>
      </div>
      <p class="font-mono text-sm">{{ clients.find(item => item.id === client)?.setting }}</p>
      <div class="flex items-center gap-2">
        <input class="input min-w-0 flex-1 font-mono" readonly :value="endpoint" aria-label="Base URL" />
        <button class="btn btn-primary" type="button" @click="copyToClipboard(endpoint)">
          {{ copied ? t('common.copiedToClipboard') : t('common.copy') }}
        </button>
      </div>
      <router-link class="text-sm text-primary-600 dark:text-primary-400" to="/keys">{{ t('nav.apiKeys') }} →</router-link>
    </div>
  </BaseDialog>
</template>
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores'
import { useClipboard } from '@/composables/useClipboard'
import { clientEndpoint } from './endpoint'

defineEmits<{ close: [] }>()
const { t } = useI18n()
const app = useAppStore()
const clients = [
  { id: 'codex', name: 'Codex', setting: 'base_url' },
  { id: 'claude', name: 'Claude Code', setting: 'ANTHROPIC_BASE_URL' },
  { id: 'openai', name: 'OpenAI SDK', setting: 'OPENAI_BASE_URL' },
] as const
const client = ref<typeof clients[number]['id']>('codex')
const endpoint = computed(() => clientEndpoint(app.cachedPublicSettings?.api_base_url?.trim() || window.location.origin, client.value))
const { copied, copyToClipboard } = useClipboard()
watch(endpoint, () => { copied.value = false })
</script>
