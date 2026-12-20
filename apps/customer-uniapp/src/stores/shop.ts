import { defineStore } from 'pinia'
import type { PublicStore } from '../types'
import { readJSON, removeStorage, writeJSON } from '../utils/storage'

const STORE_KEY = 'doppio_selected_store'

export const useShopStore = defineStore('shop', {
  state: () => ({
    selectedStore: readJSON<PublicStore | null>(STORE_KEY, null),
  }),
  actions: {
    setStore(store: PublicStore) {
      this.selectedStore = store
      writeJSON(STORE_KEY, store)
    },
    clearStore() {
      this.selectedStore = null
      removeStorage(STORE_KEY)
    },
  },
})
