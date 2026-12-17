import { manifestResponse } from "../src/pwa/manifest.mjs";
const API_CACHE_TTL_SECONDS = 30 * 24 * 60 * 60;
const SENTRY_MAX_ENVELOPE_BYTES = 200 * 1024;
const ENGINE_ASSET_PATTERN = /^\/engine\/([a-f0-9]{64})\/(main\.wasm|pass_graph_data\.bin|ticket_graph_data\.bin|wasm_exec\.js)$/;


const cacheableApiParameters = {
  '/api/split/auto/pass': ['from', 'to', 'months', 'maxSplits', 'noSplitStation'],
  '/api/split/auto/ic-pass': ['from', 'to', 'months', 'noSplitStation'],
  '/api/split/auto/ticket': ['from', 'to', 'maxSplits', 'noSplitStation'],
};

export function normalizeCacheableApiUrl(url) {
  const allowedParameters = cacheableApiParameters[url.pathname];
  if (!allowedParameters) return null;

  const normalized = new URL(url.origin);
  normalized.pathname = url.pathname;
  for (const name of allowedParameters) {
    let values = url.searchParams.getAll(name);
    if (name === 'noSplitStation') {
      values = [...new Set(values.map(value => value.trim()).filter(Boolean))].sort();
    }
    for (const value of values) normalized.searchParams.append(name, value);
  }
  return normalized;
}

export async function proxyApi(request, apiOrigin, cloudRun, cacheEnabled = true, cache = globalThis.caches?.default) {
  if (!apiOrigin || !cloudRun) {
    return new Response('API origin authentication is not configured.', { status: 503 });
  }

  const incomingUrl = new URL(request.url);
  const normalizedUrl = cacheEnabled && request.method === 'GET'
    ? normalizeCacheableApiUrl(incomingUrl)
    : null;
  const requestUrl = normalizedUrl ?? incomingUrl;
  const targetUrl = new URL(`${requestUrl.pathname}${requestUrl.search}`, apiOrigin);
  const originRequest = new Request(targetUrl, request);
  const requestId = request.headers.get('X-Request-ID') || crypto.randomUUID();
  const startedAt = performance.now();
  originRequest.headers.delete('host');
  originRequest.headers.delete('cookie');
  originRequest.headers.delete('authorization');
  originRequest.headers.delete('x-serverless-authorization');
  originRequest.headers.delete('cache-control');
  originRequest.headers.delete('pragma');
  originRequest.headers.set('X-Request-ID', requestId);
  const cacheKey = normalizedUrl && cache ? new Request(normalizedUrl) : null;
  const cached = cacheKey ? await cache.match(cacheKey).catch(() => undefined) : undefined;
  let originResponse;
  try {
    originResponse = cached ?? (cacheEnabled
      ? await cloudRun.fetch(originRequest)
      : await cloudRun.fetch(originRequest, { cf: { cacheTtl: 0, cacheEverything: false } }));
  } catch (error) {
    console.error(JSON.stringify({ event: 'api_proxy_failed', request_id: requestId, path: incomingUrl.pathname, elapsed_ms: Math.round(performance.now() - startedAt), error_name: error instanceof Error ? error.name : 'Error' }));
    return new Response('Upstream API request failed.', { status: 502, headers: { 'Cache-Control': 'no-store', 'X-Request-ID': requestId } });
  }

  const response = new Response(originResponse.body, originResponse);
  response.headers.set('X-Request-ID', requestId);
  response.headers.set('Cache-Control', !cacheEnabled ? 'no-store' : originResponse.ok
    ? normalizedUrl ? `public, max-age=0, s-maxage=${API_CACHE_TTL_SECONDS}` : (originResponse.headers.get('Cache-Control') || 'no-store')
    : 'no-store');
  if (cacheKey) {
    response.headers.set('X-Api-Cache', cached ? 'HIT' : 'MISS');
    if (!cached && response.status === 200 && !response.headers.has('Set-Cookie')) {
      const entry = response.clone();
      entry.headers.delete('X-Request-ID');
      entry.headers.delete('X-Api-Cache');
      await cache.put(cacheKey, entry).catch(() => {
        console.warn(JSON.stringify({ event: 'api_cache_write_failed', request_id: requestId }));
      });
    }
  }
  console.log(JSON.stringify({ event: 'api_proxy_completed', request_id: requestId, path: incomingUrl.pathname, status: originResponse.status, elapsed_ms: Math.round(performance.now() - startedAt), cache_status: response.headers.get('X-Api-Cache') || originResponse.headers.get('CF-Cache-Status') || 'unknown' }));
  return response;
}

function sentryEndpoint(dsn) {
  const parsed = new URL(dsn);
  const projectId = parsed.pathname.replace(/^\/+|\/+$/g, '');
  if (parsed.protocol !== 'https:' || !parsed.username || !projectId || parsed.password) return null;
  return new URL(`/api/${projectId}/envelope/`, parsed.origin);
}

export async function proxySentry(request, configuredDsn) {
  if (request.method !== 'POST') return new Response('Method Not Allowed', { status: 405, headers: { Allow: 'POST' } });
  const endpoint = configuredDsn ? sentryEndpoint(configuredDsn) : null;
  if (!endpoint) return new Response('Sentry is not configured.', { status: 503 });
  const declaredSize = Number(request.headers.get('Content-Length') || 0);
  if (declaredSize > SENTRY_MAX_ENVELOPE_BYTES) return new Response('Payload Too Large', { status: 413 });

  const body = await request.arrayBuffer();
  if (body.byteLength === 0) return new Response('Invalid envelope.', { status: 400 });
  if (body.byteLength > SENTRY_MAX_ENVELOPE_BYTES) return new Response('Payload Too Large', { status: 413 });
  const firstLineEnd = new Uint8Array(body).indexOf(10);
  if (firstLineEnd < 1) return new Response('Invalid envelope.', { status: 400 });
  let header;
  try {
    header = JSON.parse(new TextDecoder().decode(body.slice(0, firstLineEnd)));
  } catch {
    return new Response('Invalid envelope.', { status: 400 });
  }
  if (header.dsn !== configuredDsn) return new Response('Invalid DSN.', { status: 403 });

  const headers = new Headers({ 'Content-Type': request.headers.get('Content-Type') || 'application/x-sentry-envelope' });
  return fetch(endpoint, { method: 'POST', headers, body });
}

export async function fetchEngineAsset(request, assets) {
  const url = new URL(request.url);
  const match = ENGINE_ASSET_PATTERN.exec(url.pathname);
  if (!match || !['GET', 'HEAD'].includes(request.method)) return assets.fetch(request);

  const response = await assets.fetch(request);
  if (request.headers.has('X-Kippu-Exact-Asset') || (response.status !== 403 && response.status !== 404)) return response;

  try {
    const manifestUrl = new URL('/deployment.json', url);
    const manifestResponse = await assets.fetch(new Request(manifestUrl, {
      method: 'GET',
      headers: request.headers,
    }));
    if (!manifestResponse.ok) return response;

    const manifest = await manifestResponse.json();
    if (typeof manifest.enginePath !== 'string') return response;

    const engineUrl = new URL(manifest.enginePath, manifestUrl);
    if (engineUrl.origin !== url.origin || !/^\/engine\/[a-f0-9]{64}$/.test(engineUrl.pathname)) return response;
    if (engineUrl.pathname === `/engine/${match[1]}`) return response;

    const fallbackUrl = new URL(`${engineUrl.pathname}/${match[2]}`, url);
    fallbackUrl.search = url.search;
    return assets.fetch(new Request(fallbackUrl, request));
  } catch {
    // Keep the original response if the deployment manifest is unavailable or invalid.
    return response;
  }
}

function proxyPostHog(request) {
  const incomingUrl = new URL(request.url);
  const isAssetRequest =
    incomingUrl.pathname.startsWith('/ingest/static/') ||
    incomingUrl.pathname.startsWith('/ingest/array/');
  const targetOrigin = isAssetRequest
    ? 'https://us-assets.i.posthog.com'
    : 'https://us.i.posthog.com';
  const proxyPath = incomingUrl.pathname.slice('/ingest'.length);
  const targetUrl = new URL(`${proxyPath}${incomingUrl.search}`, targetOrigin);
  const proxyRequest = new Request(targetUrl, request);
  proxyRequest.headers.delete('host');
  proxyRequest.headers.delete('cookie');
  proxyRequest.headers.delete('authorization');

  const clientIp = request.headers.get('CF-Connecting-IP');
  if (clientIp) {
    proxyRequest.headers.set('X-Forwarded-For', clientIp);
  }

  return fetch(proxyRequest);
}

export default {
  async fetch(request, env) {
    const response = await dispatchRequest(request, env);
    const staging = env.DEPLOY_ENVIRONMENT === 'staging'
      || new URL(request.url).hostname === 'staging.kippu-navi.com';
    if (!staging) return response;
    // _headersが適用されないAPI・manifest・プロキシの応答にも検索除外を付ける。
    const result = new Response(response.body, response);
    result.headers.set('X-Robots-Tag', 'noindex, nofollow');
    return result;
  },
};

function dispatchRequest(request, env) {
  const url = new URL(request.url);
  if (url.pathname === '/manifest.webmanifest') return manifestResponse(request);
  if (url.pathname === '/monitoring') {
    return proxySentry(request, env.SENTRY_DSN);
  }
  if (url.pathname.startsWith('/ingest/')) {
    return proxyPostHog(request);
  }
  if (url.pathname.startsWith('/api/')) {
    return proxyApi(request, env.API_ORIGIN, env.CLOUD_RUN,
      env.DEPLOY_ENVIRONMENT !== 'staging' && url.hostname !== 'staging.kippu-navi.com');
  }
  return fetchNegotiatedPage(request, env.ASSETS);
}

// 明示的にMarkdownを希望する場合だけ、ビルド済みの本文を配信する。
export async function fetchNegotiatedPage(request, assets) {
  const accept = request.headers.get('Accept') || '';
  if (/text\/markdown/i.test(accept)) {
    const headers = new Headers(request.headers);
    headers.delete('If-None-Match');
    headers.delete('If-Modified-Since');
    headers.delete('Range');
    headers.set('Accept', 'text/html');
    request = new Request(request, { headers });
  }
  const response = await fetchEngineAsset(request, assets);
  if (!['GET', 'HEAD'].includes(request.method) || response.status !== 200
      || !response.headers.get('Content-Type')?.includes('text/html')) return response;
  const headers = new Headers(response.headers);
  const vary = headers.get('Vary');
  if (vary !== '*' && !vary?.split(',').some(value => value.trim().toLowerCase() === 'accept')) {
    headers.set('Vary', vary ? `${vary}, Accept` : 'Accept');
  }
  const accepted = new Map(accept.split(',').map(part => {
    const [type, ...parameters] = part.trim().toLowerCase().split(';');
    const quality = parameters.find(value => value.trim().startsWith('q='));
    const q = quality ? Number(quality.trim().slice(2)) : 1;
    return [type.trim(), Number.isFinite(q) && q >= 0 && q <= 1 ? q : 0];
  }));
  const markdownQuality = accepted.get('text/markdown') || 0;
  const htmlQuality = accepted.get('text/html') ?? accepted.get('text/*') ?? accepted.get('*/*') ?? 0;
  if (markdownQuality > 0 && markdownQuality >= htmlQuality) {
    const url = new URL(request.url);
    const name = url.pathname.replace(/\/$/, '') || '/index';
    const markdownUrl = new URL(`/agent-markdown${name}.txt`, url);
    const markdown = await assets.fetch(new Request(markdownUrl, { method: request.method }));
    if (markdown.ok) {
      for (const header of ['Content-Length', 'Content-Encoding', 'Content-Range', 'ETag', 'Last-Modified']) headers.delete(header);
      headers.set('Content-Type', 'text/markdown; charset=utf-8');
      headers.set('Content-Signal', 'ai-train=no, search=yes, ai-input=yes');
      return new Response(request.method === 'HEAD' ? null : markdown.body, { status: 200, headers });
    }
  }
  return new Response(response.body, { status: response.status, headers });
}
