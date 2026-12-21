export function clientEndpoint(base: string, client: 'codex' | 'claude' | 'openai') {
  const root = base.trim().replace(/\/+$/, '').replace(/\/v1$/, '')
  return client === 'claude' ? root : root + '/v1'
}
