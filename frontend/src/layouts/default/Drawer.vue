<template>
  <v-navigation-drawer
    v-model="showDrawer"
    app
    :temporary="isMobile"
    :rail="isRail"
    :permanent="!isMobile"
    :rail-width="92"
    :width="296"
    class="app-drawer"
    :class="{ 'app-drawer--expanded': isExpanded, 'app-drawer--rail': isRail }"
    @mouseenter="handleEnter"
    @mouseleave="handleLeave"
  >
    <div class="app-drawer__panel">
      <div class="app-drawer__brand">
        <div class="app-drawer__logo-wrap">
          <img class="app-drawer__logo" src="@/assets/logo.svg" alt="S-UI" />
        </div>
                <div v-show="showDesktopContent" class="app-drawer__brand-copy">
          <div class="app-drawer__eyebrow">Control center</div>
          <div class="app-drawer__title">S-UI</div>
        </div>
        <v-btn
          v-if="isMobile"
          icon
          variant="text"
          size="small"
          @click="$emit('toggleDrawer')"
        >
          <v-icon icon="mdi-close" />
        </v-btn>
      </div>

        <div v-show="showDesktopContent" class="app-drawer__status">
        <span class="sui-kicker">Live configuration</span>
        <p class="app-drawer__status-text">
          {{ dataStore.inbounds.length }} inbounds ·
          {{ dataStore.clients.length }} clients ·
          {{ dataStore.services.length }} services
        </p>
      </div>

      <v-list density="compact" nav class="app-drawer__nav">
        <v-list-item
          v-for="item in menu"
          :key="item.title"
          :to="item.path"
          :active="router.currentRoute.value.path == item.path"
          class="app-drawer__item"
          :class="{ 'app-drawer__item--rail': isRail }"
          link
        >
          <template v-slot:prepend>
            <v-icon :icon="item.icon"></v-icon>
          </template>
          <template v-slot:append v-if="item.count !== undefined">
            <v-chip size="x-small" variant="flat" class="app-drawer__count">
              {{ item.count }}
            </v-chip>
          </template>
          <v-list-item-title
            v-show="showDesktopContent || isMobile"
            v-text="$t(item.title)"
          ></v-list-item-title>
        </v-list-item>
      </v-list>
    </div>

    <template v-slot:append>
      <div class="app-drawer__footer">
        <v-btn
          v-if="showDesktopContent || isMobile"
          block
          color="primary"
          variant="flat"
          prepend-icon="mdi-logout"
          class="app-drawer__logout"
          @click="Logout"
        >
          {{ $t('menu.logout') }}
        </v-btn>
        <v-btn
          v-else
          icon
          color="primary"
          variant="flat"
          class="app-drawer__logout app-drawer__logout--rail"
          @click="Logout"
        >
          <v-icon icon="mdi-logout" />
        </v-btn>
      </div>
    </template>
  </v-navigation-drawer>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import router from '@/router'
import { logout } from '@/plugins/httputil'
import Data from '@/store/modules/data'

const emit = defineEmits(['toggleDrawer'])
const props = defineProps(['isMobile', 'displayDrawer'])
const dataStore = Data()
const isHovered = ref(false)

const showDrawer = computed({
  get: (): boolean => props.displayDrawer,
  set: (value: boolean) => {
    if (!value && props.isMobile) emit('toggleDrawer')
  },
})

const isExpanded = computed(() => props.isMobile || isHovered.value)
const isRail = computed(() => !props.isMobile && !isHovered.value)
const showDesktopContent = computed(() => !props.isMobile && isExpanded.value)

const handleEnter = () => {
  if (!props.isMobile) isHovered.value = true
}

const handleLeave = () => {
  if (!props.isMobile) isHovered.value = false
}

const menu = computed(() => [
  { title: 'pages.home', icon: 'mdi-home-variant', path: '/', count: undefined },
  { title: 'pages.inbounds', icon: 'mdi-cloud-download-outline', path: '/inbounds', count: dataStore.inbounds.length },
  { title: 'pages.clients', icon: 'mdi-account-multiple-outline', path: '/clients', count: dataStore.clients.length },
  { title: 'pages.outbounds', icon: 'mdi-cloud-upload-outline', path: '/outbounds', count: dataStore.outbounds.length },
  { title: 'pages.endpoints', icon: 'mdi-cloud-tags', path: '/endpoints', count: dataStore.endpoints.length },
  { title: 'pages.services', icon: 'mdi-server-outline', path: '/services', count: dataStore.services.length },
  { title: 'pages.tls', icon: 'mdi-certificate-outline', path: '/tls', count: dataStore.tlsConfigs.length },
  { title: 'pages.basics', icon: 'mdi-application-cog-outline', path: '/basics', count: undefined },
  { title: 'pages.rules', icon: 'mdi-routes', path: '/rules', count: undefined },
  { title: 'pages.dns', icon: 'mdi-dns-outline', path: '/dns', count: undefined },
  { title: 'pages.admins', icon: 'mdi-account-tie-outline', path: '/admins', count: undefined },
  { title: 'pages.traffic', icon: 'mdi-chart-donut', path: '/traffic', count: undefined },
  { title: 'pages.settings', icon: 'mdi-cog-outline', path: '/settings', count: undefined },
])

const Logout = async () => {
  logout()
}
</script>

<style scoped>
.app-drawer {
  background: transparent !important;
  transition: width 220ms ease;
}

.app-drawer :deep(.v-navigation-drawer__content),
.app-drawer :deep(.v-navigation-drawer__append) {
  overflow: hidden;
}

.app-drawer :deep(.v-navigation-drawer__content) {
  display: flex;
  flex-direction: column;
  transition: padding 220ms ease;
}

.app-drawer :deep(.v-navigation-drawer__append) {
  padding-top: 0;
}

.app-drawer--expanded {
  padding: 20px 0 20px 20px;
}

.app-drawer--rail {
  padding: 20px 0 20px 20px;
}

.app-drawer__panel {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 18px;
  width: 100%;
  padding: 18px 12px 12px;
  margin-bottom: 12px;
  border: 1px solid var(--sui-border);
  border-radius: 22px;
  background: var(--sui-surface-panel);
  box-shadow: var(--sui-shadow);
  backdrop-filter: blur(10px);
  overflow: hidden;
  transition:
    padding 220ms ease,
    border-radius 220ms ease,
    background-color 220ms ease,
    box-shadow 220ms ease;
}

.app-drawer--rail .app-drawer__panel {
  align-items: center;
  padding: 14px 8px 10px;
}

.app-drawer__brand {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  min-height: 48px;
}

.app-drawer--rail .app-drawer__brand {
  justify-content: center;
}

.app-drawer__logo-wrap {
  display: grid;
  flex: 0 0 auto;
  place-items: center;
  width: 44px;
  height: 44px;
  border-radius: 14px;
  border: 1px solid rgba(0, 117, 222, 0.12);
  background: linear-gradient(180deg, var(--sui-surface), var(--sui-blue-soft));
}

.app-drawer__logo {
  width: 28px;
  height: 28px;
}

.app-drawer__brand-copy {
  min-width: 0;
  transition:
    opacity 180ms ease,
    transform 220ms ease;
}

.app-drawer__eyebrow {
  color: var(--sui-muted);
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.125px;
  text-transform: uppercase;
}

.app-drawer__title {
  font-size: 1.25rem;
  font-weight: 700;
  letter-spacing: -0.4px;
}

.app-drawer__status {
  width: 100%;
  padding: 14px;
  border-radius: 16px;
  background: var(--sui-surface-alt);
  border: 1px solid var(--sui-border);
  transition:
    opacity 180ms ease,
    transform 220ms ease,
    margin 220ms ease;
}

.app-drawer__status-text {
  margin: 10px 0 0;
  color: var(--sui-muted);
  font-size: 14px;
  line-height: 1.45;
}

.app-drawer__nav {
  flex: 1;
  width: 100%;
  min-width: 0;
}

.app-drawer__item {
  min-height: 46px;
  margin-bottom: 4px;
  border-radius: 14px;
  transition:
    min-height 220ms ease,
    padding 220ms ease,
    border-radius 220ms ease;
}

.app-drawer__item--rail {
  width: 100%;
}

.app-drawer__item--rail :deep(.v-list-item__prepend) {
  margin-inline-end: 0;
}

.app-drawer__item--rail :deep(.v-list-item__content),
.app-drawer__item--rail :deep(.v-list-item__append) {
  opacity: 0;
  transform: translateX(-8px);
  pointer-events: none;
}

.app-drawer__item--rail :deep(.v-list-item__prepend > .v-icon) {
  opacity: 0.86;
}
.app-drawer__item :deep(.v-list-item__content),
.app-drawer__item :deep(.v-list-item__append) {
  transition:
    opacity 180ms ease,
    transform 220ms ease;
}


.app-drawer__count {
  background: var(--sui-blue-soft);
  color: #097fe8;
}

.app-drawer__footer {
  display: flex;
  flex: 0 0 auto;
  justify-content: center;
  padding: 0 16px 16px;
}

.app-drawer__logout {
  min-width: 0;
}

.app-drawer__logout--rail {
  width: 48px;
  height: 48px;
}

.app-drawer--rail .app-drawer__brand-copy,
.app-drawer--rail .app-drawer__status {
  opacity: 0;
  transform: translateX(-8px);
  pointer-events: none;
}

@media (max-width: 960px) {
  .app-drawer {
    padding: 12px;
  }

  .app-drawer__panel {
    padding: 18px 12px 12px;
  }
}
</style>
