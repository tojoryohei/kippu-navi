import assert from 'node:assert/strict';
import test, { after } from 'node:test';
import { registerHooks } from 'node:module';
import { readFileSync } from 'node:fs';
import ts from 'typescript';
import { defaultStackParser } from '@sentry/browser';
import { exceptionDiagnostics } from '../../src/lib/error-diagnostics.ts';
import { classifyCalculationError, SearchOperationError } from '../../src/lib/search-errors.ts';

const events = [], completed = [];
let scope, sentryOptions;
const testDocument = new EventTarget();
const sentryMock = {
  init(options) { sentryOptions = options; },
  withScope(run) {
    scope = { contexts: {}, tags: {}, setContext(name, value) { Object.assign(this.contexts, { [name]: value }); }, setTag(name, value) { Object.assign(this.tags, { [name]: value }); }, setTags(tags) { Object.assign(this.tags, tags); }, setExtra() {}, setFingerprint(value) { this.fingerprint = value; } };
    run(scope);
  },
  captureException(error) { events.push({ error, contexts: structuredClone(scope.contexts), tags: scope.tags, fingerprint: scope.fingerprint }); },
};
globalThis.diagnosticsTest = { sentry: sentryMock, posthog: { init() {}, capture(name, properties) { completed.push({ name, properties }); } } };
const hooks = registerHooks({
  resolve(specifier, context, nextResolve) {
    if (specifier === '@sentry/browser') return { url: 'data:text/javascript,export const {init,withScope,captureException} = globalThis.diagnosticsTest.sentry', shortCircuit: true };
    if (specifier === 'posthog-js') return { url: 'data:text/javascript,export default globalThis.diagnosticsTest.posthog', shortCircuit: true };
    if (specifier === '@/lib/google-analytics') return { url: 'data:text/javascript,export const initializeGoogleAnalytics = () => {}; export const trackGooglePageView = () => {}', shortCircuit: true };
    if (specifier.startsWith('@/')) return { url: new URL('../../src/' + specifier.slice(2) + '.ts', import.meta.url).href, shortCircuit: true };
    if (specifier.endsWith('?worker&url')) return { url: 'data:text/javascript,export default "/_astro/split-worker-test.js"', shortCircuit: true };
    return nextResolve(specifier, context);
  },
  load(url, context, nextLoad) {
    if (url.endsWith('/analytics.ts') || url.includes('/split-engine.ts?test')) {
      // テスト対象として限定したローカルTSソースだけを読む。
      // eslint-disable-next-line security/detect-non-literal-fs-filename
      let source = readFileSync(new URL(url), 'utf8')
        .replaceAll('import.meta.env.PUBLIC_SENTRY_DSN', url.includes('split-engine') ? '""' : '"test-dsn"')
        .replaceAll('import.meta.env.PUBLIC_POSTHOG_KEY', '"test-key"')
        .replaceAll('import.meta.env.PUBLIC_GOOGLE_ANALYTICS_ID', '""')
        .replaceAll('__APP_VERSION__', '"test"').replaceAll('__WASM_VERSION__', '"' + 'a'.repeat(64) + '"')
        .replaceAll('__DEPLOY_COMMIT__', '"test"').replaceAll('__DEPLOY_ENVIRONMENT__', '"test"');
      if (url.includes('split-engine')) source = source.replace('\ninitWasm();', '\nexport { fetchAsset, initFailure, firstAssetError };');
      return { source: ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2020 } }).outputText, format: 'module', shortCircuit: true };
    }
    return nextLoad(url, context);
  },
});
const analytics = await import('../../src/lib/analytics.ts');
const { createEngineClient } = await import('../../src/lib/engine-client.ts');
const { browserDiagnostics, initializeBrowserDiagnostics } = await import('../../src/lib/browser-diagnostics.ts');
after(() => { hooks.deregister(); delete globalThis.diagnosticsTest; });

test('空の例外・取得不能な値でも診断でき、例外文とスタックの上限を守る', () => {
  for (const value of [null, undefined, '', 3, new Proxy({}, { get() { throw new Error('取得不可'); } })]) assert.doesNotThrow(() => exceptionDiagnostics(value, {}));
  const result = exceptionDiagnostics({ message: 'm'.repeat(2000), stack: 's'.repeat(9000), name: 'TypeError' });
  assert.equal(result.message.length, 1000);
  assert.equal(result.stack.length, 8000);
  assert.equal(exceptionDiagnostics(undefined, {}).filename, undefined);
});

test('元例外を保持して同一障害のSentry送信をまとめ、検索結果の記録は維持する', async t => {
  const originalFetch = globalThis.fetch, originalWorker = globalThis.Worker;
  const originalWindow = globalThis.window, originalDocument = globalThis.document, originalSelf = globalThis.self, originalPost = globalThis.postMessage;
  const originalServiceWorker = Object.getOwnPropertyDescriptor(navigator, 'serviceWorker');
  const originalUserAgent = Object.getOwnPropertyDescriptor(navigator, 'userAgent');
  const notifications = [];
  globalThis.window = { location: new URL('https://example.test/fare/ticket?route=A-B') };
  globalThis.document = testDocument;
  const originalOnMessage = globalThis.onmessage;
  globalThis.onmessage = null;
  globalThis.self = { location: new URL('https://example.test/_astro/worker.js') };
  globalThis.postMessage = value => notifications.push(structuredClone(value));
  t.after(() => {
    globalThis.fetch = originalFetch; globalThis.Worker = originalWorker; globalThis.window = originalWindow; globalThis.document = originalDocument; globalThis.self = originalSelf; globalThis.postMessage = originalPost; globalThis.onmessage = originalOnMessage;
    if (originalUserAgent) Object.defineProperty(navigator, 'userAgent', originalUserAgent);
    else delete navigator.userAgent;
    if (originalServiceWorker) Object.defineProperty(navigator, 'serviceWorker', originalServiceWorker);
    else delete navigator.serviceWorker;
  });
  const workerModule = await import('../../src/app/split/split-engine.ts?test');
  globalThis.fetch = async () => { throw new TypeError('Load failed'); };
  let original;
  try { await workerModule.fetchAsset('https://example.test/engine/main.wasm?version=1#asset', 'wasm_fetch'); }
  catch (error) { original = error; }
  const failure = workerModule.initFailure(original, 'wasm_fetch', original.retryCount, 'ticket');
  assert.equal(failure.diagnostics.resources.length, 1);
  assert.equal(failure.diagnostics.resources[0].attempt, 1);
  assert.equal(failure.diagnostics.exception.name, 'TypeError');
  assert.ok(notifications.some(item => item.diagnostics.phases));
  let transport;
  globalThis.Worker = class { constructor() { transport = this; } terminate() {} };
  const client = createEngineClient({ isolated: true });
  const context = { capability: 'ticket', searchId: 'search', startedAt: performance.now(), searchType: 'ticket', search: { searchSurface: 'fare', searchUrl: window.location.href, originStation: 'A', destinationStation: 'B', routeStations: ['A', 'B'] } };
  const pending = client.ensureReady('ticket').catch(error => error);
  transport.onmessage({ data: failure });
  transport.onmessage({ data: failure });
  const error = await pending;
  const before = events.length;
  analytics.captureSearchError(error, context);
  analytics.captureUnhandledError(error, 'calculation_web_worker');
  const recordedSearches = completed.length;
  analytics.captureSearchError(error, context);
  assert.equal(completed.length, recordedSearches + 1);
  assert.equal(completed.at(-1).properties.failure_id, error.details.failureId);
  assert.equal(events.length, before + 1);
  for (const event of events.slice(-1)) {
    assert.equal(event.contexts.engine_diagnostics.resources[0].url, 'https://example.test/engine/main.wasm?version=1#asset');
    assert.equal(event.contexts.engine_diagnostics.exception.message, 'Load failed');
    assert.ok(event.contexts.engine_diagnostics.exception.stack.includes('TypeError'));
    assert.equal(event.contexts.engine_diagnostics.attempts, undefined);
  }
  assert.deepEqual(events.at(-1).fingerprint, ['engine_asset_fetch_failed', 'wasm_fetch', 'ticket', 'none']);
  assert.equal(events.at(-1).tags.failure_id, error.details.failureId);
  analytics.captureEngineRecovery({ recovered: true, workerRestartCount: 1, initialError: error.details }, context);
  analytics.captureSuccessfulSearch(context, {});
  assert.equal(events.length, before + 1);
  assert.equal(completed[completed.length - 1].properties.worker_restart_count, 1);
  assert.equal(completed.at(-1).properties.recovery_failure_id, error.details.failureId);
  assert.equal(completed.at(-1).properties.worker_bootstrap_retried, undefined);
  client.terminate();

  const retryClient = createEngineClient({ isolated: true });
  const retryPending = retryClient.ensureReady('ticket');
  const failedFetch = globalThis.fetch;
  globalThis.fetch = async () => new Response(null, { headers: { 'content-type': 'text/javascript' } });
  await transport.onerror({});
  globalThis.fetch = failedFetch;
  transport.onmessage({ data: { type: 'ready', capability: 'ticket' } });
  const recovered = await retryPending;
  analytics.captureSuccessfulSearch({ ...context, readiness: recovered }, {});
  assert.equal(completed.at(-1).properties.worker_bootstrap_retried, true);
  assert.equal(completed.at(-1).properties.recovery_failure_id, recovered.initialError.failureId);
  assert.equal(events.length, before + 1);
  retryClient.terminate();

  const bootstrapClient = createEngineClient({ isolated: true });
  const bootstrapPending = bootstrapClient.ensureReady('ticket').catch(error => error);
  Object.defineProperty(navigator, 'serviceWorker', { configurable: true, value: { controller: {
    scriptURL: 'https://example.test/sw.js',
    postMessage(message, [port]) {
      assert.equal(message.type, 'PWA_STATUS');
      port.postMessage({ version: 'cached-version', appVersion: 'old-release', complete: true });
      port.close();
    },
  } } });
  await transport.onerror({});
  analytics.captureSearchError(await bootstrapPending, context);
  for (const event of events.slice(-1)) {
    assert.equal(event.tags.worker_phase, 'before_start');
    assert.equal(event.contexts.engine_diagnostics.workerPhase, 'before_start');
    assert.equal(event.contexts.engine_diagnostics.workerUrl, '/_astro/split-worker-test.js');
    assert.ok(event.contexts.engine_diagnostics.workerElapsedMs >= 0);
  }
  assert.equal(events.at(-1).fingerprint, undefined);
  assert.equal(events.at(-1).tags.component, 'calculation_web_worker');
  assert.equal(events.at(-1).tags.worker_script_probe, 'network_error');
  assert.ok(events.at(-1).contexts.engine_diagnostics.workerScriptProbe.exception);
  assert.equal(events.at(-1).contexts.engine_diagnostics.serviceWorker.version, 'cached-version');
  bootstrapClient.terminate();

  analytics.captureSearchError(new Error('通信環境を確認して、もう一度計算してください。'), context);
  assert.equal(events.length, before + 2);
  assert.equal(completed.at(-1).properties.outcome, 'business_error');
  assert.equal(completed.at(-1).properties.error_code, 'communication_retry_required');
  assert.equal(completed.at(-1).properties.worker_restart_count, 1);

  const unsupportedClient = createEngineClient({ isolated: true });
  const unsupportedPending = unsupportedClient.ensureEnvironmentSupported().catch(error => error);
  const unsupportedBefore = events.length;
  const cspError = new EvalError("Refused to create a WebAssembly object because 'unsafe-eval' is not allowed");
  Object.defineProperty(navigator, 'userAgent', { configurable: true, value: 'Mozilla/5.0 (iPad; CPU OS 15_8_8 like Mac OS X) AppleWebKit/605.1.15 Version/15.6.8 Mobile/15E148 Safari/604.1' });
  const unsupportedFailure = workerModule.initFailure(cspError, 'wasm_instantiate', 0);
  assert.equal(unsupportedFailure.retryable, false);
  assert.equal(unsupportedFailure.diagnostics.exception.name, 'EvalError');
  transport.onmessage({ data: unsupportedFailure });
  if (originalUserAgent) Object.defineProperty(navigator, 'userAgent', originalUserAgent);
  else delete navigator.userAgent;
  const unsupportedError = await unsupportedPending;
  analytics.captureSearchError(unsupportedError, context);
  analytics.captureUnhandledError(unsupportedError, 'calculation_web_worker');
  assert.equal(events.length, unsupportedBefore);
  assert.equal(completed.at(-1).properties.outcome, 'business_error');
  assert.equal(completed.at(-1).properties.error_code, 'unsupported_environment');
  unsupportedClient.terminate();

  // 配信版の解決はCloudflareに任せ、ブラウザでは別URLを取得しない。
  const oldUrl = 'https://example.test/engine/' + 'a'.repeat(64) + '/main.wasm';
  for (const status of [403, 404]) {
    const requests = [];
    globalThis.fetch = async url => {
      requests.push(url);
      return url === oldUrl ? new Response('', { status }) : Response.json({ enginePath: '/engine/' + 'b'.repeat(64) });
    };
    await assert.rejects(workerModule.fetchAsset(oldUrl, 'wasm_fetch'), error => error.httpStatus === status);
    assert.deepEqual(requests, [oldUrl]);
  }

  // HTTP 200でも本文の通信が途中で切れた場合は、自動再取得しない。
  let bodyCalls = 0;
  const bodyUrl = 'https://example.test/engine/body.wasm';
  globalThis.fetch = async () => {
    bodyCalls++;
    return bodyCalls === 1
      ? new Response(new ReadableStream({ start(controller) { controller.error(new TypeError('Load failed')); } }), { headers: { 'cf-ray': 'ray-test-NRT', 'cf-cache-status': 'HIT', 'content-length': '1234', 'X-Kippu-Asset-Source': 'service-worker-cache', 'content-encoding': 'br' } })
      : new Response('complete');
  };
  await assert.rejects(workerModule.fetchAsset(bodyUrl, 'wasm_fetch'), error => {
    const failure = workerModule.initFailure(error, 'wasm_fetch', 0);
    assert.equal(failure.retryable, true);
    const resource = failure.diagnostics.resources.find(item => item.url === bodyUrl);
    assert.equal(resource.status, 200);
    assert.deepEqual(resource.response, { status: 200, cfRay: 'ray-test-NRT', cacheStatus: 'HIT', contentLength: 1234, serviceWorkerSource: 'service-worker-cache', contentEncoding: 'br', url: undefined });
    assert.equal(resource.timedOut, false);
    return true;
  });
  assert.equal(bodyCalls, 1);
  assert.ok(workerModule.firstAssetError('ticket').diagnostics.resources.some(resource => resource.url === bodyUrl && resource.phase === 'wasm_fetch' && resource.outcome === 'failure'));

  // ヘッダーだけ届いて本文が停止しても、30秒後に中断して失敗を通知する。
  const stalledUrl = 'https://example.test/engine/stalled.bin';
  let stalledCalls = 0;
  let aborted = false;
  globalThis.fetch = async (_url, { signal }) => {
    if (++stalledCalls > 1) return new Response('graph');
    return new Response(new ReadableStream({ start(controller) {
      signal.addEventListener('abort', () => { aborted = true; controller.error(new DOMException('中断', 'AbortError')); }, { once: true });
    } }));
  };
  t.mock.timers.enable({ apis: ['setTimeout'] });
  try {
    const stalled = assert.rejects(workerModule.fetchAsset(stalledUrl, 'ticket_graph_fetch'));
    await new Promise(resolve => setImmediate(resolve));
    t.mock.timers.tick(30_000);
    await new Promise(resolve => setImmediate(resolve));
    await stalled;
    assert.equal(aborted, true);
    assert.equal(stalledCalls, 1);
    assert.ok(workerModule.firstAssetError('ticket').diagnostics.resources.some(resource => resource.url === stalledUrl && resource.phase === 'ticket_graph_fetch' && resource.timedOut === true));
  } finally { t.mock.timers.reset(); }

  globalThis.document = testDocument;
  initializeBrowserDiagnostics();
  initializeBrowserDiagnostics();
  for (let id = 1; id <= 2; id++) {
    testDocument.dispatchEvent(Object.assign(new Event('astro:before-preparation'), { from: new URL('https://example.test/a'), to: new URL('https://example.test/b?route=A-B') }));
    assert.equal(browserDiagnostics().navigation.id, id);
  }
  testDocument.dispatchEvent(new Event('astro:after-swap'));
  assert.equal(browserDiagnostics().navigation.completed, false);
  testDocument.dispatchEvent(new Event('astro:page-load'));
  assert.equal(browserDiagnostics().navigation.completed, true);
  const event = { exception: { values: [{ type: 'RangeError', value: 'Maximum call stack size exceeded.' }] } };
  const result = sentryOptions.beforeSend(event);
  assert.equal(result.contexts.browser_diagnostics.webAssemblySupported, true);
  for (const mode of ['browser', 'standalone', 'fullscreen']) {
    window.matchMedia = query => ({ matches: query === `(display-mode: ${mode})` });
    const diagnostic = sentryOptions.beforeSend(structuredClone(event));
    assert.equal(diagnostic.tags.display_mode, mode);
    assert.equal(diagnostic.tags.service_worker_controlled, 'true');
    analytics.captureSuccessfulSearch(context, {});
    assert.equal(completed.at(-1).properties.display_mode, mode);
    assert.equal(completed.at(-1).properties.service_worker_controlled, true);
  }
  delete window.matchMedia;
  assert.equal(browserDiagnostics().displayMode, 'unknown');
  assert.equal(events.length, before + 2);

  const hiddenTransition = { exception: { values: [{ type: 'Error', value: 'InvalidStateError: Transition was aborted because of invalid state. Document hidden' }] } };
  Object.defineProperty(testDocument, 'visibilityState', { configurable: true, value: 'hidden' });
  assert.equal(sentryOptions.beforeSend(structuredClone(hiddenTransition)), null);
  testDocument.dispatchEvent(Object.assign(new Event('astro:before-preparation'), { from: new URL('https://example.test/a'), to: new URL('https://example.test/b') }));
  assert.notEqual(sentryOptions.beforeSend(structuredClone(hiddenTransition)), null);
  testDocument.dispatchEvent(new Event('astro:page-load'));
  Object.defineProperty(testDocument, 'visibilityState', { configurable: true, value: 'visible' });
  assert.notEqual(sentryOptions.beforeSend(structuredClone(hiddenTransition)), null);
  Object.defineProperty(testDocument, 'visibilityState', { configurable: true, value: 'hidden' });
  assert.notEqual(sentryOptions.beforeSend(structuredClone(event)), null);
});

test('Sentryは既知の外部スクリプトの未処理例外だけを送信対象から外す', t => {
  const page = 'https://kippu-navi.com/logic';
  const originalWindow = globalThis.window, originalDocument = globalThis.document;
  globalThis.window = { location: new URL(page) };
  globalThis.document = testDocument;
  t.after(() => { globalThis.window = originalWindow; globalThis.document = originalDocument; });
  analytics.trackPageView();

  const unhandled = { handled: false, type: 'auto.browser.global_handlers.onerror' };
  function send(exception, ...causes) {
    return sentryOptions.beforeSend({
      request: { url: page + '?from=home' },
      exception: { values: [exception, ...causes] },
    });
  }
  function stack(...lines) {
    return { frames: defaultStackParser(lines.join('\n')) };
  }
  const tab = {
    type: 'Error', value: 'Invalid call to runtime.sendMessage(). Tab not found.',
    mechanism: { handled: false, type: 'auto.browser.global_handlers.onunhandledrejection' },
  };
  const config = {
    type: 'ReferenceError', value: "Can't find variable: CONFIG", mechanism: unhandled,
    stacktrace: stack(`updateGapFiller@${page}:311:46`, `updateFooterPositions@${page}:449:18`),
  };
  const inset = {
    type: 'ReferenceError', value: "Can't find variable: currentInset", mechanism: unhandled,
    stacktrace: stack(`init@${page}:471:29`, `global code@${page}:488:7`),
  };
  const scroll = {
    type: 'TypeError', value: "undefined is not an object (evaluating 'window.webkit.messageHandlers.scrollEventHandler.postMessage')",
    mechanism: { handled: false, type: 'auto.browser.browserapierrors.setTimeout' },
    stacktrace: stack(`sendScrollEvent@${page}:20:57`, `@${page}:42:28`),
  };
  const ad = {
    type: 'ReferenceError', value: 'imobile_jsonp_callback_0ec74d5a0353 is not defined', mechanism: unhandled,
    stacktrace: stack('    at https://spnativeapi-tls.i-mobile.co.jp/api/ad_spot.ashx?callback=imobile_jsonp_callback_0ec74d5a0353:1:1'),
  };
  for (const exception of [tab, config, inset, scroll, ad]) {
    assert.equal(send(exception), null, exception.value);
    assert.ok(send({ ...exception, mechanism: { handled: true, type: 'generic' } }));
    assert.ok(send({ ...exception, value: '別の例外' }));
    assert.ok(send(exception, { type: 'Error', value: '計算エラー' }));
  }
  assert.equal(send({
    ...config, mechanism: { handled: false, type: 'auto.browser.browserapierrors.addEventListener' },
    stacktrace: stack(`updateGapFiller@${page}:296:46`, `updateFooterPositions@${page}:434:18`, `@${page}:449:28`),
  }), null);
  assert.ok(send({ ...tab, stacktrace: stack(`init@${page}:1:1`) }));
  assert.ok(send({ ...config, stacktrace: stack(`updateGapFiller@${page}:1:1`, `render@${page}:2:1`) }));
  assert.ok(send({ ...inset, stacktrace: stack('init@https://kippu-navi.com/_astro/app.js:1:1', 'global code@https://kippu-navi.com/_astro/app.js:2:1') }));
  assert.ok(send({ ...scroll, stacktrace: undefined }));
  assert.ok(send({ ...ad, stacktrace: stack('    at https://kippu-navi.com/api/ad_spot.ashx:1:1') }));
  assert.ok(send({ ...ad, stacktrace: stack('    at https://spnativeapi-tls.i-mobile.co.jp/api/ad_spot.ashx.js:1:1') }));
});

test('入力条件による計算エラーはSentryに送らずPostHogの業務エラーに記録する', t => {
  const originalWindow = globalThis.window, originalDocument = globalThis.document;
  globalThis.document = testDocument;
  t.after(() => { globalThis.window = originalWindow; globalThis.document = originalDocument; });
  const before = events.length;
  const sameStation = '乗車駅と降車駅が同じです';
  const tooLong = '途中駅を含む駅数が上限の2999駅を超えています。経路を短くしてください。';
  for (const [capability, source, message, expectedCode] of [
    ['ticket', 'api', sameStation, 'path_invalid'],
    ['pass', 'api', sameStation, 'path_invalid'],
    ['ticket', 'worker', sameStation, 'path_invalid'],
    ['pass', 'worker', sameStation, 'path_invalid'],
    ['ticket', 'worker', tooLong, 'path_invalid'],
    ['pass', 'worker', tooLong, 'path_invalid'],
    ['ticket', 'worker', '運賃が未登録です: 会社線: A - B', 'fare_unregistered'],
    ['pass', 'worker', '私鉄定期運賃が見つかりません: A - B', 'fare_unregistered'],
    ['ticket', 'worker', '延長経路の探索量が上限を超えました。通常モードで計算するか経路を指定し直してください', 'extension_search_limit'],
  ]) {
    const searchSurface = message === sameStation ? 'split' : 'fare';
    const path = searchSurface === 'split' ? '/split/auto/' : '/fare/';
    globalThis.window = { location: new URL(path + capability, 'https://example.test') };
    const destinationStation = message === sameStation ? '東京' : '大宮';
    const context = {
      capability, searchId: 'business-error', startedAt: performance.now(), searchType: capability,
      search: { searchSurface, searchUrl: window.location.href, originStation: '東京', destinationStation, routeStations: ['東京', destinationStation] },
    };
    const httpStatus = source === 'api' ? 400 : undefined;
    const recorded = completed.length;
    analytics.captureSearchError(new SearchOperationError({
      message, code: classifyCalculationError(message, httpStatus), source, httpStatus, capability,
      stage: 'calculation', retryable: false, retryCount: 0, workerRestartCount: 0,
    }), context);
    assert.equal(events.length, before, message);
    assert.equal(completed.length, recorded + 1);
    assert.equal(completed.at(-1).name, 'search_completed');
    assert.equal(completed.at(-1).properties.outcome, 'business_error');
    assert.equal(completed.at(-1).properties.error_code, expectedCode);
  }
  assert.equal(classifyCalculationError('必要なパラメーター(from, to)が不足しています', 400), 'calculation_failed');
});

test('リロード後の同じ検索だけを元障害に結び付け、成功・失敗を記録する', async t => {
  const { saveEngineReload } = await import('../../src/lib/engine-reload-diagnostics.ts');
  const originalLocation = globalThis.location, originalStorage = globalThis.sessionStorage;
  const originalWindow = globalThis.window;
  const storage = new Map();
  globalThis.sessionStorage = { getItem: key => storage.get(key) ?? null, setItem: (key, value) => storage.set(key, value), removeItem: key => storage.delete(key) };
  globalThis.location = new URL('https://example.test/split/auto/ticket?from=東京&to=熱海');
  globalThis.window = { location: globalThis.location };
  t.after(() => { globalThis.location = originalLocation; globalThis.sessionStorage = originalStorage; globalThis.window = originalWindow; });
  const failure = { failureId: 'before-reload', diagnostics: { workerUrl: '/old-worker.js' } };
  saveEngineReload(failure);
  const makeContext = () => ({ capability: 'ticket', searchId: 'after', startedAt: performance.now(), searchType: 'ticket', search: { searchSurface: 'split', searchUrl: location.href, originStation: '東京', destinationStation: '熱海', routeStations: ['東京', '熱海'] } });
  location.search = '?from=東京&to=横浜';
  analytics.captureSuccessfulSearch(makeContext(), {});
  assert.equal(completed.at(-1).properties.engine_reload, undefined);
  location.search = '?from=東京&to=熱海';
  analytics.captureSuccessfulSearch({ ...makeContext(), search: { ...makeContext().search, searchUrl: 'https://example.test/split/auto/ticket?from=old&to=search' } }, {});
  assert.equal(completed.at(-1).properties.engine_reload, undefined);
  analytics.captureSuccessfulSearch(makeContext(), {});
  assert.equal(completed.at(-1).properties.reload_failure_id, 'before-reload');
  assert.equal(completed.at(-1).properties.reload_outcome, 'success');
  analytics.captureSuccessfulSearch(makeContext(), {});
  assert.equal(completed.at(-1).properties.engine_reload, undefined);
  saveEngineReload(failure);
  analytics.captureSearchError(new Error('unexpected failure'), makeContext());
  assert.equal(completed.at(-1).properties.reload_outcome, 'system_error');
  assert.equal(events.at(-1).contexts.engine_reload.failureId, 'before-reload');
  saveEngineReload(failure);
  const now = Date.now();
  t.mock.method(Date, 'now', () => now + 31 * 60_000);
  analytics.captureSuccessfulSearch(makeContext(), {});
  assert.equal(completed.at(-1).properties.engine_reload, undefined);
});
