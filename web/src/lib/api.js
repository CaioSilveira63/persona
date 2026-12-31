// Calls to the web API. The custom header is what the server requires to tell
// these calls apart from another site's.
export class ApiError extends Error {
  constructor(status, message) {
    super(message);
    this.status = status;
  }
}

let onSignedOut = () => {};
export const whenSignedOut = (fn) => (onSignedOut = fn);

/** Any call to the server; request adds the address of the web API. */
export async function call(method, url, body, { keepalive = false, headers } = {}) {
  const res = await fetch(url, {
    method,
    keepalive,
    headers: { 'X-Persona-Web': '1', 'Content-Type': body instanceof Blob ? 'application/octet-stream' : 'application/json', ...headers },
    body: body === undefined || body instanceof Blob ? body : JSON.stringify(body),
  });
  if (res.status === 204) return null;
  if (res.ok) return res.headers.get('Content-Type')?.startsWith('application/json') ? res.json() : res.blob();
  const text = await res.text();
  let message = text.trim();
  try {
    message = JSON.parse(text).error || message;
  } catch {
    // plain text error
  }
  throw new ApiError(res.status, message || 'Something went wrong');
}

export async function request(method, route, body, options) {
  try {
    return await call(method, '/api/web/' + route, body, options);
  } catch (error) {
    if (error.status === 401 && route !== 'login') onSignedOut();
    throw error;
  }
}

export const get = (route) => request('GET', route);
export const post = (route, body = {}) => request('POST', route, body);
export const put = (route, body, options) => request('PUT', route, body, options);
export const query = (route, params) => get(route + '?' + new URLSearchParams(params));
