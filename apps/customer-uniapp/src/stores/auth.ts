import { defineStore } from 'pinia'
import { customerLogin, fetchCustomerProfile, sendSMSCode } from '../api'
import type { Customer } from '../types'
import { readJSON, readStorage, removeStorage, writeJSON, writeStorage } from '../utils/storage'

const TOKEN_KEY = 'doppio_customer_token'
const CUSTOMER_KEY = 'doppio_customer'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: readStorage(TOKEN_KEY),
    customer: readJSON<Customer | null>(CUSTOMER_KEY, null),
  }),
  getters: {
    isLoggedIn: (state) => Boolean(state.token),
  },
  actions: {
    async sendCode(phone: string) {
      return sendSMSCode(phone)
    },
    async login(phone: string, code: string) {
      const result = await customerLogin(phone, code)
      this.token = result.token
      this.customer = result.customer
      writeStorage(TOKEN_KEY, result.token)
      writeJSON(CUSTOMER_KEY, result.customer)
      return result.customer
    },
    async refreshProfile() {
      if (!this.token) return null
      try {
        const customer = await fetchCustomerProfile(this.token)
        this.customer = customer
        writeJSON(CUSTOMER_KEY, customer)
        return customer
      } catch {
        this.logout()
        return null
      }
    },
    logout() {
      this.token = ''
      this.customer = null
      removeStorage(TOKEN_KEY)
      removeStorage(CUSTOMER_KEY)
    },
  },
})
