<template>
  <div class="stadium" aria-hidden="true">
    <div v-for="n in 4" :key="n" class="projector"><i /></div>
    <span
      v-for="n in 22"
      :key="n"
      :style="{
        left: ((n * 37) % 99) + '%',
        bottom: ((n * 17) % 58) + '%',
        animationDelay: -n * 0.63 + 's',
        animationDuration: 3 + (n % 5) + 's',
      }"
    />
  </div>
</template>
