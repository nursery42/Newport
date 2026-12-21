<template>
  <div class="orb-site">
    <header class="orb-wrap orb-top">
      <BrandLink />
      <PortalTools />
    </header>
    <main class="orb-wrap orb-auth-body">
      <div class="orb-poster" aria-hidden="true">
        <p class="orb-eyebrow"><span></span>API RELAY</p>
        <OrbitPrint />
        <p>{{ app.siteName }}</p>
      </div>
      <section class="orb-auth-form">
        <slot />
        <div v-if="$slots.footer" class="orb-auth-footer"><slot name="footer" /></div>
      </section>
    </main>
  </div>
</template>
<script setup lang="ts">
import { useAppStore } from '@/stores'
import BrandLink from '@/orbital/BrandLink.vue'
import OrbitPrint from '@/orbital/OrbitPrint.vue'
import PortalTools from '@/orbital/PortalTools.vue'
import '@/orbital/portal.css'
const app = useAppStore()
</script>
