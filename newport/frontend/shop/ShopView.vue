<template>
  <AppLayout>
    <div class="shop">
      <header class="shop-heading">
        <div>
          <div class="shop-label">NEWPORT / STORE</div>
          <h2>{{ admin ? '商城管理' : '账号商城' }}</h2>
        </div>
        <div class="shop-actions">
          <button class="btn btn-secondary" :disabled="busy" @click="load()">刷新</button>
          <button v-if="admin" class="btn btn-primary" @click="edit()">新增商品</button>
        </div>
      </header>
      <nav class="shop-nav">
        <button :aria-pressed="!orders" @click="tab(false)">{{ admin ? '商品与库存' : '全部商品' }}</button>
        <button :aria-pressed="orders" @click="tab(true)">{{ admin ? '发货记录' : '我的购买' }}</button>
      </nav>
      <p v-if="!enabled" class="shop-banner">{{ admin ? '在线支付尚未开启。可先准备商品和库存，再到支付设置配置渠道。' : '商城暂未开放支付，已购商品仍可领取。' }}</p>
      <p v-if="error" class="shop-banner" role="alert">{{ error }}</p>
      <p v-if="loading" class="shop-empty">正在加载…</p>
      <template v-else-if="orders">
        <div v-if="!sales.length && !error" class="card shop-empty">
          <h3>{{ admin ? '还没有商城订单' : '还没有购买记录' }}</h3>
          <p>付款成功后，系统会自动分配账号并在这里显示发货状态。</p>
        </div>
        <article v-for="a in sales" :key="a.id" class="card shop-sale">
          <div class="shop-row">
            <div>
              <small>{{ new Date(a.created).toLocaleString() }} · {{ a.number }}</small>
              <h3>{{ a.name }}</h3>
              <span>{{ price(a) }} · {{ status(a) }}</span>
            </div>
            <button v-if="!admin && a.delivered && a.status === 'COMPLETED'" class="btn btn-primary" :disabled="busy" @click="reveal(a.id)">{{ secret?.id === a.id ? '隐藏' : '查看发货内容' }}</button>
            <button v-if="admin && a.paid && !a.delivered && ['PAID','FAILED'].includes(a.status)" class="btn btn-primary" :disabled="busy" @click="retry(a.id)">重试发货</button>
            <router-link v-if="!admin && a.status === 'PENDING'" class="btn btn-secondary" to="/orders">管理订单</router-link>
          </div>
          <div v-if="secret?.id === a.id" class="shop-reveal">
            <p>请妥善保存，勿与他人共享。60 秒后自动隐藏。</p>
            <pre>{{ secret.content }}</pre>
            <button class="btn btn-secondary" @click="copyToClipboard(secret.content)">复制</button>
          </div>
        </article>
        <button v-if="more" class="btn btn-secondary" :disabled="busy" @click="load(true)">加载更多</button>
      </template>
      <template v-else>
        <div v-if="!products.length && !error" class="card shop-empty">
          <h3>{{ admin ? '创建第一件商品' : '暂时没有上架的商品' }}</h3>
          <p>{{ admin ? '填写商品信息，导入可交付的账号，再将商品上架。' : '购买成功后，可在「我的购买」中查看账号。' }}</p>
        </div>
        <div class="shop-catalog">
          <article v-for="p in products" :key="p.id" class="card shop-product">
            <div class="shop-row">
              <span class="shop-tag">{{ admin && !p.active ? '已下架' : '自动发货' }}</span>
              <small>{{ p.stock ? '库存 '+p.stock : '已售罄' }}</small>
            </div>
            <h3>{{ p.name }}</h3>
            <p>{{ p.description }}</p>
            <div class="shop-row">
              <strong>{{ price(p) }}</strong>
              <div v-if="admin" class="shop-actions">
                <button class="btn btn-secondary" @click="edit(p)">编辑</button>
                <button class="btn btn-primary" @click="stockFor=p; batch=''">导入库存</button>
              </div>
              <router-link v-else-if="p.stock && enabled" class="btn btn-primary" :to="{path:'/shop/checkout/'+p.id}">立即购买</router-link>
              <button v-else disabled class="btn btn-secondary">{{ p.stock ? '暂停购买' : '已售罄' }}</button>
            </div>
          </article>
        </div>
      </template>
      <BaseDialog :show="!!draft" :title="draft?.id ? '编辑商品' : '新增商品'" @close="draft=null">
        <form v-if="draft" class="shop-form" @submit.prevent="save">
          <label>商品名称<input v-model.trim="draft.name" required maxlength="100" class="input" /></label>
          <label>商品说明<textarea v-model="draft.description" class="input" maxlength="1500" rows="4" placeholder="写明权益、有效期和使用方式，勿填入账号密码"></textarea></label>
          <div class="shop-row">
            <label>售价<input v-model.number="amount" required type="number" min="0.01" max="1000000" step="0.01" class="input" /></label>
            <label>支付币种<select v-model="draft.currency" class="input"><option>CNY</option><option>USD</option></select></label>
          </div>
          <label><input v-model="draft.active" type="checkbox" /> 上架销售</label>
          <button class="btn btn-primary" :disabled="busy">保存商品</button>
        </form>
      </BaseDialog>
      <BaseDialog :show="!!stockFor" title="导入库存" @close="clearBatch">
        <form v-if="stockFor" class="shop-form" @submit.prevent="addStock">
          <strong>{{ stockFor.name }}</strong>
          <p>仅导入有权销售的账号或激活码。每行是一个订单的完整发货内容，最多 200 行。完全相同的内容会自动跳过。</p>
          <textarea v-model="batch" required autocomplete="off" spellcheck="false" class="input" rows="7" placeholder="账号、初始密码或激活链接"></textarea>
          <button class="btn btn-primary" :disabled="busy || !batch.trim()">加密入库</button>
        </form>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores'
import { useClipboard } from '@/composables/useClipboard'
import { shop, price, type Product, type Sale } from './api'
import './shop.css'

const app = useAppStore()
const route = useRoute()
const router = useRouter()
const admin = computed(() => route.path === '/admin/shop')
const orders = computed(() => route.query.tab === 'orders')
const enabled = computed(() => app.cachedPublicSettings?.payment_enabled)
const loading = ref(false)
const busy = ref(false)
const more = ref(false)
const error = ref('')
const products = ref<Product[]>([])
const sales = ref<Sale[]>([])
const draft = ref<Product|null>(null)
const amount = ref(0)
const stockFor = ref<Product|null>(null)
const batch = ref('')
const secret = ref<{id:number; content:string}|null>(null)
const {copyToClipboard} = useClipboard()
let timer: ReturnType<typeof setTimeout> | undefined
let version = 0
function hide(){
  clearTimeout(timer)
  secret.value = null
}
function tab(showOrders:boolean){
  router.replace({path:route.path,query:showOrders?{tab:'orders'}:{}})
}
function status(s:Sale){
  if (s.paid && !s.delivered && ['PAID','FAILED','RECHARGING'].includes(s.status)) return '已付款，待发货'
  const labels: Record<string,string> = {PENDING:'待付款',COMPLETED:'已发货',EXPIRED:'已过期',CANCELLED:'已取消',FAILED:'支付失败',REFUNDED:'已退款',REFUNDING:'退款中',REFUND_PENDING:'退款处理中',PARTIALLY_REFUNDED:'已部分退款',REFUND_FAILED:'退款失败'}
  return labels[s.status] || s.status
}
function message(e:unknown){
  return (e as {message?:string})?.message || '操作失败，请稍后重试'
}
async function load(append=false){
  hide()
  const v = ++version
  busy.value = true
  loading.value = !append
  error.value = ''
  if(!append) { products.value=[]; sales.value=[]; more.value=false }
  try {
    if(orders.value){
      const res = await shop.orders(admin.value, append ? sales.value[sales.value.length-1]?.id : 0)
      if(v !== version) return
      sales.value.push(...res.data)
      more.value = res.data.length === 30
    }else{
      const res = await shop.products(admin.value)
      if(v === version) products.value = res.data
    }
  }catch(e){if(v === version) error.value = message(e)}
  finally{if(v === version){busy.value=false; loading.value=false}}
}
async function act(fn:()=>Promise<void>){
  if(busy.value) return
  busy.value=true
  try{await fn()}catch(e){app.showError(message(e))}finally{busy.value=false}
}
function edit(p?:Product){
  draft.value = p ? {...p} : {id:0,name:'',description:'',currency:'CNY',cents:0,stock:0,active:false}
  amount.value=draft.value.cents/100
}
function save(){
  const p=draft.value
  if(!p || !p.name.trim()) return
  act(async()=>{
    await shop.save({...p,cents:Math.round(amount.value*100)})
    draft.value=null
    app.showSuccess('商品已保存')
    await load()
  })
}
function clearBatch(){stockFor.value=null; batch.value=''}
function addStock(){
  const p=stockFor.value
  if(!p) return
  const items=batch.value.split(/\r?\n/).map(x=>x.trim()).filter(Boolean)
  act(async()=>{
    const {data}=await shop.stock(p.id,items)
    clearBatch()
    app.showSuccess('已入库 '+data.added+' 条，跳过重复 '+(items.length-data.added)+' 条')
    await load()
  })
}
function retry(id:number){
  act(async()=>{await shop.retry(id); await load()})
}
function reveal(id:number){
  const showing = secret.value?.id===id
  hide()
  if(showing) return
  const v=version
  act(async()=>{
    const {data}=await shop.reveal(id)
    if(v!==version)return
    secret.value={id,content:data.content}
    timer=setTimeout(hide,60000)
  })
}
watch(()=>route.fullPath,()=>{draft.value=null;clearBatch();load()},{immediate:true})
onBeforeUnmount(()=>{version++;hide();clearBatch()})
</script>
