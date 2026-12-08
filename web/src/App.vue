<script setup lang="ts">
import { useRoute } from 'vue-router'
import AppHeader from './components/AppHeader.vue'
import AppFooter from './components/AppFooter.vue'
import AssistantWidget from './components/AssistantWidget.vue'

const route = useRoute()
</script>

<template>
  <div class="app-shell">
    <AppHeader v-if="route.meta.layout !== 'admin'" />
    <main class="app-main">
      <RouterView />
    </main>
    <AppFooter v-if="route.meta.layout !== 'admin'" />
    <AssistantWidget v-if="route.meta.layout !== 'admin'" />
  </div>
</template>

<style scoped>
.app-shell {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.app-main {
  flex: 1;
}
</style>