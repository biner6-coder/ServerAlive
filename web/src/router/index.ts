import { createRouter, createWebHistory } from 'vue-router'
import { defineComponent, h } from 'vue'

const PlaceholderView = defineComponent({
  name: 'PlaceholderView',
  setup() {
    return () => h('div', { class: 'p-8 text-emerald-400 font-semibold' }, 'ServerAlive Ready')
  },
})

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/:pathMatch(.*)*', component: PlaceholderView },
  ],
})
