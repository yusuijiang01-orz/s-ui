<template>
  <v-main class="app-main">
    <div class="app-main__inner">
      <router-view />
    </div>
  </v-main>
</template>

<script lang="ts" setup>
</script>

<style scoped>
.app-main {
  padding: 0 20px 24px 124px;
}

.app-main__inner {
  min-height: calc(100vh - 156px);
  margin-top: 148px;
  padding-top: 8px;
}

@media (max-width: 960px) {
  .app-main {
    padding: 0 12px 20px;
  }

  .app-main__inner {
    margin-top: 120px;
    padding-top: 6px;
  }
}
</style>