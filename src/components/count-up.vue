<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue'

const props = defineProps({
  to: { type: Number, default: 0 },
  duration: { type: Number, default: 800 },
})

const shown = ref(0)
let raf = 0

function run() {
  cancelAnimationFrame(raf)
  const from = shown.value
  const target = Number(props.to) || 0
  if (!Number.isFinite(target)) {
    shown.value = props.to
    return
  }
  const start = performance.now()
  const step = (now) => {
    const p = Math.min(1, (now - start) / props.duration)
    shown.value = Math.round(from + (target - from) * (1 - Math.pow(1 - p, 3)))
    if (p < 1) raf = requestAnimationFrame(step)
  }
  raf = requestAnimationFrame(step)
}

onMounted(run)
onUnmounted(() => cancelAnimationFrame(raf))
watch(() => props.to, run)
</script>

<template>{{ shown }}</template>
