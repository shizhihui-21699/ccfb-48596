// 后端 API 封装。开发时由 Vite 代理 /api 到 Go 的 8080；生产时同源。
async function request(path, options = {}) {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  let data = null
  try {
    data = await res.json()
  } catch {
    throw new Error(`服务返回了无法解析的响应（HTTP ${res.status}）`)
  }
  if (!res.ok) {
    throw new Error(data?.error || `请求失败（HTTP ${res.status}）`)
  }
  return data
}

export function fetchCatalog() {
  return request('/api/catalog')
}

export function fetchPlan(payload) {
  return request('/api/plan', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}
