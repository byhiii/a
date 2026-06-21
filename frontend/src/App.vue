<script setup lang="ts">
import { RouterView } from "vue-router"
import ParticleBg from "@/components/ParticleBg.vue"
</script>

<template>
  <ParticleBg />
  <div class="bg-grid" />
  <RouterView />
</template>
