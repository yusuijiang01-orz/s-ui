<template>
  <v-container fluid class="traffic-page" :class="{ 'traffic-page--loading': loading }">
    <header class="traffic-heading">
      <div>
        <span class="sui-kicker">
          <v-icon icon="mdi-chart-donut" size="16" />
          {{ $t('pages.traffic') }}
        </span>
        <h1 class="sui-section-title mt-4">{{ $t('setting.trafficGuardTitle') }}</h1>
        <p class="traffic-description">{{ $t('setting.trafficGuardHint') }}</p>
      </div>
      <div class="traffic-actions">
        <v-btn
          variant="text"
          prepend-icon="mdi-refresh"
          :loading="loading"
          @click="refreshAll"
        >
          {{ $t('actions.refresh') }}
        </v-btn>
        <v-btn
          color="primary"
          variant="flat"
          prepend-icon="mdi-content-save-outline"
          :loading="saving"
          :disabled="!hasChanges"
          @click="save"
        >
          {{ $t('actions.save') }}
        </v-btn>
      </div>
    </header>

    <v-row>
      <v-col cols="12" lg="7">
        <v-card class="sui-panel traffic-card" :loading="loading">
          <v-card-text>
            <div class="traffic-card__topline">
              <div>
                <div class="traffic-eyebrow">{{ $t('setting.trafficGuardUsage') }}</div>
                <div class="traffic-total">
                  {{ formatTrafficGB(status.usedBytes) }}
                  <span>/ {{ formatTrafficGB(status.quotaBytes || quotaBytes) }} GB</span>
                </div>
                <div class="traffic-remaining">
                  {{ $t('setting.trafficGuardRemaining') }}: {{ formatTrafficGB(remainingBytes) }} GB
                </div>
              </div>
              <v-chip :color="stateColor" variant="tonal" prepend-icon="mdi-circle-medium">
                {{ $t(`setting.trafficGuardState_${status.state}`) }}
              </v-chip>
            </div>
            <v-progress-linear
              :model-value="trafficProgress"
              :color="stateColor"
              height="12"
              rounded
              class="traffic-progress mt-5"
            />
            <div class="traffic-card__meta">
              <span>{{ $t('setting.trafficGuardInterface') }}: <strong>{{ status.interface || settings.trafficGuardInterface }}</strong></span>
              <span v-if="status.nextReset">
                {{ $t('setting.trafficGuardNextReset') }}:
                <strong>{{ formatNextReset(status.nextReset) }}</strong>
              </span>
            </div>
            <v-alert
              v-if="status.error"
              type="error"
              variant="tonal"
              density="compact"
              class="mt-4"
            >
              {{ status.error }}
            </v-alert>
          </v-card-text>
        </v-card>
      </v-col>

      <v-col cols="12" lg="5">
        <v-card class="sui-panel traffic-card traffic-card--status" :loading="loading">
          <v-card-text>
            <div class="traffic-eyebrow">{{ $t('setting.trafficGuardTitle') }}</div>
            <div class="traffic-toggle-row">
              <div>
                <div class="traffic-status-title">
                  {{ $t(`setting.trafficGuardState_${status.state}`) }}
                </div>
                <div class="traffic-status-copy">{{ $t('setting.trafficGuardEnabled') }}</div>
              </div>
              <v-switch
                v-model="guardEnabled"
                color="primary"
                hide-details
                inset
                :aria-label="$t('setting.trafficGuardEnabled')"
              />
            </div>
            <div class="traffic-note">
              <v-icon icon="mdi-shield-check-outline" size="18" />
              <span>{{ $t('setting.trafficGuardHint') }}</span>
            </div>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>

    <v-card class="sui-panel traffic-calibration mt-4" :loading="calibrating">
      <v-card-text>
        <div class="traffic-config__heading">
          <div>
            <span class="sui-kicker">{{ $t('setting.trafficGuardUsage') }}</span>
            <h2 class="traffic-config__title">{{ $t('setting.trafficCalibrationTitle') }}</h2>
          </div>
        </div>
        <p class="traffic-calibration__hint">{{ $t('setting.trafficCalibrationHint') }}</p>
        <v-row align="center">
          <v-col cols="12" sm="6" md="4">
            <v-text-field
              v-model.number="calibrationGB"
              type="number"
              min="0"
              step="0.01"
              suffix="GB"
              :label="$t('setting.trafficCalibrationValue')"
              prepend-inner-icon="mdi-counter"
            />
          </v-col>
          <v-col cols="12" sm="6" md="4">
            <v-btn
              color="primary"
              variant="flat"
              prepend-icon="mdi-tune-variant"
              :loading="calibrating"
              :disabled="!status.enabled || calibrationGB === null || !Number.isFinite(calibrationGB) || calibrationGB < 0"
              @click="calibrateUsage"
            >
              {{ $t('setting.trafficCalibrationAction') }}
            </v-btn>
          </v-col>
        </v-row>
      </v-card-text>
    </v-card>

    <v-card class="sui-panel traffic-config mt-4" :loading="loading">
      <v-card-text>
        <div class="traffic-config__heading">
          <div>
            <span class="sui-kicker">{{ $t('setting.trafficGuardTitle') }}</span>
            <h2 class="traffic-config__title">{{ $t('setting.trafficGuardEnabled') }}</h2>
          </div>
          <v-chip v-if="hasChanges" color="warning" variant="tonal">
            {{ $t('actions.unsavedChanges') }}
          </v-chip>
        </div>

        <v-row class="mt-3">
          <v-col cols="12" sm="6" lg="4">
            <v-text-field
              v-model="settings.trafficGuardInterface"
              :label="$t('setting.trafficGuardInterface')"
              :hint="$t('setting.trafficGuardInterfaceHint')"
              persistent-hint
              prepend-inner-icon="mdi-ethernet"
            />
          </v-col>
          <v-col cols="12" sm="6" lg="4">
            <v-text-field
              v-model.number="quotaGB"
              type="number"
              min="1"
              suffix="GB"
              :label="$t('setting.trafficQuotaGB')"
              prepend-inner-icon="mdi-database-outline"
            />
          </v-col>
          <v-col cols="12" sm="6" lg="4">
            <v-select
              v-model="settings.trafficResetMode"
              :items="resetModes"
              item-title="title"
              item-value="value"
              :label="$t('setting.trafficResetMode')"
              prepend-inner-icon="mdi-calendar-sync"
            />
          </v-col>
          <v-col cols="12" sm="6" lg="4">
            <v-text-field
              v-model.number="throttleGB"
              type="number"
              min="1"
              suffix="GB"
              :label="$t('setting.trafficThrottleGB')"
              prepend-inner-icon="mdi-speedometer-slow"
            />
          </v-col>
          <v-col cols="12" sm="6" lg="4">
            <v-text-field
              v-model.number="rateMbps"
              type="number"
              min="1"
              suffix="Mbps"
              :label="$t('setting.trafficRateMbps')"
              prepend-inner-icon="mdi-speedometer"
            />
          </v-col>
          <v-col cols="12" sm="6" lg="4">
            <v-text-field
              v-model.number="stopGB"
              type="number"
              min="1"
              suffix="GB"
              :label="$t('setting.trafficStopGB')"
              prepend-inner-icon="mdi-stop-circle-outline"
            />
          </v-col>
          <v-col v-if="settings.trafficResetMode === 'custom'" cols="12">
            <v-row>
              <v-col cols="12" sm="4">
                <v-select
                  :model-value="resetDay"
                  :items="dayOptions"
                  :label="$t('setting.trafficResetDay')"
                  :hint="$t('setting.trafficResetDayHint')"
                  persistent-hint
                  :suffix="$t('date.d')"
                  prepend-inner-icon="mdi-calendar-day"
                  @update:model-value="updateResetSchedule('day', Number($event))"
                />
              </v-col>
              <v-col cols="12" sm="4">
                <v-select
                  :model-value="resetHour"
                  :items="hourOptions"
                  :label="$t('setting.trafficResetHour')"
                  :suffix="$t('date.h')"
                  prepend-inner-icon="mdi-clock-time-four-outline"
                  @update:model-value="updateResetSchedule('hour', Number($event))"
                />
              </v-col>
              <v-col cols="12" sm="4">
                <v-select
                  :model-value="resetMinute"
                  :items="minuteOptions"
                  :label="$t('setting.trafficResetMinute')"
                  :suffix="$t('date.m')"
                  prepend-inner-icon="mdi-clock-outline"
                  @update:model-value="updateResetSchedule('minute', Number($event))"
                />
              </v-col>
            </v-row>
            <v-alert
              v-if="unsupportedResetCron"
              type="warning"
              variant="tonal"
              density="compact"
              class="mt-2"
            >
              {{ $t('setting.trafficResetCronLegacyHint') }}
            </v-alert>
            <div v-else class="traffic-reset-preview">
              <v-icon icon="mdi-calendar-check-outline" />
              <span>{{ $t('setting.trafficResetPreview', { day: resetDay, time: resetTime, timezone: panelTimezone }) }}</span>
            </div>
          </v-col>
        </v-row>
      </v-card-text>
    </v-card>
  </v-container>
</template>

<script lang="ts" setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { push } from 'notivue'
import HttpUtils from '@/plugins/httputil'
import { i18n } from '@/locales'

type TrafficSettingKey =
  | 'trafficGuardEnabled'
  | 'trafficGuardInterface'
  | 'trafficQuotaGB'
  | 'trafficThrottleGB'
  | 'trafficRateMbps'
  | 'trafficStopGB'
  | 'trafficResetMode'
  | 'trafficResetCron'

type TrafficSettings = Record<TrafficSettingKey, string>
type TrafficGuardStatus = {
  enabled: boolean
  interface: string
  usedBytes: number
  quotaBytes: number
  state: 'disabled' | 'normal' | 'throttled' | 'stopped' | 'error' | string
  nextReset: number
  error?: string
}

const settingKeys: TrafficSettingKey[] = [
  'trafficGuardEnabled',
  'trafficGuardInterface',
  'trafficQuotaGB',
  'trafficThrottleGB',
  'trafficRateMbps',
  'trafficStopGB',
  'trafficResetMode',
  'trafficResetCron',
]
const defaults: TrafficSettings = {
  trafficGuardEnabled: 'false',
  trafficGuardInterface: 'auto',
  trafficQuotaGB: '500',
  trafficThrottleGB: '400',
  trafficRateMbps: '10',
  trafficStopGB: '490',
  trafficResetMode: 'monthly',
  trafficResetCron: '0 0 1 * *',
}

const loading = ref(false)
const saving = ref(false)
const calibrating = ref(false)
const calibrationGB = ref<number | null>(null)
const settings = ref<TrafficSettings>({ ...defaults })
const original = ref<TrafficSettings>({ ...defaults })
const status = ref<TrafficGuardStatus>({
  enabled: false,
  interface: '',
  usedBytes: 0,
  quotaBytes: 0,
  state: 'disabled',
  nextReset: 0,
})
let statusTimer: ReturnType<typeof setInterval> | undefined
const resetDay = ref(1)
const resetHour = ref(0)
const resetMinute = ref(0)
const unsupportedResetCron = ref(false)
const panelTimezone = ref('Asia/Tehran')

const dayOptions = Array.from({ length: 31 }, (_, index) => index + 1)
const hourOptions = Array.from({ length: 24 }, (_, index) => index)
const minuteOptions = Array.from({ length: 60 }, (_, index) => index)
const resetModes = computed(() => [
  { title: i18n.global.t('setting.trafficResetMonthly'), value: 'monthly' },
  { title: i18n.global.t('setting.trafficResetCustom'), value: 'custom' },
])
const resetTime = computed(() => `${String(resetHour.value).padStart(2, '0')}:${String(resetMinute.value).padStart(2, '0')}`)
const hasChanges = computed(() => settingKeys.some((key) => settings.value[key] !== original.value[key]))
const guardEnabled = computed({
  get: () => settings.value.trafficGuardEnabled === 'true',
  set: (value: boolean) => { settings.value.trafficGuardEnabled = value ? 'true' : 'false' },
})
const numberSetting = (key: 'trafficQuotaGB' | 'trafficThrottleGB' | 'trafficRateMbps' | 'trafficStopGB', fallback: number) => computed({
  get: () => Number(settings.value[key]) || fallback,
  set: (value: number) => {
    settings.value[key] = Number.isFinite(value) && value > 0 ? Math.floor(value).toString() : fallback.toString()
  },
})
const quotaGB = numberSetting('trafficQuotaGB', 500)
const throttleGB = numberSetting('trafficThrottleGB', 400)
const rateMbps = numberSetting('trafficRateMbps', 10)
const stopGB = numberSetting('trafficStopGB', 490)
const quotaBytes = computed(() => Number(settings.value.trafficQuotaGB) * 1_000_000_000)
const trafficProgress = computed(() => {
  const quota = status.value.quotaBytes || quotaBytes.value
  return quota > 0 ? Math.min(100, status.value.usedBytes / quota * 100) : 0
})
const remainingBytes = computed(() => Math.max(0, (status.value.quotaBytes || quotaBytes.value) - status.value.usedBytes))
const stateColor = computed(() => {
  if (status.value.state === 'stopped' || status.value.state === 'error') return 'error'
  if (status.value.state === 'throttled') return 'warning'
  return guardEnabled.value ? 'success' : 'secondary'
})

onMounted(async () => {
  await refreshAll()
  statusTimer = setInterval(refreshStatus, 5000)
})

onUnmounted(() => {
  if (statusTimer) clearInterval(statusTimer)
})

const refreshAll = async () => {
  loading.value = true
  await Promise.all([loadSettings(), refreshStatus()])
  loading.value = false
}

const loadSettings = async () => {
  const msg = await HttpUtils.get<Record<string, string>>('api/settings')
  if (!msg.success) return
  const values = { ...defaults }
  for (const key of settingKeys) {
    if (msg.obj[key] !== undefined) values[key] = msg.obj[key]
  }
  if (msg.obj.timeLocation) panelTimezone.value = msg.obj.timeLocation
  const parsedSchedule = parseMonthlySchedule(values.trafficResetCron)
  unsupportedResetCron.value = values.trafficResetMode === 'custom' && parsedSchedule === undefined
  if (parsedSchedule) {
    resetDay.value = parsedSchedule.day
    resetHour.value = parsedSchedule.hour
    resetMinute.value = parsedSchedule.minute
  } else {
    resetDay.value = 1
    resetHour.value = 0
    resetMinute.value = 0
  }
  settings.value = values
  original.value = { ...values }
}

const refreshStatus = async () => {
  const msg = await HttpUtils.get<TrafficGuardStatus>('api/trafficGuard')
  if (msg.success) status.value = msg.obj
}

const calibrateUsage = async () => {
  if (calibrationGB.value === null || !Number.isFinite(calibrationGB.value) || calibrationGB.value < 0) return
  calibrating.value = true
  const usedBytes = Math.round(calibrationGB.value * 1_000_000_000)
  const msg = await HttpUtils.post('api/calibrateTraffic', { usedBytes })
  if (msg.success) {
    push.success({
      title: i18n.global.t('success'),
      message: i18n.global.t('setting.trafficCalibrationDone'),
      duration: 5000,
    })
    await refreshStatus()
  }
  calibrating.value = false
}

const parseMonthlySchedule = (expression: string) => {
  const fields = expression.trim().split(/\s+/)
  let minute: string
  let hour: string
  let day: string
  if (fields.length === 5) {
    ;[minute, hour, day] = fields
    if (fields[3] !== '*' || fields[4] !== '*') return undefined
  } else if (fields.length === 6 && fields[0] === '0') {
    ;[, minute, hour, day] = fields
    if (fields[4] !== '*' || fields[5] !== '*') return undefined
  } else {
    return undefined
  }

  if (![minute, hour, day].every((part) => /^\d+$/.test(part))) return undefined
  const values = { minute: Number(minute), hour: Number(hour), day: Number(day) }
  if (values.minute > 59 || values.hour > 23 || values.day < 1 || values.day > 31) return undefined
  return values
}

const updateResetSchedule = (part: 'day' | 'hour' | 'minute', value: number) => {
  if (part === 'day') resetDay.value = value
  if (part === 'hour') resetHour.value = value
  if (part === 'minute') resetMinute.value = value
  unsupportedResetCron.value = false
  settings.value.trafficResetCron = `${resetMinute.value} ${resetHour.value} ${resetDay.value} * *`
}

const formatNextReset = (timestamp: number) => {
  const date = new Date(timestamp * 1000)
  try {
    return new Intl.DateTimeFormat(undefined, {
      dateStyle: 'medium',
      timeStyle: 'short',
      timeZone: panelTimezone.value,
    }).format(date)
  } catch {
    return date.toLocaleString()
  }
}

const save = async () => {
  const changed = Object.fromEntries(settingKeys
    .filter((key) => settings.value[key] !== original.value[key])
    .map((key) => [key, settings.value[key]]))
  if (Object.keys(changed).length === 0) return

  saving.value = true
  const msg = await HttpUtils.post<{ settings: Record<string, string> }>('api/save', {
    object: 'settings',
    action: 'set',
    data: JSON.stringify(changed),
  })
  if (msg.success) {
    push.success({
      title: i18n.global.t('success'),
      duration: 5000,
      message: `${i18n.global.t('actions.set')} ${i18n.global.t('pages.traffic')}`,
    })
    await loadSettings()
    await refreshStatus()
  }
  saving.value = false
}

const formatTrafficGB = (bytes: number) => (bytes / 1_000_000_000).toFixed(2)
</script>

<style scoped>
.traffic-page {
  max-width: 1680px;
  margin-inline: auto;
  padding: 12px 8px 32px;
}

.traffic-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 24px;
  margin-bottom: 26px;
}

.traffic-description {
  max-width: 860px;
  margin-top: 12px;
  color: var(--sui-muted);
  line-height: 1.65;
}

.traffic-actions {
  display: flex;
  flex: 0 0 auto;
  gap: 10px;
}

.traffic-card {
  height: 100%;
  min-height: 188px;
}

.traffic-card__topline,
.traffic-toggle-row,
.traffic-config__heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
}

.traffic-eyebrow {
  color: var(--sui-muted);
  font-size: 0.875rem;
  font-weight: 600;
}

.traffic-total {
  margin-top: 8px;
  color: var(--sui-text);
  font-size: clamp(2rem, 4vw, 3rem);
  font-weight: 700;
  letter-spacing: -1.2px;
  line-height: 1.1;
}

.traffic-total span {
  color: var(--sui-muted);
  font-size: 1rem;
  font-weight: 500;
  letter-spacing: 0;
}

.traffic-progress :deep(.v-progress-linear__background) {
  opacity: 0.16;
}

.traffic-card__meta {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 8px 20px;
  margin-top: 14px;
  color: var(--sui-muted);
  font-size: 0.875rem;
}

.traffic-card__meta strong {
  color: var(--sui-text);
  font-weight: 600;
}

.traffic-status-title {
  color: var(--sui-text);
  font-size: 1.5rem;
  font-weight: 700;
}

.traffic-status-copy {
  margin-top: 4px;
  color: var(--sui-muted);
}

.traffic-note {
  display: flex;
  gap: 10px;
  margin-top: 20px;
  padding: 12px 14px;
  border: 1px solid var(--sui-border);
  border-radius: var(--sui-radius-md);
  background: var(--sui-surface-alt);
  color: var(--sui-muted);
  font-size: 0.8rem;
  line-height: 1.5;
}

.traffic-note :deep(.v-icon) {
  flex: 0 0 auto;
  color: var(--sui-blue);
}

.traffic-reset-preview {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 4px;
  padding: 12px 14px;
  border: 1px solid rgba(9, 127, 232, 0.16);
  border-radius: var(--sui-radius-md);
  background: var(--sui-blue-soft);
  color: var(--sui-blue-strong);
  font-weight: 600;
}

.traffic-remaining {
  margin-top: 4px;
  color: var(--sui-muted);
  font-size: 0.95rem;
  font-weight: 600;
}

.traffic-config__title {
  margin-top: 12px;
  color: var(--sui-text);
  font-size: 1.25rem;
  font-weight: 700;
}

@media (max-width: 700px) {
  .traffic-page {
    padding: 4px 0 24px;
  }

  .traffic-heading {
    align-items: flex-start;
    flex-direction: column;
    gap: 14px;
  }

  .traffic-actions {
    width: 100%;
  }

  .traffic-actions :deep(.v-btn) {
    flex: 1;
  }
}
</style>
