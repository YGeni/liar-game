import { createRouter, createWebHistory } from 'vue-router'
import LoginView from '../views/LoginView.vue'
import LobbyView from '../views/LobbyView.vue'
import RoomView from '../views/RoomView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/lobby' },
    { path: '/login', name: 'login', component: LoginView, meta: { guest: true } },
    { path: '/lobby', name: 'lobby', component: LobbyView },
    { path: '/room/:roomId', name: 'room', component: RoomView }
  ]
})

// 全局守卫：未登录只能去登录页
router.beforeEach((to) => {
  const token = localStorage.getItem('liar_token')
  if (to.meta.guest && token) return { path: '/lobby' }
  if (!to.meta.guest && !token) return { path: '/login' }
  return true
})

export default router
