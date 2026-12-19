const BASE = '/api/v1'

export class ApiError extends Error {
  constructor(message, status) {
    super(message)
    this.status = status
  }
}

async function parseResponse(res) {
  const text = await res.text()
  let data = null
  if (text) {
    try { data = JSON.parse(text) } catch { data = text }
  }
  if (!res.ok) {
    const msg = (data && data.error) || (typeof data === 'string' && data) || `请求失败（${res.status}）`
    throw new ApiError(msg, res.status)
  }
  return data
}

async function request(path, options = {}) {
  const opts = { credentials: 'same-origin', ...options }
  if (opts.body !== undefined && !(opts.body instanceof FormData)) {
    opts.headers = { 'Content-Type': 'application/json', ...(opts.headers || {}) }
    if (typeof opts.body !== 'string') opts.body = JSON.stringify(opts.body)
  }
  let res
  try {
    res = await fetch(BASE + path, opts)
  } catch {
    throw new ApiError('网络连接失败，请稍后重试', 0)
  }
  return parseResponse(res)
}

async function requestForm(path, method, formData) {
  let res
  try {
    res = await fetch(BASE + path, { method, credentials: 'same-origin', body: formData })
  } catch {
    throw new ApiError('网络连接失败，请稍后重试', 0)
  }
  return parseResponse(res)
}

export const api = {
  get(path) { return request(path) },
  post(path, body) { return request(path, { method: 'POST', body: body ?? {} }) },
  put(path, body) { return request(path, { method: 'PUT', body: body ?? {} }) },
  del(path) { return request(path, { method: 'DELETE' }) },
  postForm(path, formData) { return requestForm(path, 'POST', formData) },
  putForm(path, formData) { return requestForm(path, 'PUT', formData) },
  upload(file) {
    const fd = new FormData()
    fd.append('file', file)
    return request('/admin/upload', { method: 'POST', body: fd })
  },
}
