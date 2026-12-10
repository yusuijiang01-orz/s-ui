<template>
  <v-card :loading="loading">
    <v-tabs
      v-model="tab"
      color="primary"
      align-tabs="center"
      show-arrows
    >
      <v-tab value="t1">
        {{ $t('setting.interface') }}
      </v-tab>
      <v-tab value="t2">
        {{ $t('setting.sub') }}
      </v-tab>
      <v-tab value="t3">
        {{ $t('setting.jsonSub') }}
      </v-tab>
      <v-tab value="t4">
        {{ $t('setting.clashSub') }}
      </v-tab>
      <v-tab value="t5" prepend-icon="mdi-certificate-outline">
        {{ $t('setting.sslManagement') }}
      </v-tab>
    </v-tabs>
    <v-card-text>
      <v-row
        v-if="tab !== 't5'"
        align="center"
        justify="center"
        style="margin-bottom: 10px;"
      >
        <v-col cols="auto">
          <v-btn
            color="primary"
            :loading="loading"
            :disabled="!stateChange"
            @click="save"
          >
            {{ $t('actions.save') }}
          </v-btn>
        </v-col>
        <v-col cols="auto">
          <v-btn
            variant="outlined"
            color="warning"
            :loading="loading"
            :disabled="stateChange"
            @click="restartApp"
          >
            {{ $t('actions.restartApp') }}
          </v-btn>
        </v-col>
        <!-- The core cannot be held down any other way: a plain stop is undone by
           the watchdog within five seconds. -->
        <v-col cols="auto">
          <v-btn
            variant="outlined"
            :color="maintenance ? 'success' : 'error'"
            :loading="loading"
            :disabled="stateChange"
            @click="toggleMaintenance"
          >
            {{ maintenance ? $t('actions.startCore') : $t('actions.stopCore') }}
          </v-btn>
        </v-col>
      </v-row>
      <v-alert
        v-if="maintenance && tab !== 't5'"
        type="warning"
        variant="tonal"
        density="compact"
        class="mb-4"
        :text="$t('setting.maintenanceOnHint')"
      />
      <v-window v-model="tab">
        <v-window-item value="t1">
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webListen"
                :label="$t('setting.addr')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="webPort"
                min="1"
                type="number"
                :label="$t('setting.port')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webPath"
                :label="$t('setting.webPath')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webDomain"
                :label="$t('setting.domain')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webKeyFile"
                :label="$t('setting.sslKey')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webCertFile"
                :label="$t('setting.sslCert')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webURI"
                :label="$t('setting.webUri')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="sessionMaxAge"
                type="number"
                min="0"
                :label="$t('setting.sessionAge')"
                :suffix="$t('date.m')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="trafficAge"
                type="number"
                min="0"
                :label="$t('setting.trafficAge')"
                :suffix="$t('date.d')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="statsBucketSeconds"
                v-tooltip:top="$t('setting.statsBucketSecondsHint')"
                type="number"
                min="1"
                :label="$t('setting.statsBucketSeconds')"
                :suffix="$t('date.s')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.timeLocation"
                :label="$t('setting.timeLoc')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.globalReset"
                v-tooltip:top="$t('setting.globalResetHint')"
                :label="$t('setting.globalReset')"
                hide-details
                placeholder="0 0 1 * *"
              />
            </v-col>
          </v-row>
        </v-window-item>

        <v-window-item value="t2">
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-switch
                v-model="subEncode"
                color="primary"
                :label="$t('setting.subEncode')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-switch
                v-model="subShowInfo"
                color="primary"
                :label="$t('setting.subInfo')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-switch
                v-model="subRemarkPrefix"
                color="primary"
                :label="$t('setting.subRemarkPrefix')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subListen"
                :label="$t('setting.addr')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="subPort"
                type="number"
                min="1"
                :label="$t('setting.port')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subKeyFile"
                :label="$t('setting.sslKey')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subCertFile"
                :label="$t('setting.sslCert')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subDomain"
                :label="$t('setting.domain')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subPath"
                :label="$t('setting.path')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="subUpdates"
                type="number"
                min="0"
                :label="$t('setting.update')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subURI"
                :label="$t('setting.subUri')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              md="8"
            >
              <v-textarea
                v-model="settings.subCustomHeaders"
                v-tooltip:top="$t('setting.subCustomHeadersHint')"
                :label="$t('setting.subCustomHeaders')"
                :placeholder="'announce: Hello!\nannounce-url: https://example.com/'"
                auto-grow
                rows="3"
                hide-details
              />
            </v-col>
          </v-row>
        </v-window-item>

        <v-window-item value="t3">
          <SubJsonExtVue :settings="settings" />
        </v-window-item>

        <v-window-item value="t4">
          <SubClashExtVue :settings="settings" />
        </v-window-item>

        <v-window-item value="t5">
          <v-card class="certificate-renewal" variant="outlined">
            <v-card-text class="certificate-renewal__content">
              <div class="certificate-renewal__heading">
                <div class="certificate-renewal__title-group">
                  <v-avatar color="primary" variant="tonal" size="48">
                    <v-icon icon="mdi-certificate-outline" />
                  </v-avatar>
                  <div>
                    <div class="text-overline">{{ $t('setting.sslManagement') }}</div>
                    <h2 class="text-h6">{{ $t('setting.sslRenewalTitle') }}</h2>
                  </div>
                </div>
                <div class="certificate-renewal__actions">
                  <v-btn
                    color="primary"
                    prepend-icon="mdi-certificate-outline"
                    :loading="certificateIssuing"
                    :disabled="certificateIssuing || !settings.webDomain.trim()"
                    @click="issueCertificate"
                  >
                    {{ $t(certificateIssuing ? 'setting.sslRenewalIssuing' : 'setting.sslRenewalIssueAction') }}
                  </v-btn>
                  <v-btn
                    icon="mdi-refresh"
                    variant="text"
                    :loading="certificateLoading"
                    :disabled="certificateIssuing"
                    :aria-label="$t('actions.refresh')"
                    @click="loadCertificateStatus"
                  />
                </div>
              </div>

              <p class="certificate-renewal__intro">{{ $t('setting.sslRenewalIssueHint') }}</p>

              <v-alert
                v-if="!certificateStatus.configured"
                type="info"
                variant="tonal"
                class="certificate-renewal__empty"
              >
                {{ $t('setting.sslRenewalNoCertificate') }}
              </v-alert>
              <template v-else>
                <v-row class="certificate-renewal__metrics">
                  <v-col cols="12" md="4">
                    <div class="certificate-renewal__metric">
                      <div class="certificate-renewal__label">{{ $t('setting.sslRenewalDomain') }}</div>
                      <div class="certificate-renewal__value">{{ certificateStatus.domain || '—' }}</div>
                    </div>
                  </v-col>
                  <v-col cols="12" md="4">
                    <div class="certificate-renewal__metric">
                      <div class="certificate-renewal__label">{{ $t('setting.sslRenewalExpires') }}</div>
                      <div class="certificate-renewal__value">{{ formatCertificateDate(certificateStatus.expiresAt) }}</div>
                    </div>
                  </v-col>
                  <v-col cols="12" md="4">
                    <div class="certificate-renewal__metric">
                      <div class="certificate-renewal__label">{{ $t('setting.sslRenewalRemaining') }}</div>
                      <div
                        class="certificate-renewal__value certificate-renewal__days"
                        :class="{ 'certificate-renewal__value--expired': certificateStatus.remainingDays < 0 }"
                      >
                        {{ certificateStatus.remainingDays }} <span>{{ $t('date.d') }}</span>
                      </div>
                    </div>
                  </v-col>
                </v-row>

                <v-card class="certificate-renewal__auto" variant="tonal">
                  <v-card-text>
                    <div class="certificate-renewal__auto-layout">
                      <div class="certificate-renewal__auto-copy">
                        <div class="certificate-renewal__label">{{ $t('setting.sslRenewalAuto') }}</div>
                        <div class="certificate-renewal__schedule">
                          <template v-if="certificateStatus.autoRenewEnabled && certificateStatus.nextRenewalAt">
                            {{ $t('setting.sslRenewalSchedule', { days: certificateStatus.renewBeforeDays, date: formatCertificateDate(certificateStatus.nextRenewalAt) }) }}
                          </template>
                          <template v-else-if="!certificateStatus.renewalSupported">
                            {{ certificateStatus.manualDNS ? $t('setting.sslRenewalManualDNS') : $t('setting.sslRenewalUnsupported') }}
                          </template>
                        </div>
                      </div>
                      <div class="certificate-renewal__auto-control">
                        <v-chip :color="certificateStateColor" variant="tonal" size="small">
                          {{ $t(certificateStateText) }}
                        </v-chip>
                        <v-switch
                          :model-value="certificateStatus.autoRenewEnabled"
                          color="primary"
                          hide-details
                          inset
                          :loading="certificateSaving"
                          :disabled="!certificateStatus.renewalSupported || certificateSaving"
                          :aria-label="$t('setting.sslRenewalAuto')"
                          @update:model-value="setCertificateRenewal"
                        />
                      </div>
                    </div>
                  </v-card-text>
                </v-card>

                <v-alert
                  v-if="certificateStatus.error"
                  type="warning"
                  variant="tonal"
                  density="compact"
                  class="mt-4"
                >
                  {{ certificateStatus.error }}
                </v-alert>
              </template>
            </v-card-text>
          </v-card>
        </v-window-item>
      </v-window>
    </v-card-text>
  </v-card>
</template>

<script lang="ts" setup>
import { i18n } from '@/locales'
import { Ref, computed, inject, onMounted, ref, watch } from 'vue'
import HttpUtils from '@/plugins/httputil'
import { FindDiff } from '@/plugins/utils'
import SubJsonExtVue from '@/components/SubJsonExt.vue'
import SubClashExtVue from '@/components/SubClashExt.vue'
import { push } from 'notivue'
import Data from '@/store/modules/data'
const tab = ref("t1")
const loading:Ref = inject('loading')?? ref(false)
const oldSettings = ref<Record<string, string>>({})
type CertificateStatus = {
  configured: boolean
  managed: boolean
  renewalSupported: boolean
  autoRenewEnabled: boolean
  manualDNS: boolean
  domain: string
  expiresAt: string
  remainingDays: number
  renewBeforeDays: number
  nextRenewalAt: string
  error?: string
}
type CertificateIssueResult = {
  status: CertificateStatus
  webCertFile: string
  webKeyFile: string
  restartRequired: boolean
}
const emptyCertificateStatus = (): CertificateStatus => ({
  configured: false,
  managed: false,
  renewalSupported: false,
  autoRenewEnabled: false,
  manualDNS: false,
  domain: '',
  expiresAt: '',
  remainingDays: 0,
  renewBeforeDays: 7,
  nextRenewalAt: ''
})
const certificateStatus = ref<CertificateStatus>(emptyCertificateStatus())
const certificateLoading = ref(false)
const certificateSaving = ref(false)
const certificateIssuing = ref(false)
const certificateLoaded = ref(false)
const certificateStateText = computed(() => {
  if (!certificateStatus.value.configured) return 'setting.sslRenewalUnavailable'
  if (!certificateStatus.value.renewalSupported) return 'setting.sslRenewalUnsupportedState'
  return certificateStatus.value.autoRenewEnabled ? 'setting.sslRenewalOn' : 'setting.sslRenewalOff'
})
const certificateStateColor = computed(() => {
  if (!certificateStatus.value.renewalSupported) return 'warning'
  return certificateStatus.value.autoRenewEnabled ? 'success' : 'grey'
})

const settings = ref({
	webListen: "",
	webDomain: "",
	webPort: "2095",
	webCertFile: "",
	webKeyFile: "",
  webPath: "/app/",
  webURI: "",
	sessionMaxAge: "0",
  trafficAge: "30",
  statsBucketSeconds: "60",
	timeLocation: "Asia/Tehran",
  subListen: "",
	subPort: "2096",
	subPath: "/sub/",
	subDomain: "",
	subCertFile: "",
	subKeyFile: "",
	subUpdates: "12",
	subEncode: "true",
	subShowInfo: "false",
	subRemarkPrefix: "true",
	subURI: "",
	subCustomHeaders: "",
  subJsonExt: "",
  subClashExt: "",
  subClashNoDefGrp: "false",
  subClashSprtAll: "false",
  subClashUdp: "false",
  globalReset: "",
  trafficGuardEnabled: "false",
  trafficGuardInterface: "auto",
  trafficQuotaGB: "500",
  trafficThrottleGB: "400",
  trafficRateMbps: "10",
  trafficStopGB: "490",
  trafficResetMode: "monthly",
  trafficResetCron: "0 0 1 * *",
})

// The panel settings, exactly as the block above spells them out.
type PanelSettings = typeof settings.value

onMounted(async () => {
  await loadData()
})

watch(tab, async (value) => {
  if (value === 't5' && !certificateLoaded.value) await loadCertificateStatus()
})

const loadCertificateStatus = async () => {
  certificateLoading.value = true
  const msg = await HttpUtils.get<CertificateStatus>('api/certificateStatus')
  if (msg.success) certificateStatus.value = { ...emptyCertificateStatus(), ...msg.obj }
  certificateLoaded.value = msg.success
  certificateLoading.value = false
}

const setCertificateRenewal = async (enabled: boolean | null) => {
  if (enabled === null) return
  certificateSaving.value = true
  const msg = await HttpUtils.post<CertificateStatus>('api/certificateRenewal', { enabled })
  if (msg.success) {
    certificateStatus.value = { ...emptyCertificateStatus(), ...msg.obj }
    push.success({
      title: i18n.global.t('success'),
      duration: 5000,
      message: i18n.global.t(enabled ? 'setting.sslRenewalEnabledMessage' : 'setting.sslRenewalDisabledMessage')
    })
  } else {
    await loadCertificateStatus()
  }
  certificateSaving.value = false
}

const issueCertificate = async () => {
  const domain = settings.value.webDomain.trim()
  if (!domain || certificateIssuing.value) return
  if (!window.confirm(i18n.global.t('setting.sslRenewalIssueConfirm', { domain }))) return

  certificateIssuing.value = true
  const msg = await HttpUtils.post<CertificateIssueResult>('api/certificateIssue', {})
  if (msg.success) {
    certificateStatus.value = { ...emptyCertificateStatus(), ...msg.obj.status }
    settings.value.webCertFile = msg.obj.webCertFile
    settings.value.webKeyFile = msg.obj.webKeyFile
    oldSettings.value.webCertFile = msg.obj.webCertFile
    oldSettings.value.webKeyFile = msg.obj.webKeyFile
    certificateLoaded.value = true
    push.success({
      title: i18n.global.t('success'),
      duration: 7000,
      message: i18n.global.t(msg.obj.restartRequired ? 'setting.sslRenewalIssueRestart' : 'setting.sslRenewalIssueSuccess')
    })
  }
  certificateIssuing.value = false
}

const formatCertificateDate = (value: string) => {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  try {
    return new Intl.DateTimeFormat(i18n.global.locale.value, {
      dateStyle: 'medium',
      timeStyle: 'short',
      timeZone: settings.value.timeLocation || undefined
    }).format(date)
  } catch {
    return date.toLocaleString()
  }
}

const loadData = async () => {
  loading.value = true
  const msg = await HttpUtils.get<PanelSettings>('api/settings')
  loading.value = false
  if (msg.success) {
    setData(msg.obj)
  }
}

const setData = (data: PanelSettings) => {
  settings.value = data
  oldSettings.value = { ...data }
}

const save = async () => {
  loading.value = true
  // Only what this form changed. Posting the whole form wrote back every value
  // it was loaded with, so a page left open across a restore -- or in another
  // tab -- silently undid whatever had changed since (#1374).
  const changed = FindDiff.changed(settings.value, oldSettings.value)
  const msg = await HttpUtils.post<{ settings: PanelSettings }>('api/save', { object: 'settings', action: 'set', data: JSON.stringify(changed) })
  if (msg.success) {
    push.success({
      title: i18n.global.t('success'),
      duration: 5000,
      message: i18n.global.t('actions.set') + " " + i18n.global.t('pages.settings')
    })
    setData(msg.obj.settings)
  }
  loading.value = false
}

const maintenance = computed((): boolean => Data().maintenance)

// Stopping the core is deliberate downtime for every user, so it is confirmed
// rather than done on a single click.
const toggleMaintenance = async () => {
  const turningOn = !maintenance.value
  if (turningOn && !confirm(i18n.global.t('setting.maintenanceConfirm'))) return

  loading.value = true
  const msg = await HttpUtils.post('api/maintenance', { enable: turningOn })
  if (msg.success) {
    Data().maintenance = turningOn
    push.success({
      title: i18n.global.t('success'),
      duration: 5000,
      message: i18n.global.t(turningOn ? 'setting.maintenanceOn' : 'setting.maintenanceOff')
    })
  }
  loading.value = false
}

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

const restartApp = async () => {
  loading.value = true
  const msg = await HttpUtils.post('api/restartApp',{})
  if (msg.success) {
    let url = settings.value.webURI
    if (url !== "") {
      const isTLS = settings.value.webCertFile !== "" || settings.value.webKeyFile !== ""
      url = buildURL(settings.value.webDomain,settings.value.webPort.toString(),isTLS, settings.value.webPath)
    }
    await sleep(3000)
    window.location.replace(url)
  }
  loading.value = false
}

const buildURL = (host: string, port: string, isTLS: boolean, path: string) => {
  if (!host || host.length == 0) host = window.location.hostname
  if (!port || port.length == 0) port = window.location.port

  const protocol = isTLS ? "https:" : "http:"

  if (port === "" || (isTLS && port === "443") || (!isTLS && port === "80")) {
      port = ""
  } else {
      port = `:${port}`
  }

  return `${protocol}//${host}${port}${path}settings`
}

const subEncode = computed({
  get: () => { return settings.value.subEncode == "true" },
  set: (v:boolean) => { settings.value.subEncode = v ? "true" : "false" }
})

const subShowInfo = computed({
  get: () => { return settings.value.subShowInfo == "true" },
  set: (v:boolean) => { settings.value.subShowInfo = v ? "true" : "false" }
})

const subRemarkPrefix = computed({
  get: () => { return settings.value.subRemarkPrefix == "true" },
  set: (v:boolean) => { settings.value.subRemarkPrefix = v ? "true" : "false" }
})

const webPort = computed({
  get: () => { return settings.value.webPort.length>0 ? parseInt(settings.value.webPort) : 2095 },
  set: (v:number) => { settings.value.webPort = v>0 ? v.toString() : "2095" }
})

const sessionMaxAge = computed({
  get: () => { return settings.value.sessionMaxAge.length>0 ? parseInt(settings.value.sessionMaxAge) : 0 },
  set: (v:number) => { settings.value.sessionMaxAge = v>0 ? v.toString() : "0" }
})

const trafficAge = computed({
  get: () => { return settings.value.trafficAge.length>0 ? parseInt(settings.value.trafficAge) : 0 },
  set: (v:number) => { settings.value.trafficAge = v>0 ? v.toString() : "0" }
})

const statsBucketSeconds = computed({
  get: () => { return settings.value.statsBucketSeconds.length>0 ? parseInt(settings.value.statsBucketSeconds) : 60 },
  set: (v:number) => { settings.value.statsBucketSeconds = v>0 ? v.toString() : "60" }
})

const subPort = computed({
  get: () => { return settings.value.subPort.length>0 ? parseInt(settings.value.subPort) : 2096 },
  set: (v:number) => { settings.value.subPort = v>0 ? v.toString() : "2096" }
})

const subUpdates = computed({
  get: () => { return settings.value.subUpdates.length>0 ? parseInt(settings.value.subUpdates) : 12 },
  set: (v:number) => { settings.value.subUpdates = v>0 ? v.toString() : "12" }
})

const stateChange = computed(() => {
  return !FindDiff.deepCompare(settings.value,oldSettings.value)
})
</script>

<style scoped>
.certificate-renewal__heading,
.certificate-renewal__title-group,
.certificate-renewal__auto-layout,
.certificate-renewal__auto-control {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.certificate-renewal__heading {
  gap: 16px;
}

.certificate-renewal__actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.certificate-renewal__intro {
  margin: 12px 0 4px 64px;
  color: rgba(var(--v-theme-on-surface), 0.65);
  font-size: 0.925rem;
  line-height: 1.6;
  text-wrap: pretty;
}

.certificate-renewal__title-group {
  justify-content: flex-start;
  gap: 16px;
}

.certificate-renewal__content {
  padding: 24px;
}

.certificate-renewal__metrics {
  margin-top: 12px;
}

.certificate-renewal__metric {
  height: 100%;
  padding: 18px 20px;
  border: 1px solid rgba(var(--v-theme-on-surface), 0.08);
  border-radius: 14px;
  background: rgba(var(--v-theme-on-surface), 0.025);
}

.certificate-renewal__label {
  color: rgba(var(--v-theme-on-surface), 0.62);
  font-size: 0.875rem;
}

.certificate-renewal__value {
  font-size: 1.05rem;
  font-weight: 600;
  overflow-wrap: anywhere;
}

.certificate-renewal__days {
  font-size: 1.5rem;
  font-variant-numeric: tabular-nums;
}

.certificate-renewal__days span {
  font-size: 0.95rem;
  font-weight: 400;
}

.certificate-renewal__value--expired,
.certificate-renewal__hint {
  color: rgb(var(--v-theme-error));
}

.certificate-renewal__auto {
  margin-top: 12px;
  border-radius: 14px;
}

.certificate-renewal__auto-layout {
  gap: 24px;
}

.certificate-renewal__auto-copy {
  min-width: 0;
}

.certificate-renewal__schedule {
  margin-top: 4px;
  font-size: 0.9rem;
  line-height: 1.55;
  overflow-wrap: anywhere;
}

.certificate-renewal__auto-control {
  flex-shrink: 0;
  gap: 12px;
}

.certificate-renewal__empty {
  margin-top: 24px;
}

@media (max-width: 600px) {
  .certificate-renewal__content {
    padding: 16px;
  }

  .certificate-renewal__intro {
    margin-left: 0;
  }

  .certificate-renewal__actions {
    gap: 2px;
  }

  .certificate-renewal__auto-layout {
    align-items: flex-start;
    flex-direction: column;
    gap: 12px;
  }

  .certificate-renewal__auto-control {
    align-self: flex-end;
  }
}
</style>
