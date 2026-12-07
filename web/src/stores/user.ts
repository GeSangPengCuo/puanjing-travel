import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import type { UserInfo } from '../types'

const TOKEN_KEY = 'puanjing_token'
const USER_KEY = 'puanjing_user'

function readUser(): UserInfo | null {
  try {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? (JSON.parse(raw) as UserInfo) : null
  } catch {
    return null
  }
}

export const useUserStore = defineStore('user', () => {
  const token = ref<string>(localStorage.getItem(TOKEN_KEY) || '')
  const user = ref<UserInfo | null>(readUser())
  const isLoggedIn = computed(() => token.value !== '')

  function setLogin(tokenValue: string, userInfo: UserInfo) {
    token.value = tokenValue
    user.value = userInfo
    localStorage.setItem(TOKEN_KEY, tokenValue)
    localStorage.setItem(USER_KEY, JSON.stringify(userInfo))
  }

  function clear() {
    token.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
  }

  return { token, user, isLoggedIn, setLogin, clear }
})