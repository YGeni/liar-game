<script setup>
import { computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from './store/user'
import Toast from './components/Toast.vue'

const store = useUserStore()
const router = useRouter()

const isLoggedIn = computed(() => !!store.state.user)
const roleText = computed(() =>
  store.state.user?.role === 'administrator' ? '管理员' : '普通玩家'
)

function logout() {
  store.logout()
  router.push('/login')
}

onMounted(() => {
  // 恢复本地会话（注册即登录 / 登录后 token 存 localStorage）
  store.restore()
  if (!store.state.user) router.push('/login')
})
</script>

<template>
  <div class="bg-scene">
    <div class="lamp lamp-l"></div>
    <div class="lamp lamp-r"></div>
    <div class="smoke"></div>
  </div>

  <header class="topbar">
    <div class="brand">
      <span class="brand-icon">🃏</span>
      <h1>骗子酒馆 <small>Liar's Bar</small></h1>
    </div>
    <div v-if="isLoggedIn" class="topbar-user">
      <span class="user-chip">
        <span>{{ store.state.user.nickname }}</span>
        <span class="role-badge" :class="{ admin: store.state.user.role === 'administrator' }">{{ roleText }}</span>
      </span>
      <button class="btn ghost sm" @click="logout">退出登录</button>
    </div>
  </header>

  <main class="stage">
    <router-view />
  </main>

  <Toast />
</template>
