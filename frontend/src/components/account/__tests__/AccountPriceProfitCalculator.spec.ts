import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import AccountPriceProfitCalculator from '../AccountPriceProfitCalculator.vue'

describe('AccountPriceProfitCalculator', () => {
  it('calculates profit from purchase and sale yuan per consumed USD', () => {
    const wrapper = mount(AccountPriceProfitCalculator, {
      props: {
        modelValue: {
          purchaseYuanPerUsd: 0.062 * 2.8,
          saleYuanPerUsd: 0.2
        }
      }
    })

    expect(wrapper.get('[data-testid="price-profit-profit-per-usd"]').text()).toBe('¥0.0264')
    expect(wrapper.get('[data-testid="price-profit-margin"]').text()).toBe('2.64%')
  })

  it('emits normalized calculator config when inputs change', async () => {
    const wrapper = mount(AccountPriceProfitCalculator, {
      props: {
        modelValue: {
          purchaseYuanPerUsd: 0.1736,
          saleYuanPerUsd: 0.2
        }
      }
    })

    await wrapper.get('[data-testid="price-profit-purchase-yuan-per-usd"]').setValue('0.18')
    await wrapper.setProps({
      modelValue: wrapper.emitted('update:modelValue')?.at(-1)?.[0]
    })
    await wrapper.get('[data-testid="price-profit-sale-yuan-per-usd"]').setValue('0.22')

    const emitted = wrapper.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    expect(emitted?.at(-1)?.[0]).toMatchObject({
      purchaseYuanPerUsd: 0.18,
      saleYuanPerUsd: 0.22
    })
  })

  it('keeps decimal zeroes while typing purchase rate values', async () => {
    const wrapper = mount(AccountPriceProfitCalculator, {
      props: {
        modelValue: {
          purchaseYuanPerUsd: 0,
          saleYuanPerUsd: 0.2
        }
      }
    })
    const input = wrapper.get('[data-testid="price-profit-purchase-yuan-per-usd"]')

    await input.trigger('focus')
    await input.setValue('0.20')
    await wrapper.setProps({
      modelValue: wrapper.emitted('update:modelValue')?.at(-1)?.[0]
    })

    expect((input.element as HTMLInputElement).value).toBe('0.20')

    await input.setValue('0.2046')
    await wrapper.setProps({
      modelValue: wrapper.emitted('update:modelValue')?.at(-1)?.[0]
    })

    expect((input.element as HTMLInputElement).value).toBe('0.2046')
    expect(wrapper.emitted('update:modelValue')?.at(-1)?.[0]).toMatchObject({
      purchaseYuanPerUsd: 0.2046
    })
  })

  it('normalizes legacy per-token config to the new exchange-rate fields', () => {
    const wrapper = mount(AccountPriceProfitCalculator, {
      props: {
        modelValue: {
          purchase: { input: 0.1736 },
          saleBase: { input: 1 },
          saleMultiplier: 0.2
        }
      }
    })

    expect((wrapper.get('[data-testid="price-profit-purchase-yuan-per-usd"]').element as HTMLInputElement).value).toBe('0.1736')
    expect((wrapper.get('[data-testid="price-profit-sale-yuan-per-usd"]').element as HTMLInputElement).value).toBe('0.2')
  })
})
