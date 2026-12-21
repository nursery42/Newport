<template>
  <router-link to="/home" class="orb-brand">
    <img v-if="logo" :src="logo" alt="" />
    <OrbitMark v-else />
    <span>{{ app.siteName || 'Orbital' }}</span>
  </router-link>
</template>
<script setup lang="ts">
import OrbitMark from './OrbitMark.vue'
import { computed } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
const app = useAppStore()
const logo = computed(() => sanitizeUrl(app.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
</script>
