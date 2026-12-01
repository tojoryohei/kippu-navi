import test from 'node:test';
import assert from 'node:assert/strict';
import { createHash, webcrypto } from 'node:crypto';
import { readFileSync } from 'node:fs';
import vm from 'node:vm';
import { manifestResponse, normalizeLaunch } from '../../src/pwa/manifest.mjs';
import { fetchEngineAsset } from '../../workers/frontend.mjs';

const origin = 'https://kippu-navi.com';
test('マニフェストは任意のURLや追跡パラメーターを受け付けず計算条件を保持する', async () => {
  const launch = '/split/route/pass?route=東京[東海道]熱海&months=3&noSplitStation=品川&noSplitStation=品川&utm_source=x';
  const request = new Request(`${origin}/manifest.webmanifest?${new URLSearchParams({ launch })}`);
  const response = manifestResponse(request);
  const manifest = await response.json();
  const target = new URL(manifest.start_url, origin);
  assert.equal(manifest.id, manifest.start_url);
  assert.equal(target.searchParams.get('route'), '東京[東海道]熱海');
  assert.equal(target.searchParams.get('months'), '3');
  assert.deepEqual(target.searchParams.getAll('noSplitStation'), ['品川']);
  assert.equal(target.searchParams.has('utm_source'), false);
  assert.equal(manifest.display, 'standalone');
  for (const unsafe of ['//evil.test/', '/\\evil.test/', '/api/split/auto/pass', 'https://evil.test/', '/missing', '/%2e%2e/api']) {
    assert.equal(normalizeLaunch(unsafe, origin), '/');
  }
  assert.equal(normalizeLaunch('/guide?from=東京', origin), '/guide');
});
test('旧month付き起動URLをmonthsへ統一し、両方ある場合はmonthsを優先する', () => {
  assert.equal(normalizeLaunch('/split/auto/pass?month=1', origin), '/split/auto/pass?months=1');
  assert.equal(normalizeLaunch('/fare/pass?month=6&months=3', origin), '/fare/pass?months=3');
});
test('版を厳密に指定したエンジンリクエストは現行の配信版で代用しない', async () => {
  let calls = 0;
  const response = await fetchEngineAsset(new Request(`${origin}/engine/${'a'.repeat(64)}/main.wasm`, { headers: { 'X-Kippu-Exact-Asset': '1' } }), {
    fetch: () => { calls++; return new Response(null, { status: 404 }); },
  });
  assert.equal(response.status, 404);
  assert.equal(calls, 1);
});

const source = readFileSync('src/pwa/service-worker.js', 'utf8');
const sha = body => createHash('sha256').update(body).digest('hex');
function worker({ fail = '', mismatch = '', quota = false, readFail = '', windows = [{ id: 'current' }] } = {}) {
  const events = new Map();
  const stores = new Map([['kippu-pwa-old', new Map()], ['unrelated', new Map()]]);
  const bodies = new Map([['/', 'html-v1'], ['/data/downloads/distances.csv', 'station,eigyoDeciKm\r\n東京,0'], ['/data/downloads/distances.json', '{"records":[]}'], ['/engine/v1/main.wasm', 'wasm-v1'], ['/_astro/font.woff2', 'font-v1'], ['/deployment.json', '{"enginePath":"/engine/v1"}']]);
  const requests = [];
  const notifications = [];
  let offline = false;
  let applied = 0;
  const caches = {
    keys: async () => [...stores.keys()], delete: async key => stores.delete(key),
    open: async key => {
      if (!stores.has(key)) stores.set(key, new Map());
      const store = stores.get(key);
      return { match: async url => {
        if (key === readFail) throw new Error('旧キャッシュの読み出し失敗');
        return store.get(url)?.clone();
      }, put: async (url, response) => {
        if (quota) throw new Error('QuotaExceededError');
        store.set(url, response.clone());
      } };
    },
  };
  const context = vm.createContext({
    RELEASE: { version: 'v1', assets: [...bodies].map(([url, body]) => ({ url, sha256: sha(body), size: body.length })) },
    self: { location: { origin }, registration: { waiting: { state: 'installed' } }, clients: { matchAll: async () => windows.map(client => ({ ...client, postMessage: message => notifications.push(message) })) }, skipWaiting: async () => { applied++; }, addEventListener: (name, handler) => { events.set(name, handler); } },
    crypto: webcrypto, caches, Response, Headers, URL, console: { debug() {} },
    fetch: async url => {
      requests.push(url);
      if (offline || url === fail) throw new Error('Network failure');
      return new Response(url === mismatch ? 'v2' : bodies.get(url));
    },
  });
  vm.runInContext(source, context);
  const run = async name => { let promise; events.get(name)({ waitUntil(p) { promise = p; } }); await promise; };
  return { stores, bodies, requests, notifications, run, get applied() { return applied; }, async message(type, path = '/changelog', messageOrigin = origin, sourceOrigin = origin) {
    let promise;
    let reply;
    events.get('message')({ origin: messageOrigin, data: { type }, source: { id: 'current', url: sourceOrigin + path }, ports: [{ postMessage(value) { reply = value; } }], waitUntil(value) { promise = value; } });
    await promise;
    return reply;
  }, setOffline() { offline = true; }, fetch(path, method = 'GET') {
    let response;
    events.get("fetch")({ request: new Request(new URL(path, origin), { method }), respondWith(p) { response = Promise.resolve(p); } });
    return response;
  } };
}
test('保存済みの一式はフォントとクエリに依存しないページをキャッシュし、API通信には介入しない', async () => {
  const sw = worker(); await sw.run('install');
  assert.ok(sw.stores.has('kippu-pwa-old')); // 待機中のWorkerは使用中の版を保持する。
  await sw.run('activate');
  assert.ok(!sw.stores.has('kippu-pwa-old'));
  assert.ok(sw.stores.has('unrelated'));
  const cachedEngine = await sw.fetch('/engine/v1/main.wasm');
  assert.equal(cachedEngine.headers.get('X-Kippu-Asset-Source'), 'service-worker-cache');
  assert.equal(await cachedEngine.text(), 'wasm-v1');
  sw.stores.get('kippu-pwa-v1').delete('/engine/v1/main.wasm');
  const fetchedEngine = await sw.fetch('/engine/v1/main.wasm');
  assert.equal(fetchedEngine.headers.get('X-Kippu-Asset-Source'), 'service-worker-network');
  assert.equal(await fetchedEngine.text(), 'wasm-v1');
  sw.setOffline();
  sw.stores.get('kippu-pwa-v1').delete('/engine/v1/main.wasm');
  const missingEngine = await sw.fetch('/engine/v1/main.wasm');
  assert.equal(missingEngine.status, 503);
  assert.equal(missingEngine.headers.get('X-Kippu-Asset-Source'), 'service-worker-unavailable');
  for (const path of ['/data/downloads/distances.csv', '/data/downloads/distances.json']) assert.equal(await (await sw.fetch(path)).text(), sw.bodies.get(path));
  assert.equal(await (await sw.fetch('/?from=東京')).text(), 'html-v1');
  assert.equal(await (await sw.fetch('/_astro/font.woff2')).text(), 'font-v1');
  for (const path of ['/api/split/auto/ticket', '/ingest/a', '/monitoring', '/manifest.webmanifest', '/sw.js', 'https://external.test/font']) assert.equal(sw.fetch(path), undefined);
  const mismatched = await sw.fetch('/engine/v2/main.wasm');
  assert.equal(mismatched.status, 404);
  assert.equal(mismatched.headers.get('X-Kippu-Asset-Source'), 'version-mismatch');
  sw.stores.get('kippu-pwa-v1').delete('/_astro/font.woff2');
  assert.equal((await sw.fetch('/_astro/font.woff2')).status, 503);
});

test('開発・プレビュー用ミドルウェアは静的HTMLの処理前にマニフェストを返す', async () => {
  const { pwaManifestPlugin } = await import('../../scripts/pwa-vite-plugin.mjs');
  for (const configure of [pwaManifestPlugin().configureServer, pwaManifestPlugin().configurePreviewServer]) {
    let middleware;
    assert.equal(configure({ middlewares: { use(handler) { middleware = handler; return this; } } }), undefined);
    let body;
    const headers = new Map();
    const response = { statusCode: 0, setHeader(name, value) { headers.set(name, value); }, end(value) { body = value; } };
    await middleware({ url: '/manifest.webmanifest?launch=%2Fsplit%2Fauto%2Fpass%3Fmonths%3D3', method: 'GET' }, response, () => assert.fail('must not reach static HTML'));
    assert.equal(response.statusCode, 200);
    assert.equal(JSON.parse(body).start_url, '/split/auto/pass?months=3');
    assert.match(headers.get('content-type'), /manifest/);
  }
});

test('版の状態は保存完了を通知し、旧方式の更新要求でも有効化を強制しない', async () => {
  const sw = worker();
  assert.equal((await sw.message('PWA_STATUS')).complete, false);
  await sw.run('install');
  assert.equal((await sw.message('PWA_STATUS')).complete, true);
  assert.equal(await sw.message('PWA_APPLY_UPDATE'), undefined);
  assert.equal(sw.applied, 0);
  assert.ok(sw.stores.has('kippu-pwa-old'));
  sw.stores.get('kippu-pwa-v1').delete('/_astro/font.woff2');
  assert.equal((await sw.message('PWA_STATUS')).complete, false);
});

test('メッセージはイベントのオリジンと送信元URLの両方がService Workerのオリジンと一致する必要がある', async () => {
  const sw = worker();
  await sw.run('install');
  for (const type of ['PWA_STATUS']) {
    for (const untrusted of ['https://evil.example', '', 'null']) {
      assert.equal(await sw.message(type, '/changelog', untrusted), undefined);
    }
    assert.equal(await sw.message(type, '/changelog', origin, 'https://evil.example'), undefined);
  }
  assert.equal(sw.applied, 0);
  assert.equal((await sw.message('PWA_STATUS')).complete, true);
  assert.equal(sw.applied, 0);
});

for (const [failure, stage, asset] of [
  [{ fail: '/_astro/font.woff2' }, '資材取得', '/_astro/font.woff2'],
  [{ mismatch: '/' }, '整合性検証', '/'],
  [{ quota: true }, '端末への保存', '/'],
]) {
  test(`インストール失敗時はキャッシュの破棄前に一時的なエラー詳細を通知する: ${stage}`, async () => {
    const sw = worker(failure);
    await assert.rejects(sw.run('install'));
    assert.equal(sw.notifications[0].type, 'PWA_FAILURE');
    assert.equal(sw.notifications[0].detail.stage, stage);
    assert.equal(sw.notifications[0].detail.asset, asset);
    assert.ok(sw.notifications[0].detail.message);
    assert.ok(!sw.stores.has('kippu-pwa-v1'));
    assert.ok(sw.stores.has('kippu-pwa-old'));
  });
}

function seedOld(sw, key = 'kippu-pwa-old') {
  const store = new Map([...sw.bodies].map(([url, body]) => [url, new Response(body)]));
  sw.stores.set(key, store);
  return store;
}

test('同じ資材は再利用し、変更・追加された資材だけを取得する', async () => {
  const sw = worker();
  const old = seedOld(sw);
  old.set('/', new Response('html-old'));
  old.delete('/deployment.json');
  await sw.run('install');
  assert.deepEqual(sw.requests.sort(), ['/', '/deployment.json']);
  assert.equal(await old.get('/').text(), 'html-old');
  sw.setOffline();
  assert.equal(await (await sw.fetch('/_astro/font.woff2')).text(), 'font-v1');
  assert.equal(await (await sw.fetch('/engine/v1/main.wasm')).text(), 'wasm-v1');
});

test('破損した旧キャッシュは再利用せず正常なデータを再取得する', async () => {
  const sw = worker();
  seedOld(sw).set('/_astro/font.woff2', new Response('corrupt'));
  await sw.run('install');
  assert.deepEqual(sw.requests, ['/_astro/font.woff2']);
  assert.equal(await (await sw.fetch('/_astro/font.woff2')).text(), 'font-v1');
});

for (const failure of ['内容不一致', '読み出し', 'ハッシュ検証']) {
  test(`旧候補の${failure}失敗は次の正常な候補へ進む`, async () => {
    const sw = worker({ readFail: failure === '読み出し' ? 'kippu-pwa-old' : '' });
    const old = seedOld(sw);
    if (failure === '内容不一致') old.set('/', new Response('corrupt'));
    if (failure === 'ハッシュ検証') old.set('/', { clone: () => ({ clone: () => ({ arrayBuffer: async () => { throw new Error('保存済みレスポンスの読み出し失敗'); } }) }) });
    seedOld(sw, 'kippu-pwa-older');
    await sw.run('install');
    assert.deepEqual(sw.requests, []);
  });
}

test('旧キャッシュの読み出し失敗でネットワーク取得へ進む', async () => {
  const sw = worker({ readFail: 'kippu-pwa-old' });
  seedOld(sw);
  await sw.run('install');
  assert.deepEqual(sw.requests.sort(), [...sw.bodies.keys()].sort());
});

test('別アプリのキャッシュを再利用しない', async () => {
  const sw = worker();
  seedOld(sw, 'unrelated');
  await sw.run('install');
  assert.deepEqual(sw.requests.sort(), [...sw.bodies.keys()].sort());
});

test('再利用資材の保存失敗はインストールを失敗させ旧版を維持する', async () => {
  const sw = worker({ quota: true });
  const old = seedOld(sw);
  await assert.rejects(sw.run('install'));
  assert.deepEqual(sw.requests, []);
  assert.equal(sw.notifications[0].detail.stage, '端末への保存');
  assert.equal(sw.stores.has('kippu-pwa-v1'), false);
  assert.equal(sw.stores.get('kippu-pwa-old'), old);
  assert.equal(await old.get('/_astro/font.woff2').text(), 'font-v1');
});

test('起動先の画面に対応する運賃オプションを保持する', () => {
  const query = 'passengerType=child&discountId=disability&departureSingleStation=true&arrivalSingleStation=true';
  assert.equal(normalizeLaunch('/fare/ticket?' + query, origin), '/fare/ticket?' + query);
  assert.equal(normalizeLaunch('/split/route/ticket?' + query, origin), '/split/route/ticket?passengerType=child&discountId=disability');
  assert.equal(normalizeLaunch('/split/auto/ticket?' + query, origin), '/split/auto/ticket');
});
