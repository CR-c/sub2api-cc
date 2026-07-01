<template>
  <AppLayout>
    <div class="space-y-5">
      <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white">
            {{ t('admin.costProfit.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            {{ t('admin.costProfit.description') }}
          </p>
        </div>
        <button class="btn btn-secondary inline-flex items-center gap-2" :disabled="loading" @click="refresh">
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
          <span>{{ t('common.refresh') }}</span>
        </button>
      </div>

      <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-5">
        <div v-for="card in summaryCards" :key="card.key" class="card p-4">
          <p class="text-xs font-medium text-gray-500 dark:text-gray-400">{{ card.label }}</p>
          <p class="mt-2 text-2xl font-semibold text-gray-900 dark:text-white">{{ card.value }}</p>
          <p v-if="card.hint" class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ card.hint }}</p>
        </div>
      </div>

      <div class="card p-4">
        <div class="grid gap-3 lg:grid-cols-[minmax(14rem,1fr)_repeat(4,minmax(9rem,12rem))_auto] lg:items-end">
          <div>
            <label class="input-label">{{ t('admin.costProfit.searchAccount') }}</label>
            <input
              v-model.trim="filters.search"
              class="input"
              type="search"
              :placeholder="t('admin.costProfit.searchPlaceholder')"
              @keyup.enter="applyFilters"
            />
          </div>
          <div>
            <label class="input-label">{{ t('admin.costProfit.platform') }}</label>
            <select v-model="filters.platform" class="input" @change="applyFilters">
              <option value="">{{ t('admin.costProfit.allPlatforms') }}</option>
              <option value="anthropic">Anthropic</option>
              <option value="openai">OpenAI</option>
              <option value="gemini">Gemini</option>
              <option value="antigravity">Antigravity</option>
            </select>
          </div>
          <div>
            <label class="input-label">{{ t('admin.costProfit.status') }}</label>
            <select v-model="filters.status" class="input" @change="applyFilters">
              <option value="">{{ t('admin.costProfit.allStatuses') }}</option>
              <option value="active">{{ t('admin.accounts.status.active') }}</option>
              <option value="inactive">{{ t('admin.accounts.status.inactive') }}</option>
              <option value="error">{{ t('admin.accounts.status.error') }}</option>
            </select>
          </div>
          <div>
            <label class="input-label">{{ t('admin.costProfit.group') }}</label>
            <select v-model="filters.group" class="input" @change="applyFilters">
              <option value="">{{ t('admin.costProfit.allGroups') }}</option>
              <option v-for="group in groups" :key="group.id" :value="String(group.id)">
                {{ group.name }}
              </option>
            </select>
          </div>
          <div>
            <label class="input-label">{{ t('usage.model') }}</label>
            <input
              v-model.trim="filters.model"
              class="input"
              type="search"
              placeholder="glm-5.2"
              @keyup.enter="applyFilters"
            />
          </div>
          <div class="flex gap-2">
            <button class="btn btn-primary" @click="applyFilters">
              {{ t('common.search') }}
            </button>
            <button class="btn btn-secondary" @click="resetFilters">
              {{ t('common.reset') }}
            </button>
          </div>
        </div>
        <div class="mt-4 flex flex-wrap items-center gap-3">
          <span class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('admin.dashboard.timeRange') }}</span>
          <DateRangePicker
            v-model:start-date="dateRange.start"
            v-model:end-date="dateRange.end"
            @change="onDateRangeChange"
          />
        </div>
      </div>

      <div class="grid gap-5 xl:grid-cols-[minmax(0,1fr)_28rem]">
        <div class="card overflow-hidden">
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
              <thead class="bg-gray-50 text-left text-xs font-medium uppercase tracking-wide text-gray-500 dark:bg-dark-800 dark:text-gray-400">
                <tr>
                  <th class="px-4 py-3">{{ t('admin.costProfit.account') }}</th>
                  <th class="px-4 py-3">{{ t('admin.costProfit.requests') }}</th>
                  <th class="px-4 py-3">{{ t('admin.costProfit.revenue') }}</th>
                  <th class="px-4 py-3">{{ t('admin.costProfit.cost') }}</th>
                  <th class="px-4 py-3">{{ t('admin.costProfit.realizedProfit') }}</th>
                  <th class="px-4 py-3">{{ t('admin.costProfit.margin') }}</th>
                  <th class="px-4 py-3">{{ t('admin.costProfit.exchangeRate') }}</th>
                  <th class="px-4 py-3">{{ t('common.actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 bg-white dark:divide-dark-700 dark:bg-dark-900">
                <tr v-if="loading">
                  <td colspan="8" class="px-4 py-10 text-center text-gray-500 dark:text-gray-400">
                    {{ t('common.loading') }}...
                  </td>
                </tr>
                <tr v-else-if="rows.length === 0">
                  <td colspan="8" class="px-4 py-10 text-center text-gray-500 dark:text-gray-400">
                    {{ t('admin.costProfit.empty') }}
                  </td>
                </tr>
                <tr
                  v-for="row in rows"
                  v-else
                  :key="row.account.id"
                  class="hover:bg-gray-50 dark:hover:bg-dark-800"
                  :class="{ 'bg-primary-50/60 dark:bg-primary-900/20': selectedAccount?.id === row.account.id }"
                >
                  <td class="px-4 py-3">
                    <div class="flex min-w-56 flex-col">
                      <span class="font-medium text-gray-900 dark:text-white">{{ row.account.name }}</span>
                      <span class="text-xs text-gray-500 dark:text-gray-400">
                        #{{ row.account.id }} · {{ row.account.platform }} / {{ row.account.type }}
                      </span>
                    </div>
                  </td>
                  <td class="px-4 py-3 text-gray-700 dark:text-gray-200">
                    <div>{{ formatInteger(row.summary.requests) }}</div>
                    <div class="text-xs text-gray-500">{{ formatTokens(row.summary.total_tokens) }}</div>
                  </td>
                  <td class="px-4 py-3 font-medium text-gray-900 dark:text-white">
                    {{ formatUsd(row.summary.total_actual_cost) }}
                  </td>
                  <td class="px-4 py-3 text-gray-700 dark:text-gray-200">
                    {{ formatYuan(row.summary.total_account_cost) }}
                  </td>
                  <td class="px-4 py-3 font-semibold" :class="profitClass(row.summary.total_profit)">
                    {{ formatYuan(row.summary.total_profit) }}
                  </td>
                  <td class="px-4 py-3" :class="profitClass(row.summary.total_profit)">
                    {{ formatPercent(row.summary.profit_margin) }}
                  </td>
                  <td class="px-4 py-3 text-xs text-gray-600 dark:text-gray-300">
                    <div>{{ t('admin.costProfit.purchaseShort') }} {{ exchangeRateLabel(row.account, 'purchaseYuanPerUsd') }}</div>
                    <div>{{ t('admin.costProfit.saleShort') }} {{ exchangeRateLabel(row.account, 'saleYuanPerUsd') }}</div>
                  </td>
                  <td class="px-4 py-3">
                    <button class="btn btn-secondary btn-sm" @click="selectRow(row)">
                      {{ t('admin.costProfit.editPrices') }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <Pagination
            v-if="pagination.total > 0"
            :page="pagination.page"
            :page-size="pagination.page_size"
            :total="pagination.total"
            @update:page="handlePageChange"
            @update:pageSize="handlePageSizeChange"
          />
        </div>

        <aside class="space-y-4">
          <div class="card p-4">
            <div class="flex items-start justify-between gap-3">
              <div>
                <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                  {{ selectedAccount ? selectedAccount.name : t('admin.costProfit.calculatorTitle') }}
                </h2>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                  {{ selectedAccount ? t('admin.costProfit.calculatorAccountHint', { id: selectedAccount.id }) : t('admin.costProfit.selectAccountHint') }}
                </p>
              </div>
            </div>
            <div v-if="selectedAccount" class="mt-4 space-y-4">
              <AccountPriceProfitCalculator v-model="priceProfitConfig" />
              <button
                class="btn btn-primary inline-flex w-full items-center justify-center gap-2"
                :disabled="saving"
                data-testid="save-cost-profit-config"
                @click="saveSelectedAccountConfig"
              >
                <Icon name="check" size="sm" />
                <span>{{ saving ? t('common.saving') : t('admin.costProfit.savePrices') }}</span>
              </button>
            </div>
            <div v-else class="mt-4 rounded-lg border border-dashed border-gray-200 p-6 text-center text-sm text-gray-500 dark:border-dark-600 dark:text-gray-400">
              {{ t('admin.costProfit.emptySelection') }}
            </div>
          </div>
        </aside>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { Account, AdminGroup } from '@/types'
import type { AccountCostProfitRow, CostProfitTotals } from '@/api/admin/costProfit'
import AppLayout from '@/components/layout/AppLayout.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Pagination from '@/components/common/Pagination.vue'
import Icon from '@/components/icons/Icon.vue'
import AccountPriceProfitCalculator from '@/components/account/AccountPriceProfitCalculator.vue'
import {
  normalizeAccountPriceProfitConfig,
  type AccountPriceProfitConfig
} from '@/components/account/accountPriceProfit'
import { useAppStore } from '@/stores/app'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'

const { t } = useI18n()
const appStore = useAppStore()

const formatLocalDate = (date: Date): string => {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const end = new Date()
const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)

const rows = ref<AccountCostProfitRow[]>([])
const groups = ref<AdminGroup[]>([])
const loading = ref(false)
const saving = ref(false)
const selectedAccount = ref<Account | null>(null)
const priceProfitConfig = ref<AccountPriceProfitConfig>(normalizeAccountPriceProfitConfig(null))
let abortController: AbortController | null = null

const filters = reactive({
  search: '',
  platform: '',
  status: '',
  group: '',
  model: ''
})

const dateRange = reactive({
  start: formatLocalDate(start),
  end: formatLocalDate(end)
})

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})

const totals = ref<CostProfitTotals>({
  requests: 0,
  total_tokens: 0,
  total_actual_cost: 0,
  total_account_cost: 0,
  total_profit: 0,
  profit_margin: 0
})

const summaryCards = computed(() => [
  {
    key: 'revenue',
    label: t('admin.costProfit.revenue'),
    value: formatUsd(totals.value.total_actual_cost),
    hint: t('admin.costProfit.revenueHint')
  },
  {
    key: 'cost',
    label: t('admin.costProfit.cost'),
    value: formatYuan(totals.value.total_account_cost),
    hint: t('admin.costProfit.costHint')
  },
  {
    key: 'profit',
    label: t('admin.costProfit.realizedProfit'),
    value: formatYuan(totals.value.total_profit),
    hint: t('admin.costProfit.profitHint')
  },
  {
    key: 'margin',
    label: t('admin.costProfit.margin'),
    value: formatPercent(totals.value.profit_margin),
    hint: t('admin.costProfit.marginHint')
  },
  {
    key: 'requests',
    label: t('admin.costProfit.requests'),
    value: formatInteger(totals.value.requests),
    hint: formatTokens(totals.value.total_tokens)
  }
])

function buildQuery() {
  return {
    page: pagination.page,
    page_size: pagination.page_size,
    search: filters.search || undefined,
    platform: filters.platform || undefined,
    status: filters.status || undefined,
    group: filters.group || undefined,
    group_id: filters.group || undefined,
    model: filters.model || undefined,
    start_date: dateRange.start,
    end_date: dateRange.end,
    sort_by: 'name',
    sort_order: 'asc' as const
  }
}

async function load() {
  abortController?.abort()
  abortController = new AbortController()
  loading.value = true
  try {
    const response = await adminAPI.costProfit.listAccountCostProfit(buildQuery(), {
      signal: abortController.signal
    })
    rows.value = response.items
    totals.value = response.totals
    pagination.total = response.total
    pagination.page = response.page
    pagination.page_size = response.page_size
    pagination.pages = response.pages
    if (selectedAccount.value) {
      const next = rows.value.find(row => row.account.id === selectedAccount.value?.id)
      if (next) syncSelectedAccount(next.account)
    }
  } catch (error: any) {
    if (error?.code !== 'ERR_CANCELED') {
      appStore.showError(t('admin.costProfit.loadFailed'))
    }
  } finally {
    loading.value = false
  }
}

async function loadGroups() {
  try {
    groups.value = await adminAPI.groups.getAll()
  } catch {
    groups.value = []
  }
}

function refresh() {
  load()
}

function applyFilters() {
  pagination.page = 1
  load()
}

function resetFilters() {
  filters.search = ''
  filters.platform = ''
  filters.status = ''
  filters.group = ''
  filters.model = ''
  applyFilters()
}

function onDateRangeChange() {
  applyFilters()
}

function handlePageChange(page: number) {
  pagination.page = page
  load()
}

function handlePageSizeChange(pageSize: number) {
  pagination.page_size = pageSize
  pagination.page = 1
  load()
}

function selectRow(row: AccountCostProfitRow) {
  syncSelectedAccount(row.account)
}

function syncSelectedAccount(account: Account) {
  selectedAccount.value = account
  priceProfitConfig.value = normalizeAccountPriceProfitConfig(
    account.extra?.price_profit_calculator as Partial<AccountPriceProfitConfig> | null | undefined
  )
}

async function saveSelectedAccountConfig() {
  if (!selectedAccount.value) return
  saving.value = true
  try {
    const current = selectedAccount.value
    const extra = {
      ...(current.extra ?? {}),
      price_profit_calculator: normalizeAccountPriceProfitConfig(priceProfitConfig.value)
    }
    const updated = await adminAPI.accounts.update(current.id, { extra })
    updateAccountLocally(updated)
    syncSelectedAccount(updated)
    appStore.showSuccess(t('admin.costProfit.saveSuccess'))
  } catch {
    appStore.showError(t('admin.costProfit.saveFailed'))
  } finally {
    saving.value = false
  }
}

function updateAccountLocally(updated: Account) {
  rows.value = rows.value.map(row => {
    if (row.account.id !== updated.id) return row
    return {
      ...row,
      account: {
        ...row.account,
        ...updated
      }
    }
  })
}

function exchangeRateLabel(account: Account, key: keyof AccountPriceProfitConfig): string {
  const config = normalizeAccountPriceProfitConfig(
    account.extra?.price_profit_calculator as Partial<AccountPriceProfitConfig> | null | undefined
  )
  const value = config[key]
  return value > 0 ? `¥${formatCompactNumber(value)}` : '-'
}

function profitClass(value: number): string {
  if (value > 0) return 'text-emerald-600 dark:text-emerald-400'
  if (value < 0) return 'text-red-600 dark:text-red-400'
  return 'text-gray-700 dark:text-gray-300'
}

function formatUsd(value: number): string {
  return `$${formatCompactNumber(value)}`
}

function formatYuan(value: number): string {
  return `¥${formatCompactNumber(value)}`
}

function formatCompactNumber(value: number): string {
  const digits = Math.abs(value) > 0 && Math.abs(value) < 0.01 ? 6 : 4
  return Number(value || 0).toFixed(digits).replace(/\.?0+$/, '')
}

function formatPercent(value: number): string {
  return `${((value || 0) * 100).toFixed(2)}%`
}

function formatInteger(value: number): string {
  return Math.round(value || 0).toLocaleString()
}

function formatTokens(value: number): string {
  if (!value) return '0 tokens'
  if (value >= 1_000_000) return `${formatCompactNumber(value / 1_000_000)}M tokens`
  if (value >= 1_000) return `${formatCompactNumber(value / 1_000)}K tokens`
  return `${formatInteger(value)} tokens`
}

onMounted(() => {
  load()
  loadGroups()
})
</script>
