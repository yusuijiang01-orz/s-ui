<template>
  <v-app class="s-shell">
    <drawer :isMobile="isMobile" :displayDrawer="displayDrawer" @toggleDrawer="toggleDrawer" />
    <default-bar :isMobile="isMobile" @toggleDrawer="toggleDrawer" />
    <default-view />
    <update-modal v-model="updateVisible" />
  </v-app>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, watch } from 'vue'
import DefaultBar from './AppBar.vue'
import Drawer from './Drawer.vue'
import DefaultView from './View.vue'
import { useDisplay } from 'vuetify'
import Data from '@/store/modules/data'
import UpdateModal from '@/layouts/modals/Update.vue'
import { storeToRefs } from 'pinia'

const { smAndDown } = useDisplay()
const displayDrawer = ref(false)

const toggleDrawer = () => {
  if (smAndDown.value) displayDrawer.value = !displayDrawer.value
}

watch(smAndDown, (value) => {
  displayDrawer.value = !value
}, { immediate: true })

const isMobile = computed((): boolean => smAndDown.value)
const { updateVisible } = storeToRefs(Data())

onMounted(() => { Data().checkUpdate() })
</script>

<style scoped>
.s-shell {
  overflow: hidden;
}

:deep(.v-switch.v-input) {
  padding-inline-start: 0.6rem;
}
</style>
