// The request an app sends to the sign-in screen, read from its address.

/** Returns the parameters, the app's own name and where it wants to go back to. */
export function authorizeRequest(search) {
  const all = new URLSearchParams(search);
  const params = {};
  for (const key of ['client_id', 'redirect_uri', 'response_type', 'code_challenge', 'code_challenge_method', 'state', 'resource']) {
    params[key] = all.get(key) ?? '';
  }
  return { params, name: suggestedName(params.client_id), host: host(params.redirect_uri) };
}

// The server allows a plain set of characters in a connection name.
function suggestedName(clientId) {
  try {
    const encoded = clientId.slice(clientId.indexOf('.') + 1).replaceAll('-', '+').replaceAll('_', '/');
    const bytes = Uint8Array.from(atob(encoded), (c) => c.charCodeAt(0));
    const name = JSON.parse(new TextDecoder().decode(bytes)).n ?? '';
    return name.replace(/[^A-Za-z0-9 ._@-]/g, '').replace(/^[ ._@-]+/, '').trim().slice(0, 40);
  } catch {
    return '';
  }
}

function host(url) {
  try {
    return new URL(url).host;
  } catch {
    return '';
  }
}
