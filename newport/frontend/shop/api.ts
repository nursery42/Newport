import { apiClient } from '@/api/client'

export interface Product {
  id: number
  name: string
  description: string
  currency: 'CNY' | 'USD'
  cents: number
  active: boolean
  stock: number
}

export interface Sale extends Pick<Product, 'name' | 'id' | 'cents' | 'currency'> {
  number: string
  status: string
  created: string
  paid: boolean
  delivered: boolean
}

export function price(product: Pick<Product,'cents'|'currency'>) {
  return new Intl.NumberFormat('zh-CN', {style:'currency', currency:product.currency}).format(product.cents/100)
}

function path(admin: boolean) {
  return admin ? '/admin/payment/shop' : '/payment/shop'
}

export const shop = {
  products: (admin = false) => apiClient.get<Product[]>(path(admin)+'/products'),
  save: (product: Product) => apiClient.post(path(true)+'/products', product),
  stock: (id: number, items: string[]) => apiClient.post<{added:number}>(path(true)+'/stock', {id, items}),
  orders: (admin: boolean, before = 0) => apiClient.get<Sale[]>(path(admin)+'/orders', {params:{before}}),
  reveal: (id: number) => apiClient.post<{content:string}>(path(false)+'/orders/'+id+'/reveal'),
  retry: (id: number) => apiClient.post('/admin/payment/orders/'+id+'/retry'),
}
