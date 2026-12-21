import { describe, expect, it } from 'vitest'
import { buildCreateOrderPayload } from '@/components/payment/paymentFlow'
import { parseWechatResumeRoute } from '@/views/user/paymentWechatResume'

describe('shop checkout', () => {
  it('passes the selected product and quote to the existing order endpoint', () => {
    const payload = buildCreateOrderPayload({
      orderType: 'shop', planId: 31, amount: 12.5, paymentType: 'alipay',
      origin: 'https://example.com', isMobile: false, isWechatBrowser: false,
    })
    expect(payload).toMatchObject({order_type:'shop', plan_id:31, amount:12.5})
  })
  it('keeps a product separate from subscription plans after WeChat authorization', () => {
    const resume = parseWechatResumeRoute({
      wechat_resume_token:'fixture', order_type:'shop', plan_id:'31',
    }, [], 0)
    expect(resume).toMatchObject({orderType:'shop', planId:31})
  })
})
