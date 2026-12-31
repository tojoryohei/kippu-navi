import assert from 'node:assert/strict';
import test from 'node:test';

import frontend, {
  fetchEngineAsset,
  normalizeCacheableApiUrl,
  proxyApi,
  proxySentry,
} from '../../workers/frontend.mjs';
import { buildSearchCompletedProperties, buildSearchUrl } from '../../src/lib/analytics-events.ts';
import { classifyCalculationError, isBusinessSearchError, isRetryableEngineError, normalizeCalculationError, SearchOperationError } from '../../src/lib/search-errors.ts';

const sentryDsn = 'https://public-key@o123.ingest.sentry.io/456';

test('stagingの静的資材とWorker生成応答はすべて検索対象外にする', async () => {
  for (const [host, environment, excluded] of [
    ['staging.kippu-navi.com', undefined, true],
    ['preview.example.workers.dev', 'staging', true],
    ['kippu-navi.com', 'production', false],
  ]) {
    for (const [path, status] of [['/', 200], ['/api/split/auto/ticket', 503], ['/monitoring', 405], ['/manifest.webmanifest', 200]]) {
      const response = await frontend.fetch(new Request(`https://${host}${path}`), {
        DEPLOY_ENVIRONMENT: environment,
        ASSETS: { fetch: async () => new Response('静的資材') },
      });
      assert.equal(response.status, status);
      assert.equal(response.headers.get('X-Robots-Tag'), excluded ? 'noindex, nofollow' : null);
      if (path === '/') assert.equal(await response.text(), '静的資材');
    }
  }
});

test('staging APIの成功・入力エラー応答にもnoindexを付け、本番には付けない', async () => {
  for (const environment of ['staging', 'production']) {
    for (const status of [200, 400]) {
      const response = await frontend.fetch(new Request('https://example.com/api/split/auto/ticket'), {
        DEPLOY_ENVIRONMENT: environment,
        API_ORIGIN: apiOrigin,
        CLOUD_RUN: { fetch: async () => Response.json({ status }, { status }) },
      });
      assert.equal(response.status, status);
      assert.deepEqual(await response.json(), { status });
      assert.equal(response.headers.get('X-Robots-Tag'), environment === 'staging' ? 'noindex, nofollow' : null);
    }
  }
});
const sentryEnvelope = dsn => `${JSON.stringify({ dsn })}\n${JSON.stringify({ type: 'event' })}\n{}`;
const apiOrigin = 'https://calculation-engine.example.com';

test('計算エラーは業務上のエラーとシステム障害を区別する', () => {
  assert.equal(classifyCalculationError('経路が重複しています。'), 'duplicate_route');
  assert.equal(classifyCalculationError('再考：要求区間誤り'), 'path_invalid');
  assert.equal(classifyCalculationError('会社線を含む経路の身体障害者割引には対応していません。'), 'path_invalid');
  assert.equal(classifyCalculationError('指定された駅間はJR在来線のみで繋がっていません。', 422), 'path_invalid');
  assert.equal(classifyCalculationError('経路が見つかりませんでした'), 'path_invalid');
  assert.equal(normalizeCalculationError('経路が見つかりませんでした'), '指定された駅間はJR在来線のみで繋がっていません。経路入力検索を利用してください。');
  assert.equal(classifyCalculationError('指定された経路に直接つながっていない駅があります。経路を確認してください。'), 'path_invalid');
  assert.equal(classifyCalculationError('私鉄定期運賃の取得に失敗しました: 不正な月数です'), 'calculation_failed');
  assert.equal(classifyCalculationError('駅が見つかりません: 宮津'), 'calculation_failed');
  assert.equal(classifyCalculationError('unexpected failure'), 'calculation_failed');
});

test('経路APIの429は業務エラーとし、他のHTTP障害は通知対象に残す', () => {
  const details = {
    message: '経路APIがエラーを返しました (429)',
    code: 'api_http_failed', source: 'api', stage: 'api_fetch',
    retryable: true, retryCount: 0, workerRestartCount: 0,
  };
  assert.equal(isBusinessSearchError({ ...details, httpStatus: 429 }), true);
  for (const httpStatus of [400, 403, 408, 500, 502, 503]) {
    assert.equal(isBusinessSearchError({ ...details, httpStatus }), false);
  }
  for (const code of ['duplicate_route', 'path_invalid', 'fare_unregistered']) {
    assert.equal(isBusinessSearchError({ ...details, code }), true);
  }
});

test('再試行可能なエンジン初期化失敗は画面操作で復旧できる', () => {
  const baseDetails = {
    message: 'engine failed',
    code: 'engine_initialization_timeout',
    source: 'client',
    stage: 'worker_bootstrap',
    exceptionName: 'Error',
    retryCount: 0,
    workerRestartCount: 0,
    retryable: true,
  };

  assert.equal(isRetryableEngineError(new SearchOperationError(baseDetails)), true);
  assert.equal(isRetryableEngineError(new SearchOperationError({
    ...baseDetails,
    code: 'worker_runtime_failed',
    source: 'worker',
    exceptionName: 'ErrorEvent',
  })), true);
  assert.equal(isRetryableEngineError(new SearchOperationError({
    ...baseDetails,
    code: 'engine_asset_fetch_failed',
    stage: 'wasm_fetch',
    httpStatus: 404,
    retryable: false,
  })), false);
  assert.equal(isRetryableEngineError(new SearchOperationError({
    ...baseDetails,
    code: 'calculation_failed',
    stage: 'calculation',
  })), false);
});

test('PostHogの運賃検索データは経路、URL、正確な計算結果を含む', () => {
  const properties = buildSearchCompletedProperties({
    searchType: 'ticket',
    calculationMode: 'normal',
    capability: 'ticket',
    elapsedMs: 1_250,
    engineRecovered: true,
    retryCount: 1,
    workerRestartCount: 0,
    outcome: 'success',
    search: {
      searchSurface: 'fare',
      searchUrl: 'https://kippu-navi.com/fare/ticket?route=A-B&campaign=autumn',
      originStation: 'A',
      destinationStation: 'B',
      routeStations: ['A', 'C', 'B'],
      routeLines: ['X線', 'Y線'],
    },
    result: { totalFareYen: 1_460, distanceKm: 42.7 },
  });
  assert.deepEqual(properties, {
    search_type: 'ticket',
    calculation_mode: 'normal',
    capability: 'ticket',
    elapsed_bucket: '1s_3s',
    engine_recovered: true,
    retry_count: 1,
    worker_restart_count: 0,
    outcome: 'success',
    search_surface: 'fare',
    search_url: 'https://kippu-navi.com/fare/ticket?route=A-B&campaign=autumn',
    origin_station: 'A',
    destination_station: 'B',
    route_stations: ['A', 'C', 'B'],
    route_lines: ['X線', 'Y線'],
    total_fare_yen: 1_460,
    distance_km: 42.7,
  });
  for (const forbidden of ['error_message', 'search_id']) {
    assert.equal(Object.hasOwn(properties, forbidden), false);
  }
});

test('PostHogの分割検索データは分割条件と節約額を含む', () => {
  const properties = buildSearchCompletedProperties({
    searchType: 'pass3',
    capability: 'pass',
    elapsedMs: 320,
    engineRecovered: false,
    retryCount: 0,
    workerRestartCount: 0,
    outcome: 'success',
    search: {
      searchSurface: 'split',
      searchUrl: 'https://kippu-navi.com/split/auto/pass?from=A&to=B&months=3&maxSplits=2',
      originStation: 'A',
      destinationStation: 'B',
      routeStations: ['A', 'B'],
      months: 3,
      maxSplits: 2,
      noSplitStations: ['C'],
      isIc: false,
    },
    result: {
      normalFareYen: 30_000,
      bestFareYen: 24_000,
      savingsYen: 6_000,
      bestSplitCount: 2,
      candidateCount: 4,
    },
  });
  assert.equal(properties.months, 3);
  assert.equal(properties.max_splits, 2);
  assert.deepEqual(properties.no_split_stations, ['C']);
  assert.equal(properties.normal_fare_yen, 30_000);
  assert.equal(properties.best_fare_yen, 24_000);
  assert.equal(properties.savings_yen, 6_000);
  assert.equal(properties.best_split_count, 2);
  assert.equal(properties.candidate_count, 4);
});

test('PostHogの業務上のエラーは計算結果を含めず検索条件を保持する', () => {
  const properties = buildSearchCompletedProperties({
    searchType: 'ticket',
    capability: 'ticket',
    elapsedMs: 20,
    engineRecovered: false,
    retryCount: 0,
    workerRestartCount: 0,
    outcome: 'business_error',
    errorCode: 'path_invalid',
    search: {
      searchSurface: 'fare',
      searchUrl: 'https://kippu-navi.com/fare/ticket?route=A-A',
      originStation: 'A',
      destinationStation: 'A',
      routeStations: ['A', 'A'],
    },
  });
  assert.equal(properties.error_code, 'path_invalid');
  assert.equal(properties.outcome, 'business_error');
  assert.equal(Object.hasOwn(properties, 'total_fare_yen'), false);
});

test('検索URLは絶対URLで全クエリパラメーターを保持し、ハッシュを除外する', () => {
  const location = new URL('https://kippu-navi.com/fare/ticket?route=A-B&campaign=autumn#result');
  assert.equal(
    buildSearchUrl(location),
    'https://kippu-navi.com/fare/ticket?route=A-B&campaign=autumn',
  );
});

test('キャッシュ可能なAPIのクエリは許可項目だけを残して正規化する', () => {
  const normalized = normalizeCacheableApiUrl(new URL(
    'https://kippu-navi.com/api/split/auto/pass?to=B&ignored=x&noSplitStation=Z&from=A&noSplitStation=%20Y%20&noSplitStation=Z&noSplitStation=&noSplitStation=%20&months=3',
  ));
  assert.equal(
    normalized?.toString(),
    'https://kippu-navi.com/api/split/auto/pass?from=A&to=B&months=3&noSplitStation=Y&noSplitStation=Z',
  );
});

test('キャッシュ対象外のAPIパスは正規化しない', () => {
  assert.equal(normalizeCacheableApiUrl(new URL('https://kippu-navi.com/api/fare')), null);
});

test('本番の同一検索は認証情報を除去し、2回目はCloud Runを呼ばずに返す', async () => {
  let capturedRequest;
  let calls = 0;
  const cloudRun = {
    async fetch(request) {
      calls++;
      capturedRequest = request;
      return Response.json({ ok: true });
    },
  };
  const entries = new Map();
  const cache = {
    async match(key) { return entries.get(key.url); },
    async put(key, value) { entries.set(key.url, value); },
  };

  const response = await proxyApi(new Request(
    'https://kippu-navi.com/api/split/auto/ticket?to=B&from=A',
    {
      headers: {
        Authorization: 'Bearer secret',
        'X-Serverless-Authorization': 'Bearer secret',
        Cookie: 'session=secret',
        'Cache-Control': 'no-cache',
        Pragma: 'no-cache',
      },
    },
  ), apiOrigin, cloudRun, true, cache);

  assert.equal(capturedRequest.url, 'https://calculation-engine.example.com/api/split/auto/ticket?from=A&to=B');
  assert.equal(capturedRequest.headers.get('authorization'), null);
  assert.equal(capturedRequest.headers.has('x-serverless-authorization'), false);
  assert.equal(capturedRequest.headers.has('cookie'), false);
  assert.equal(capturedRequest.headers.has('cache-control'), false);
  assert.equal(capturedRequest.headers.has('pragma'), false);
  assert.match(capturedRequest.headers.get('x-request-id'), /^[0-9a-f-]{36}$/);
  const repeat = await proxyApi(new Request(
    'https://kippu-navi.com/api/split/auto/ticket?from=A&to=B',
  ), apiOrigin, cloudRun, true, cache);
  assert.equal(calls, 1);
  assert.equal(response.headers.get('X-Api-Cache'), 'MISS');
  assert.equal(repeat.headers.get('X-Api-Cache'), 'HIT');
  assert.notEqual(repeat.headers.get('X-Request-ID'), response.headers.get('X-Request-ID'));
  assert.deepEqual(await repeat.json(), { ok: true });
  assert.equal(response.headers.get('Cache-Control'), 'public, max-age=0, s-maxage=2592000');
  assert.equal(response.headers.get('X-Request-ID'), capturedRequest.headers.get('x-request-id'));
});

test('POSTリクエストでは共有キャッシュを有効にしない', async t => {
  const originalFetch = globalThis.fetch;
  let capturedOptions = 'not called';
  globalThis.fetch = async (_request, options) => {
    capturedOptions = options;
    return Response.json({ ok: true });
  };
  t.after(() => { globalThis.fetch = originalFetch; });

  await proxyApi(new Request('https://kippu-navi.com/api/fare', {
    method: 'POST',
    body: '{}',
  }), 'https://calculation-engine.example.com', { fetch: globalThis.fetch });

  assert.equal(capturedOptions, undefined);
});

test('失敗したGETレスポンスはキャッシュ可能として返さない', async t => {
  const originalFetch = globalThis.fetch;
  globalThis.fetch = async () => Response.json(
    { error: 'bad request' },
    { status: 400, headers: { 'Cache-Control': 'public, max-age=86400' } },
  );
  t.after(() => { globalThis.fetch = originalFetch; });

  const response = await proxyApi(new Request(
    'https://kippu-navi.com/api/split/auto/ticket?from=A&to=A',
  ), 'https://calculation-engine.example.com', { fetch: globalThis.fetch });

  assert.equal(response.status, 400);
  assert.equal(response.headers.get('Cache-Control'), 'no-store');
});

test('APIプロキシはトークン交換に失敗するとオリジンを呼び出さず502を返す', async t => {
  const originalFetch = globalThis.fetch;
  let originCalls = 0;
  globalThis.fetch = async () => {
    originCalls += 1;
    return Response.json({ ok: true });
  };
  t.after(() => { globalThis.fetch = originalFetch; });

  const response = await proxyApi(
    new Request('https://kippu-navi.com/api/fare'),
    'https://calculation-engine.example.com',
    { fetch: async () => { throw new Error('認証失敗'); } },
  );

  assert.equal(response.status, 502);
  assert.equal(response.headers.get('Cache-Control'), 'no-store');
  assert.equal(originCalls, 0);
});

test('SentryトンネルはPOSTだけを受け付ける', async () => {
  const response = await proxySentry(new Request('https://kippu-navi.com/monitoring'), sentryDsn);
  assert.equal(response.status, 405);
  assert.equal(response.headers.get('Allow'), 'POST');
});

test('Sentryトンネルはサイズ上限を超えたエンベロープを転送前に拒否する', async () => {
  const response = await proxySentry(new Request('https://kippu-navi.com/monitoring', {
    method: 'POST',
    headers: { 'Content-Length': String(201 * 1024) },
    body: sentryEnvelope(sentryDsn),
  }), sentryDsn);
  assert.equal(response.status, 413);
});

test('Sentryトンネルは別のDSN宛てのエンベロープを拒否する', async () => {
  const response = await proxySentry(new Request('https://kippu-navi.com/monitoring', {
    method: 'POST',
    body: sentryEnvelope('https://other@o999.ingest.sentry.io/999'),
  }), sentryDsn);
  assert.equal(response.status, 403);
});

test('Sentryトンネルは有効なエンベロープを固定のプロジェクトエンドポイントへ転送する', async t => {
  const originalFetch = globalThis.fetch;
  let capturedUrl;
  let capturedBody;
  globalThis.fetch = async (url, options) => {
    capturedUrl = url.toString();
    capturedBody = await new Response(options.body).text();
    return new Response(null, { status: 200 });
  };
  t.after(() => { globalThis.fetch = originalFetch; });

  const envelope = sentryEnvelope(sentryDsn);
  const response = await proxySentry(new Request('https://kippu-navi.com/monitoring', {
    method: 'POST',
    body: envelope,
  }), sentryDsn);

  assert.equal(response.status, 200);
  assert.equal(capturedUrl, 'https://o123.ingest.sentry.io/api/456/envelope/');
  assert.equal(capturedBody, envelope);
});

for (const staleStatus of [403, 404]) test(`古いエンジン資材のパスはHTTP ${staleStatus}の後に現行版へフォールバックする`, async () => {
  const staleUrl = 'https://kippu-navi.com/engine/' + 'a'.repeat(64) + '/main.wasm';
  const currentPath = '/engine/' + 'b'.repeat(64);
  const requested = [];
  const assets = {
    fetch: async request => {
      const url = new URL(request.url);
      requested.push(url.pathname);
      if (url.pathname === staleUrl.replace('https://kippu-navi.com', '')) {
        return new Response('missing', { status: staleStatus });
      }
      if (url.pathname === '/deployment.json') {
        return Response.json({ enginePath: currentPath });
      }
      if (url.pathname === `${currentPath}/main.wasm`) {
        return new Response('wasm', { status: 200 });
      }
      return new Response('unexpected', { status: 404 });
    },
  };

  const response = await fetchEngineAsset(new Request(staleUrl), assets);

  assert.equal(response.status, 200);
  assert.deepEqual(requested, [
    `/engine/${'a'.repeat(64)}/main.wasm`,
    '/deployment.json',
    `${currentPath}/main.wasm`,
  ]);
});

test('現行エンジン資材のHTTP 403はそのまま返す', async () => {
  const currentPath = '/engine/' + 'b'.repeat(64);
  const requested = [];
  const assets = {
    fetch: async request => {
      const pathname = new URL(request.url).pathname;
      requested.push(pathname);
      if (pathname === '/deployment.json') return Response.json({ enginePath: currentPath });
      return new Response('forbidden', { status: 403 });
    },
  };

  const response = await fetchEngineAsset(new Request(`https://kippu-navi.com${currentPath}/main.wasm`), assets);

  assert.equal(response.status, 403);
  assert.deepEqual(requested, [`${currentPath}/main.wasm`, '/deployment.json']);
});

test('エンジン資材のフォールバックは配信情報にある外部URLを拒否する', async () => {
  const staleUrl = 'https://kippu-navi.com/engine/' + 'a'.repeat(64) + '/wasm_exec.js';
  let fallbackRequested = false;
  const assets = {
    fetch: async request => {
      const url = new URL(request.url);
      if (url.pathname.startsWith('/engine/')) return new Response('missing', { status: 404 });
      if (url.pathname === '/deployment.json') return Response.json({ enginePath: 'https://attacker.example/engine/' + 'b'.repeat(64) });
      fallbackRequested = true;
      return new Response('unexpected', { status: 500 });
    },
  };

  const response = await fetchEngineAsset(new Request(staleUrl), assets);

  assert.equal(response.status, 404);
  assert.equal(fallbackRequested, false);
});

test('staging検索はCDNキャッシュを使わずAPIのビルドSHAを保持する', async t => {
  const originalFetch = globalThis.fetch;
  t.after(() => { globalThis.fetch = originalFetch; });
  let options;
  globalThis.fetch = async (_request, init) => {
    options = init;
    return Response.json({ results: [] }, { headers: { 'X-Deployment-Commit': 'actual-build', 'Cache-Control': 'public, s-maxage=2592000' } });
  };
  const response = await proxyApi(new Request('https://staging.kippu-navi.com/api/split/auto/ticket?from=東京&to=品川'),
    apiOrigin, { fetch: globalThis.fetch }, false);
  assert.deepEqual(options.cf, { cacheTtl: 0, cacheEverything: false });
  assert.equal(response.headers.get('X-Deployment-Commit'), 'actual-build');
  assert.equal(response.headers.get('Cache-Control'), 'no-store');
});

test('HTMLとMarkdownはAcceptの優先度で切り替え、キャッシュを分離する', async () => {
  const { fetchNegotiatedPage } = await import('../../workers/frontend.mjs');
  const assets = {
    fetch: async request => {
      const path = new URL(request.url).pathname;
      if (path === '/agent-markdown/index.txt') return new Response('# きっぷナビ\n');
      if (path === '/openapi.json') return Response.json({ openapi: '3.1.0' });
      assert.equal(request.headers.get('If-None-Match'), null);
      return new Response('<h1>きっぷナビ</h1>', {
        headers: {
          'Content-Type': 'text/html', Vary: 'Accept-Encoding', ETag: '"html"',
          'X-Robots-Tag': 'noindex, nofollow',
        }
      });
    }
  };
  for (const [accept, markdown] of [
    ['', false], ['text/html,*/*;q=0.8', false], ['text/markdown', true],
    ['text/markdown;q=0', false], ['text/markdown;q=0.5,text/html', false],
    ['text/markdown,text/html;q=0.5', true], ['text/markdown;q=0.5,*/*;q=0.9', false],
  ]) {
    const response = await fetchNegotiatedPage(new Request('https://kippu-navi.com/', {
      headers: { Accept: accept, ...(markdown ? { 'If-None-Match': '"html"' } : {}) },
    }), assets);
    assert.match(response.headers.get('Content-Type'), markdown ? /text\/markdown/ : /text\/html/);
    assert.equal(await response.text(), markdown ? '# きっぷナビ\n' : '<h1>きっぷナビ</h1>');
    assert.equal(response.headers.get('Vary'), 'Accept-Encoding, Accept');
    assert.equal(response.headers.get('X-Robots-Tag'), 'noindex, nofollow');
    if (markdown) assert.equal(response.headers.get('ETag'), null);
  }
  const head = await fetchNegotiatedPage(new Request('https://kippu-navi.com/', {
    method: 'HEAD', headers: { Accept: 'text/markdown' },
  }), assets);
  assert.equal(await head.text(), '');
  assert.match(head.headers.get('Content-Type'), /text\/markdown/);
  const json = await fetchNegotiatedPage(new Request('https://kippu-navi.com/openapi.json', {
    headers: { Accept: 'text/markdown' },
  }), assets);
  assert.match(json.headers.get('Content-Type'), /application\/json/);
});

test('Workerの環境確認importで旧WebKit固有の例外だけを非対応に分類する', async () => {
  const { normalizeWorkerImportError } = await import('../../src/lib/wasm-environment.ts');
  const ios = 'Mozilla/5.0 (iPhone; CPU iPhone OS 14_7_1 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148';
  const safari = 'Mozilla/5.0 (Macintosh) AppleWebKit/605.1.15 Version/14.1 Safari/605.1.15';
  const message = "Could not import the module './wasm-environment-tr5Wr57M.js'.";
  const diagnostics = { workerBootstrapStage: 'environment_import', moduleResources: [], exception: { name: 'Error', message } };
  const failure = { code: 'worker_runtime_failed', stage: 'worker_bootstrap', exceptionName: 'Error', message, retryable: true, diagnostics };
  for (const [ua, guidance] of [[ios, /iOS 16以降/], [safari, /Safari 16以降/]]) {
    const result = normalizeWorkerImportError(failure, ua);
    assert.equal(result.code, 'unsupported_environment');
    assert.equal(result.retryable, false);
    assert.match(result.message, guidance);
    assert.equal(result.diagnostics.exception.message, message);
  }
  for (const ua of [ios.replace('14_7_1', '15_0'), safari.replace('14.1', '15.0'), 'Chrome/96.0', 'Firefox/101.0', 'unknown'])
    assert.equal(normalizeWorkerImportError(failure, ua), failure);
  for (const change of [
    { exceptionName: 'TypeError' },
    { message: 'Importing a module script failed.' },
    { message: message.replace('wasm-environment', 'split-engine') },
    { diagnostics: { ...diagnostics, workerBootstrapStage: 'module_import' } },
    { diagnostics: { ...diagnostics, moduleResources: [{ status: 404 }] } },
  ]) {
    const other = { ...failure, ...change };
    assert.equal(normalizeWorkerImportError(other, ios), other);
  }
});

test('旧環境でもWASMを実行できれば許可し、既知の旧環境の実行拒否だけを分類する', async t => {
  const { checkWasmEnvironment } = await import('../../src/lib/wasm-environment.ts');
  const ios = 'Mozilla/5.0 (iPhone; CPU iPhone OS 15_5 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 YJApp-IOS jp.co.yahoo.ipn.appli/4.114.0';
  await checkWasmEnvironment(ios);
  const instantiate = WebAssembly.instantiate;
  t.after(() => { WebAssembly.instantiate = instantiate; });
  WebAssembly.instantiate = async () => { throw new EvalError("Refused WebAssembly because 'unsafe-eval' is not allowed"); };
  for (const [ua, expected] of [
    [ios, 'UnsupportedEnvironmentError'], [ios.replace('15_5', '16_0'), 'EvalError'],
    ['AppleWebKit/605.1.15 Version/15.6 Safari/605.1.15', 'UnsupportedEnvironmentError'],
    ['AppleWebKit/605.1.15 Version/16.0 Safari/605.1.15', 'EvalError'],
    ['Chrome/96.0 Edg/96.0', 'UnsupportedEnvironmentError'], ['Chrome/97.0', 'EvalError'],
    ['Chrome/96.0 SamsungBrowser/15.0', 'UnsupportedEnvironmentError'], ['Chrome/96.0 OPR/82.0', 'UnsupportedEnvironmentError'],
    ['Firefox/101.0', 'UnsupportedEnvironmentError'], ['Firefox/102.0', 'EvalError'], ['unknown', 'EvalError'],
  ]) await assert.rejects(checkWasmEnvironment(ua), { name: expected });
  WebAssembly.instantiate = async () => { throw new WebAssembly.CompileError('invalid bytes'); };
  await assert.rejects(checkWasmEnvironment(ios), { name: 'CompileError' });
});
