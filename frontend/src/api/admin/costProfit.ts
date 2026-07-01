import { apiClient } from '../client'
import type { Account, AccountPlatform, AccountType } from '@/types'

export interface AccountCostProfitSummary {
  account_id: number
  requests: number
  total_input_tokens: number
  total_output_tokens: number
  total_cache_creation_tokens: number
  total_cache_read_tokens: number
  total_tokens: number
  total_actual_cost: number
  total_account_cost: number
  total_profit: number
  profit_margin: number
  average_actual_cost_per_request: number
  average_account_cost_per_request: number
}

export interface AccountCostProfitRow {
  account: Account
  summary: AccountCostProfitSummary
}

export interface CostProfitTotals {
  requests: number
  total_tokens: number
  total_actual_cost: number
  total_account_cost: number
  total_profit: number
  profit_margin: number
}

export interface AccountCostProfitResponse {
  items: AccountCostProfitRow[]
  total: number
  page: number
  page_size: number
  pages: number
  page_totals: CostProfitTotals
  totals: CostProfitTotals
}

export interface AccountCostProfitQueryParams {
  page?: number
  page_size?: number
  platform?: AccountPlatform | string
  type?: AccountType | string
  status?: string
  group?: string | number
  group_id?: string | number
  privacy_mode?: string
  search?: string
  model?: string
  billing_mode?: string
  start_date?: string
  end_date?: string
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export async function listAccountCostProfit(
  params: AccountCostProfitQueryParams,
  options?: { signal?: AbortSignal }
): Promise<AccountCostProfitResponse> {
  const { data } = await apiClient.get<AccountCostProfitResponse>('/admin/usage/cost-profit/accounts', {
    params,
    signal: options?.signal
  })
  return data
}

export const costProfitAPI = {
  listAccountCostProfit
}

export default costProfitAPI
