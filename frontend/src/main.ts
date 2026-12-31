import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createWebHashHistory } from 'vue-router'
import App from './App.vue'
import Home from './views/Home.vue'
import Teams from './views/Teams.vue'
import Dual from './views/Dual.vue'
import Me from './views/Me.vue'
import Leaders from './views/Leaders.vue'
import './base.css'
import './pc.css'
import './desktop.css'
import './courtside.css'
const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/home', component: Home },
    { path: '/teams', component: Teams },
    { path: '/playoffs', component: Teams },
    { path: '/team/:id', component: Teams },
    { path: '/game/:id', component: () => import('./views/Match.vue') },
    { path: '/dual', component: Dual },
    { path: '/media', component: () => import('./views/Media.vue') },
    { path: '/me', component: Me },
    { path: '/leaders', component: Leaders },
    { path: '/player/:id', component: Leaders },
    { path: '/:other(.*)*', redirect: '/home' },
  ],
})
createApp(App).use(createPinia()).use(router).mount('#app')
