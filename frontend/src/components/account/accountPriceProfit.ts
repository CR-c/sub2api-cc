export interface AccountPriceProfitConfig {
  purchaseYuanPerUsd: number
  saleYuanPerUsd: number
}

export const DEFAULT_ACCOUNT_PRICE_PROFIT_CONFIG: AccountPriceProfitConfig = {
  purchaseYuanPerUsd: 0,
  saleYuanPerUsd: 0
}

export function normalizePriceProfitNumber(value: unknown, fallback = 0): number {
  const numeric = typeof value === 'number' ? value : Number(value)
  if (!Number.isFinite(numeric) || numeric < 0) return fallback
  return numeric
}

export function normalizeAccountPriceProfitConfig(
  value?: Partial<AccountPriceProfitConfig> | null
): AccountPriceProfitConfig {
  const legacyValue = value as (Partial<AccountPriceProfitConfig> & {
    purchase?: { input?: unknown }
    saleBase?: { input?: unknown }
    saleMultiplier?: unknown
  }) | null | undefined
  const legacySaleBase = normalizePriceProfitNumber(legacyValue?.saleBase?.input)
  const legacySaleMultiplier = normalizePriceProfitNumber(legacyValue?.saleMultiplier, 1)

  return {
    purchaseYuanPerUsd: normalizePriceProfitNumber(
      value?.purchaseYuanPerUsd,
      normalizePriceProfitNumber(
        legacyValue?.purchase?.input,
        DEFAULT_ACCOUNT_PRICE_PROFIT_CONFIG.purchaseYuanPerUsd
      )
    ),
    saleYuanPerUsd: normalizePriceProfitNumber(
      value?.saleYuanPerUsd,
      legacySaleBase * legacySaleMultiplier
    )
  }
}
