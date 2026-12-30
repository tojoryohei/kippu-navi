/* eslint-disable security/detect-non-literal-fs-filename -- リポジトリ内のビルド資材だけを参照する。 */
import assert from 'node:assert/strict';
import test from 'node:test';
import { readFileSync } from 'node:fs';

// prepare-local-engine後に実行し、WASM・グラフ・Goランタイムのビルドを揃える。
const assets = new URL('../../public/engine/', import.meta.url);
await import(new URL('wasm_exec.js', assets).href);
const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(readFileSync(new URL('main.wasm', assets)), go.importObject);
go.run(instance);
for (const capability of ['Ticket', 'Pass']) {
  const bytes = readFileSync(new URL(`${capability.toLowerCase()}_graph_data.bin`, assets));
  const ptr = globalThis[`prepare${capability}GraphBuffer`](bytes.length);
  new Uint8Array(instance.exports.mem.buffer).set(bytes, ptr);
  assert.ok(globalThis[`init${capability}GraphFromBuffer`](bytes.length));
}
const sorted = plans => plans.map(plan => JSON.stringify(plan)).sort();
function check(invoke) {
  const collected = JSON.parse(invoke());
  assert.equal(collected.error, undefined);
  const chunks = [];
  const completion = JSON.parse(invoke(json => chunks.push(JSON.parse(json))));
  assert.equal(completion.error, undefined);
  assert.equal(completion.streamed, true);
  const expected = collected.data || collected;
  const finals = chunks.filter(chunk => !chunk.provisional);
  const actual = finals.flatMap(chunk => chunk.results);
  assert.deepEqual(sorted(actual), sorted(expected.results));
  assert.deepEqual((finals[0] ?? chunks[0]).normal, expected.normal);
  assert.equal(new Set(actual.map(p => p.totalFare ?? p.totalAmount)).size, 1);
  return { ...expected, chunks };
}

test('オフラインの乗車券・定期券・IC定期券で逐次結果と全件結果が一致する', () => {
  for (const [maxSplits, forbidden] of [[1, []], [0, ['赤羽']]]) {
    check(callback => globalThis.calculateOptimalSplitTicket(JSON.stringify({from:'東京', to:'大宮', maxSplits, noSplitStations:forbidden}), callback));
  }
  for (const [isIc, months] of [[false, 1], [true, 6]]) {
    const request = JSON.stringify({ from: '新茂原', to: '茂原', months, isIc });
    const { results } = check(cb => globalThis.calculateOptimalSplitPass(request, cb));
    const restored = check(cb => globalThis.reconstructAndCalculatePass(JSON.stringify({splitPaths: [['新茂原', '茂原']], months, isIc}), cb));
    assert.deepEqual(sorted(results), sorted(restored.results));
  }
});

test('東京〜大宮では通し券、値下がり、確定の順に表示を置き換える', () => {
  const { chunks } = check(cb => globalThis.calculateOptimalSplitTicket(JSON.stringify({from:'東京', to:'大宮'}), cb));
  const firstFinal = chunks.findIndex(chunk => !chunk.provisional);
  assert.ok(firstFinal > 0);
  assert.ok(chunks.slice(firstFinal).every(chunk => !chunk.provisional));
  assert.deepEqual(chunks.filter(c => c.replace).map(c => [!!c.provisional, c.results[0].totalAmount]), [
    [true, 620], [true, 610], [false, 610],
  ]);
  const lastUpdate = chunks.findLastIndex(c => c.provisional && c.replace);
  const plans = events => events.flatMap(c => c.results);
  assert.deepEqual(plans(chunks.slice(lastUpdate, firstFinal)), plans(chunks.slice(firstFinal)));
});

test('オンラインの詳細復元で乗車券・定期券・IC定期券の全解が一致する', () => {
  for (const [from, to, fare] of [['函館', '東森', 1210], ['荻窪', '新大阪', 8980]]) {
    const { normal, results } = check(cb => globalThis.reconstructAndCalculateTicket(JSON.stringify({splitPaths:[[from, to]]}), cb));
    assert.equal(normal.totalAmount, fare);
    assert.ok(results.length > 0);
    for (const plan of results) assert.equal(plan.totalAmount, fare);
  }
  for (const isIc of [false, true]) check(callback => globalThis.reconstructAndCalculatePass(JSON.stringify({splitPaths:[['新茂原', '茂原']], months:1, isIc}), callback));
});

test('分割前運賃の失敗で両自動計算を途中通知前に終了する', () => {
  const expected = '指定された駅間はJR在来線のみで繋がっていません。経路入力検索を利用してください。';
  const callbacks = [];
  const callback = json => callbacks.push(JSON.parse(json));
  // 分割を先に計算すると、重複した始点で別のエラーになる。
  const splitPath = JSON.stringify({splitPaths:[['稚内', '稚内', '青森']],months:1});
  for (const invoke of [
    cb => globalThis.calculateOptimalSplitTicket(JSON.stringify({from:'稚内', to:'青森'}), cb),
    cb => globalThis.reconstructAndCalculateTicket(splitPath, cb),
    cb => globalThis.calculateOptimalSplitPass(JSON.stringify({ from: '稚内', to: '青森', months: 1, isIc: false }), cb),
    cb => globalThis.reconstructAndCalculatePass(splitPath, cb),
  ]) {
    for (const cb of [undefined, callback]) {
      const response = JSON.parse(invoke(cb));
      assert.equal(response.error, expected);
      assert.equal(response.results, undefined);
    }
  }
  assert.deepEqual(callbacks, []);
});

test('追加経路で最安となる区間の分割前運賃と各券の復元額が一致する', () => {
  for (const [a, b, fare] of [
    ['函館', '東森', 1210],
    ['穂積', '高蔵寺', 1170],
    ['井原市', '児島', 3740],
    ['国府津', '岡崎', 4510],
  ]) {
    for (const pair of [[a, b], [b, a]]) {
      const response = JSON.parse(globalThis.reconstructAndCalculateTicket(JSON.stringify({splitPaths:[pair]})));
      assert.equal(response.error, undefined);
      const { normal, results } = response.data ?? response;
      assert.equal(normal.totalAmount, fare);
      assert.ok(results.length > 0);
      for (const plan of results) assert.equal(plan.totalAmount, fare);
    }
  }
});

test('東京〜大宮で暫定額を更新し、全同額案の券面がオンラインの一括復元と一致する', () => {
  const events = [];
  const response = JSON.parse(globalThis.calculateOptimalSplitTicket(JSON.stringify({from:'東京', to:'大宮'}),
    json => events.push(JSON.parse(json))));
  assert.equal(response.streamed, true);
  assert.equal(events[0].provisional, true);
  assert.equal(events[0].results[0].totalAmount, 620);
  let pending = [];
  const finals = [];
  for (const event of events) {
    if (event.provisional) {
      assert.equal(finals.length, 0);
      if (event.replace) pending = [];
      pending.push(...event.results);
    } else {
      assert.equal(!!event.replace, finals.length === 0);
      finals.push(...event.results);
    }
  }
  assert.equal(finals.length, 9);
  assert.deepEqual(pending, finals);
  assert.ok(finals.every(plan => plan.totalAmount === 610));
  const paths = finals.map(plan => ['東京', ...plan.segments.map(s => s.end)]);
  const online = check(cb => globalThis.reconstructAndCalculateTicket(JSON.stringify({splitPaths:paths}), cb));
  assert.deepEqual(sorted(online.results), sorted(finals));
});

test('両券種の経路指定計算は発売額と計算時間を返し、候補駅は同じ形式で返す', () => {
  const stationNames = ['日暮里', '尾久', '赤羽'];
  for (const kind of ['Ticket', 'Pass']) {
    const path = kind === 'Ticket'
      ? { fullPath: stationNames.map(stationName => ({ stationName, lineName: null })) }
      : { stationNames, months: 3 };
    const request = { ...path, calculationMode: 'normal' };
    const fare = JSON.parse(globalThis[`calculateRoute${kind}`](JSON.stringify(request)));
    const split = JSON.parse(globalThis[`calculateRouteSplit${kind}`](JSON.stringify(request)));
    const candidates = JSON.parse(globalThis[`calculateRouteSplit${kind}`](JSON.stringify({ ...request, candidatesOnly: true })));
    assert.deepEqual(candidates.names, ['尾久']);
    assert.ok(fare.time >= 0 && split.time >= 0);
    assert.equal(fare.data.totalAmount, split.data.normal.fare);
    assert.equal(fare.data.totalAmount, fare.data.fare + (fare.data.charge ?? 0) + (fare.data.barrierFreeFee ?? 0));
    // 尾久経由の入力は7.6 km、通常モードで採用する王子経由は7.4 km。
    const distance = entries => entries.reduce((sum, entry) => sum + entry.eigyoKilo, 0);
    assert.equal(distance(fare.data.inputDistances), 76);
    assert.equal(distance(fare.data.correctedDistances), 74);
    assert.equal(fare.data.totalEigyoKilo, 74);
  }
});

test('定期券の分割回数と分割禁止駅を反映し、端末内検索の駅列から同じ券面を復元する', () => {
  for (const [from, to, months, isIc] of [
    ['名古屋', '津', 1, false],
    ['国府津', '岡崎', 3, false],
    ['京都', '奈良', 6, false],
    ['東京', '大宮', 3, true],
  ]) {
    const options = { from, to, months, isIc, maxSplits: 1, noSplitStations: ['赤羽'] };
    const local = check(cb => globalThis.calculateOptimalSplitPass(JSON.stringify(options), cb));
    const splitPaths = local.results.map(plan => [from, ...plan.segments.map(segment => segment.end)]);
    if (from === '名古屋') assert.deepEqual(splitPaths, [['名古屋', '四日市', '津']]);
    const restored = check(cb => globalThis.reconstructAndCalculatePass(JSON.stringify({ splitPaths, months, isIc }), cb));
    assert.deepEqual(restored.normal, local.normal);
    assert.deepEqual(sorted(restored.results), sorted(local.results));
    for (const plan of local.results) {
      assert.ok(plan.segments.length <= 2);
      assert.ok(plan.segments.every(segment => segment.end !== '赤羽'));
      assert.equal(plan.totalAmount, plan.segments.reduce((sum, segment) => sum + segment.totalAmount, 0));
    }
  }
});

test('両券種で同駅・不明駅・不正な分割回数を同じエラーにする', () => {
  for (const [values, message] of [
    [{ to: '東京' }, '乗車駅と降車駅が同じです'],
    [{ to: '未登録駅' }, '存在しない駅名が含まれています'],
    [{ maxSplits: 11 }, 'maxSplitsは0以上10以下で指定してください'],
  ]) {
    const request = JSON.stringify({ from: '東京', to: '大宮', months: 1, ...values });
    for (const calculate of [globalThis.calculateOptimalSplitTicket, globalThis.calculateOptimalSplitPass]) {
      assert.deepEqual(JSON.parse(calculate(request)), { error: message });
    }
  }
});

test('両券種の経路指定で駅数不足と上限超過を区別する', () => {
  for (const [count, message] of [
    [1, '経路には少なくとも2つの駅が必要です'],
    [3000, '途中駅を含む駅数が上限の2999駅を超えています。経路を短くしてください。'],
  ]) {
    const stationNames = Array(count).fill('東京');
    const fullPath = stationNames.map(stationName => ({ stationName, lineName: null }));
    for (const calculate of [globalThis.calculateRouteTicket, globalThis.calculateRouteSplitTicket]) {
      assert.equal(JSON.parse(calculate(JSON.stringify({ fullPath }))).error, message);
    }
    for (const calculate of [globalThis.calculateRoutePass, globalThis.calculateRouteSplitPass]) {
      assert.equal(JSON.parse(calculate(JSON.stringify({ stationNames, months: 1 }))).error, message);
    }
  }
});

test('経路指定で隣接しない駅を渡した場合は駅IDを表示せず訂正を促す', () => {
  const stationNames = ['東京', '大阪'];
  const fullPath = stationNames.map(stationName => ({ stationName, lineName: null }));
  for (const response of [
    globalThis.calculateRoutePass(JSON.stringify({ stationNames, calculationMode: 'uncorrect', months: 1 })),
    globalThis.calculateRouteTicket(JSON.stringify({ fullPath, calculationMode: 'uncorrect' })),
  ]) {
    assert.deepEqual(JSON.parse(response), { error: '指定された経路に直接つながっていない駅があります。経路を確認してください。' });
  }
});
