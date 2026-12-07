<template>
  <v-app-bar app class="app-bar" color="transparent" flat height="124">
    <div class="app-bar__inner">
      <div class="app-bar__leading">
        <v-btn
          v-if="isMobile"
          icon
          variant="text"
          class="app-bar__icon"
          @click="$emit('toggleDrawer')"
        >
          <v-icon icon="mdi-menu" />
        </v-btn>
        <div v-else class="app-bar__brand-spacer"></div>
        <div>
          <div class="app-bar__eyebrow">S-UI workspace</div>
          <v-app-bar-title class="app-bar__title">
            {{ pageTitle }}
          </v-app-bar-title>
        </div>
      </div>
      <div class="app-bar__actions">
        <v-chip
          v-if="maintenance"
          v-tooltip="$t('setting.maintenanceOnHint')"
          color="warning"
          size="small"
          variant="flat"
          prepend-icon="mdi-wrench"
          class="app-bar__chip"
        >
          {{ $t('setting.maintenance') }}
        </v-chip>
        <v-chip
          v-if="update"
          v-tooltip="$t('update.hint', { current: update.current })"
          color="info"
          size="small"
          variant="flat"
          prepend-icon="mdi-update"
          class="app-bar__chip app-bar__update"
          @click="Data().updateVisible = true"
        >
          {{ $t('update.available', { version: update.latest }) }}
        </v-chip>
        <v-chip class="app-bar__chip" size="small" variant="flat">
          {{ nowLabel }}
        </v-chip>
        <v-menu>
          <template v-slot:activator="{ props }">
            <v-btn icon variant="text" class="app-bar__icon" v-bind="props">
              <v-icon>mdi-translate</v-icon>
            </v-btn>
          </template>
          <v-list class="app-bar__menu">
            <v-list-item
              v-for="lang in languages"
              :key="lang.value"
              @click="changeLocale(lang.value)"
              :active="isActiveLocale(lang.value)"
            >
              <v-list-item-title>{{ lang.title }}</v-list-item-title>
            </v-list-item>
          </v-list>
        </v-menu>
        <v-menu>
          <template v-slot:activator="{ props }">
            <v-btn icon variant="text" class="app-bar__icon" v-bind="props">
              <v-icon>mdi-theme-light-dark</v-icon>
            </v-btn>
          </template>
          <v-list class="app-bar__menu">
            <v-list-item
              v-for="th in themes"
              :key="th.value"
              @click="changeTheme(th.value)"
              :prepend-icon="th.icon"
              :active="isActiveTheme(th.value)"
            >
              <v-list-item-title>{{ $t(`theme.${th.value}`) }}</v-list-item-title>
            </v-list-item>
          </v-list>
        </v-menu>
      </div>
    </div>
  </v-app-bar>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { useLocale, useTheme } from 'vuetify'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { languages } from '@/locales'
import Data from '@/store/modules/data'

defineProps<{ isMobile: boolean }>()
defineEmits<{ toggleDrawer: [] }>()

const route = useRoute()
const { locale: i18nLocale, t } = useI18n()
const vuetifyLocale = useLocale()
const theme = useTheme()

const pageTitle = computed(() => t(String(route.name)))
const nowLabel = computed(() => new Intl.DateTimeFormat(undefined, {
  month: 'short',
  day: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
}).format(new Date()))
const maintenance = computed(() => Data().maintenance)
const update = computed(() => Data().update)

const changeLocale = (l: string) => {
  i18nLocale.value = l
  vuetifyLocale.current.value = l
  localStorage.setItem('locale', l)
  window.location.reload()
}
const isActiveLocale = (l: string) => i18nLocale.value === l
const themes = [
  { value: 'light', icon: 'mdi-white-balance-sunny' },
  { value: 'dark', icon: 'mdi-moon-waning-crescent' },
  { value: 'system', icon: 'mdi-laptop' },
]

const changeTheme = (th: string) => {
  theme.change(th)
  localStorage.setItem('theme', th)
}
const isActiveTheme = (th: string) => {
  const current = localStorage.getItem('theme') ?? 'system'
  return current == th
}
</script>

<style scoped>
.app-bar {
  padding: 16px 20px 0;
  backdrop-filter: none;
}

.app-bar__inner {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 18px;
  border: 1px solid var(--sui-border);
  border-radius: 18px;
  background: var(--sui-surface-panel);
  box-shadow: var(--sui-shadow);
  backdrop-filter: blur(10px);
}

.app-bar__leading,
.app-bar__actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.app-bar__title {
  font-size: clamp(1.375rem, 2vw, 1.75rem);
  line-height: 1.15;
  font-weight: 700;
  letter-spacing: -0.625px;
}

.app-bar__eyebrow {
  margin-bottom: 2px;
  color: var(--sui-muted);
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.125px;
  text-transform: uppercase;
}

.app-bar__brand-spacer,
.app-bar__icon {
  width: 40px;
  height: 40px;
}

.app-bar__chip {
  border: 1px solid rgba(9, 127, 232, 0.12);
  background: var(--sui-blue-soft);
  color: #097fe8;
  font-weight: 600;
}

.app-bar__menu {
  border: 1px solid var(--sui-border);
  border-radius: 16px;
  background: var(--sui-surface-panel) !important;
  box-shadow: var(--sui-shadow);
  backdrop-filter: blur(18px);
}

@media (max-width: 960px) {
  .app-bar {
    padding: 12px 12px 0;
  }

  .app-bar__inner {
    padding: 12px 14px;
  }

  .app-bar__actions {
    gap: 4px;
  }

  .app-bar__chip {
    display: none;
  }

  .app-bar__update {
    display: inline-flex;
  }
}
</style>
