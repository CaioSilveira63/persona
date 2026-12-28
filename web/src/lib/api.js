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

export async function request(method, route, body, { keepalive = false } = {}) {
  const res = await fetch('/api/web/' + route, {
    method,
    keepalive,
    headers: { 'X-Persona-Web': '1', 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    if (res.status === 401 && route !== 'login') onSignedOut();
    const text = await res.text();
    let message = text.trim();
    try {
      message = JSON.parse(text).error || message;
    } catch {
      // plain text error
    }
    throw new ApiError(res.status, message || 'Something went wrong');
  }
  return res.headers.get('Content-Type')?.startsWith('application/json') ? res.json() : res.blob();
}

export const get = (route) => request('GET', route);
export const post = (route, body = {}) => request('POST', route, body);
export const put = (route, body, options) => request('PUT', route, body, options);
export const query = (route, params) => get(route + '?' + new URLSearchParams(params));
