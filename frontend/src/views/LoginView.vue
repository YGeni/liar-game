<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '../store/user'
import { apiPost } from '../api'
import { toast } from '../components/Toast.vue'

const router = useRouter()
const store = useUserStore()

const tab = ref('login')
const loginForm = ref({ account: '', password: '' })
const regForm = ref({ account: '', nickname: '', password: '' })

async function onLogin() {
  try {
    const d = await apiPost('/login', {
      account: loginForm.value.account.trim(),
      password: loginForm.value.password
    })
    enter(d)
  } catch (e) {
    toast(e.message, true)
  }
}

async function onRegister() {
  try {
    const d = await apiPost('/register', {
      account: regForm.value.account.trim(),
      nickname: regForm.value.nickname.trim(),
      password: regForm.value.password
    })
    toast('注册成功，欢迎入座！')
    enter(d)
  } catch (e) {
    toast(e.message, true)
  }
}

function enter(u) {
  store.setUser(u)
  router.push('/lobby')
}
</script>

<template>
  <section class="view">
    <div class="auth-card">
      <div class="auth-tabs">
        <button class="tab" :class="{ active: tab === 'login' }" @click="tab = 'login'">登录</button>
        <button class="tab" :class="{ active: tab === 'register' }" @click="tab = 'register'">注册</button>
      </div>

      <form v-if="tab === 'login'" class="auth-form" @submit.prevent="onLogin">
        <label>账号</label>
        <input v-model="loginForm.account" type="text" placeholder="请输入账号" autocomplete="username" required>
        <label>密码</label>
        <input v-model="loginForm.password" type="password" placeholder="请输入密码" autocomplete="current-password" required>
        <button type="submit" class="btn primary block" style="margin-top: 26px">进入酒馆</button>
      </form>

      <form v-else class="auth-form" @submit.prevent="onRegister">
        <label>账号</label>
        <input v-model="regForm.account" type="text" placeholder="设置账号" autocomplete="username" required>
        <label>昵称</label>
        <input v-model="regForm.nickname" type="text" placeholder="酒馆里的名字" required>
        <label>密码</label>
        <input v-model="regForm.password" type="password" placeholder="设置密码" autocomplete="new-password" required>
        <button type="submit" class="btn primary block" style="margin-top: 26px">注册并进入</button>
      </form>
    </div>
  </section>
</template>
