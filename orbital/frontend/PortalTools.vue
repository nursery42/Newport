<template>
  <div class="orb-tools">
    <LocaleSwitcher />
    <button type="button" :aria-label="t(dark ? 'home.switchToLight' : 'home.switchToDark')" @click="toggle">
      <Icon :name="dark ? 'sun' : 'moon'" size="md" />
    </button>
  </div>
</template>
<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
const { t } = useI18n()
const dark = ref(document.documentElement.classList.contains('dark'))
function toggle() {
  dark.value = document.documentElement.classList.toggle('dark')
  localStorage.setItem('theme', dark.value ? 'dark' : 'light')
}
</script>
