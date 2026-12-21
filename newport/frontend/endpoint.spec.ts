import { expect, it, describe } from 'vitest'
import { clientEndpoint } from './endpoint'

describe('Newport setup links', () => {
  it.each(['', '/', '/v1', '/v1/'])('preserves the deployment path and normalizes %s', suffix => {
    const base = 'https://example.com/gateway' + suffix
    expect(clientEndpoint(base, 'codex')).toEqual('https://example.com/gateway/v1')
    expect(clientEndpoint(base, 'openai')).toEqual('https://example.com/gateway/v1')
    expect(clientEndpoint(base, 'claude')).toEqual('https://example.com/gateway')
  })
})
