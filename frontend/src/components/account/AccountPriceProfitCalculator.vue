<template>
  <section
    class="rounded-lg border border-gray-200 bg-gray-50/70 p-4 dark:border-dark-600 dark:bg-dark-800/60"
    data-testid="account-price-profit-calculator"
  >
    <div class="mb-4 flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
      <div>
        <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100">汇率成本与利润测算</h3>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
          按每消耗 1 美刀录入真实进货人民币和销售人民币，利润不再区分输入/输出模型单价。
        </p>
      </div>
    </div>

    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class="input-label text-xs">进货人民币 / 1 美刀</label>
        <input
          :value="inputValues.purchaseYuanPerUsd"
          type="number"
          min="0"
          step="0.0001"
          class="input"
          data-testid="price-profit-purchase-yuan-per-usd"
          @focus="editingField = 'purchaseYuanPerUsd'"
          @input="updateNumber('purchaseYuanPerUsd', $event)"
          @blur="finishEditing('purchaseYuanPerUsd')"
        />
      </div>
      <div>
        <label class="input-label text-xs">销售人民币 / 1 美刀</label>
        <input
          :value="inputValues.saleYuanPerUsd"
          type="number"
          min="0"
          step="0.0001"
          class="input"
          data-testid="price-profit-sale-yuan-per-usd"
          @focus="editingField = 'saleYuanPerUsd'"
          @input="updateNumber('saleYuanPerUsd', $event)"
          @blur="finishEditing('saleYuanPerUsd')"
        />
      </div>
    </div>

    <div class="mt-4 grid gap-3 rounded-md border border-gray-200 bg-white p-3 text-sm dark:border-dark-600 dark:bg-dark-900 sm:grid-cols-3">
      <div>
        <p class="text-xs text-gray-500 dark:text-gray-400">每 1 元利润</p>
        <p
          class="mt-1 font-semibold"
          :class="summary.profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-600 dark:text-red-400'"
          data-testid="price-profit-profit-per-usd"
        >
          {{ formatYuan(summary.profit) }}
        </p>
      </div>
      <div>
        <p class="text-xs text-gray-500 dark:text-gray-400">利润率</p>
        <p
          class="mt-1 font-semibold"
          :class="summary.profit >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-600 dark:text-red-400'"
          data-testid="price-profit-margin"
        >
          {{ formatPercent(summary.margin) }}
        </p>
      </div>
      <div>
        <p class="text-xs text-gray-500 dark:text-gray-400">测算口径</p>
        <p class="mt-1 text-gray-700 dark:text-gray-200">消耗 1 美刀</p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import {
  normalizeAccountPriceProfitConfig,
  normalizePriceProfitNumber,
  type AccountPriceProfitConfig
} from './accountPriceProfit'

const props = defineProps<{
  modelValue?: Partial<AccountPriceProfitConfig> | null
}>()

const emit = defineEmits<{
  'update:modelValue': [value: AccountPriceProfitConfig]
}>()

const draft = computed<AccountPriceProfitConfig>(() => normalizeAccountPriceProfitConfig(props.modelValue))
const inputValues = reactive<Record<keyof AccountPriceProfitConfig, string>>({
  purchaseYuanPerUsd: formatInputNumber(draft.value.purchaseYuanPerUsd),
  saleYuanPerUsd: formatInputNumber(draft.value.saleYuanPerUsd)
})
const editingField = ref<keyof AccountPriceProfitConfig | null>(null)

const summary = computed(() => {
  const profit = draft.value.saleYuanPerUsd - draft.value.purchaseYuanPerUsd
  return {
    profit,
    margin: profit
  }
})

function getEventValue(event: Event): string {
  return event.target instanceof HTMLInputElement ? event.target.value : ''
}

function updateNumber(field: keyof AccountPriceProfitConfig, event: Event) {
  const value = getEventValue(event)
  inputValues[field] = value
  emit('update:modelValue', {
    ...draft.value,
    [field]: normalizePriceProfitNumber(value)
  })
}

function finishEditing(field: keyof AccountPriceProfitConfig) {
  editingField.value = null
  inputValues[field] = formatInputNumber(draft.value[field])
}

function formatInputNumber(value: number): string {
  return value > 0 ? String(value) : ''
}

function formatYuan(value: number): string {
  const absValue = Math.abs(value)
  const digits = absValue > 0 && absValue < 0.01 ? 6 : 4
  return `¥${value.toFixed(digits).replace(/\.?0+$/, '')}`
}

function formatPercent(value: number): string {
  return `${(value * 100).toFixed(2)}%`
}

watch(draft, (next) => {
  ;(Object.keys(inputValues) as Array<keyof AccountPriceProfitConfig>).forEach((field) => {
    if (editingField.value === field) return
    inputValues[field] = formatInputNumber(next[field])
  })
}, { immediate: true })
</script>
