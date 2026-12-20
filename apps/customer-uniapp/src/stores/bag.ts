import { defineStore } from 'pinia'
import type { BagItem, FulfillmentMode } from '../types'
import { readJSON, readStorage, writeJSON, writeStorage } from '../utils/storage'

const BAG_KEY = 'doppio_bag'
const MODE_KEY = 'doppio_bag_mode'

const loadBag = (): BagItem[] => {
  const items = readJSON<BagItem[]>(BAG_KEY, [])
  if (!Array.isArray(items)) return []
  return items.map((item) => ({
    ...item,
    optionIds: Array.isArray(item.optionIds) ? item.optionIds : [],
  }))
}

export const useBagStore = defineStore('bag', {
  state: () => ({
    items: loadBag(),
    mode: (readStorage(MODE_KEY) === 'delivery' ? 'delivery' : 'pickup') as FulfillmentMode,
  }),
  getters: {
    totalQty: (state) => state.items.reduce((sum, item) => sum + item.qty, 0),
    isEmpty: (state) => state.items.length === 0,
    subtotalCents: (state) => state.items.reduce((sum, item) => sum + item.priceCents * item.qty, 0),
  },
  actions: {
    persist() {
      writeJSON(BAG_KEY, this.items)
    },
    setMode(mode: FulfillmentMode) {
      this.mode = mode
      writeStorage(MODE_KEY, mode)
    },
    addItem(item: BagItem) {
      const existing = this.items.find(
        (entry) => entry.productId === item.productId && entry.spec === item.spec,
      )
      if (existing) {
        existing.qty += item.qty
      } else {
        this.items.push({ ...item, optionIds: [...item.optionIds] })
      }
      this.persist()
    },
    increment(index: number) {
      const item = this.items[index]
      if (!item) return
      item.qty += 1
      this.persist()
    },
    decrement(index: number) {
      const item = this.items[index]
      if (!item) return
      if (item.qty <= 1) {
        this.items.splice(index, 1)
      } else {
        item.qty -= 1
      }
      this.persist()
    },
    remove(index: number) {
      if (index < 0 || index >= this.items.length) return
      this.items.splice(index, 1)
      this.persist()
    },
    replaceItems(items: BagItem[]) {
      this.items = items
      this.persist()
    },
    clear() {
      this.items = []
      this.persist()
    },
  },
})
