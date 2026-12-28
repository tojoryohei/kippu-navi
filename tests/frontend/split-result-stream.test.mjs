import assert from 'node:assert/strict';
import test from 'node:test';
import { createSplitResultStream } from '../../src/lib/split-result-stream.ts';
import { appendSplitResults, replaceSplitResults } from '../../src/lib/append-split-results.ts';

test('初回は即時、以降は件数・時間・終了で差分を通知する', () => {
  const events = [];
  let time = 0;
  const stream = createSplitResultStream(e => events.push(e), 7, 'ticket', 'auto', () => time);
  const accept = id => stream.accept(JSON.stringify({ normal: { fare: 100 }, results: [{ id }] }));
  accept(0);
  assert.equal(events.length, 1);
  accept(0); // 重複
  for (let i=1; i<50; i++) accept(i);
  assert.equal(events.length, 1);
  accept(50);
  assert.equal(events[1].result.results.length, 50);
  assert.equal(events[1].result.normal, undefined);
  time=100; accept(51);
  assert.equal(events.length, 3);
  accept(52); stream.flush(); stream.flush();
  assert.equal(events.length, 4);
  assert.deepEqual(events.flatMap(e => e.result.results).map(p => p.id), Array.from({length:53}, (_,i)=>i));
  assert.ok(events.every(e => e.type === 'partial_result' && e.requestId === 7));
});

test('追加時に分割前運賃・先頭結果・順序を維持して重複を除く', () => {
 const first = { normal: { fare: 100 }, results: [{ totalFare: 80, segments: ['A','B'] }] };
 const next = { normal: undefined, results: [...first.results, { totalFare: 80, segments: ['A','C'] }] };
 const result = appendSplitResults(first,next);
 assert.equal(result.normal, first.normal);
 assert.equal(result.results[0], first.results[0]);
 assert.equal(result.results.length,2);
 assert.equal(first.results.length,1);
});

test('暫定結果の置換は直前の分割案を残さない', () => {
  const events = [];
  const stream = createSplitResultStream(e => events.push(e), 3, 'ticket', 'auto', () => 0);
  stream.accept(JSON.stringify({
    normal: { fare: 300 },
    replace: true,
    provisional: true,
    results: [{ id: 'provisional', totalAmount: 300 }],
  }));
  stream.accept(JSON.stringify({
    normal: { fare: 300 },
    replace: true,
    provisional: true,
    results: [{ id: 'better', totalAmount: 200 }],
  }));
  stream.accept(JSON.stringify({
    normal: { fare: 300 },
    replace: true,
    results: [{ id: 'final-a', totalAmount: 200 }],
  }));
  stream.accept(JSON.stringify({ results: [{ id: 'final-b', totalAmount: 200 }] }));
  stream.flush();
  assert.equal(events[0].result.replace, true);
  assert.equal(events[2].result.provisional, undefined);
  assert.equal(events[0].result.provisional, true);
  assert.deepEqual(events.flatMap(e => e.result.results).map(p => p.id), ['provisional', 'better', 'final-a', 'final-b']);
  const replaced = replaceSplitResults(
    { normal: { fare: 300 }, results: [{ id: 'provisional' }] },
    { normal: { fare: 300 }, results: [{ id: 'better' }] },
  );
  assert.deepEqual(replaced.results.map(p => p.id), ['better']);
});

test('表示要約が同じでも途中経路が違う解は保持する', () => {
 const plan = { totalFare: 80, segments: ['A','B'] };
 const first = { normal: { fare: 100 }, results: [{ ...plan, id: 'A-X-B' }] };
 const delta = { normal: undefined, results: [{ ...plan, id: 'A-Y-B' }] };
 assert.equal(appendSplitResults(first,delta).results.length,2);
});

test('値下がりと確定で暫定案を差し替え、同じ券面も確定案に含める', () => {
  const events = [];
  const stream = createSplitResultStream(e => events.push(e.result), 4, 'ticket', 'auto', () => 0);
  const send = (id, replace, provisional) =>
    stream.accept(JSON.stringify({ results: [{ id }], replace, provisional }));
  send(1, true, true);
  send(2, true, true);
  send(3, false, true);
  stream.flush();
  send(4, false, true); // 未送信のまま確定するので破棄する。
  send(2, true, false); // 暫定案と同じ券面も再送できる。
  send(3, false, false);
  stream.flush();

  assert.deepEqual(events.map(e => [e.results.map(p => p.id), !!e.replace, !!e.provisional]), [
    [[1], true, true],
    [[2], true, true],
    [[3], false, true],
    [[2], true, false],
    [[3], false, false],
  ]);
  const first = { normal: { fare: 300 }, results: events[0].results };
  const better = replaceSplitResults(first, events[1]);
  assert.equal(better.normal, first.normal);
  assert.deepEqual(better.results, [{ id: 2 }]);
});

test('同額案の追記は確定時の置換まで暫定扱いを保ち、未送信の暫定案を混ぜない', () => {
  const events = [];
  const stream = createSplitResultStream(e => events.push(e.result), 4, 'ticket', 'auto', () => 0);
  const send = (id, replace, provisional) =>
    stream.accept(JSON.stringify({ results: [{ id }], replace, provisional }));
  send(1, true, true);
  send(2, false, true);
  stream.flush();
  send(3, false, true);
  send(4, true, false);
  stream.flush();
  assert.deepEqual(events.map(e => [e.results.map(p => p.id), !!e.replace, !!e.provisional]), [
    [[1], true, true],
    [[2], false, true],
    [[4], true, false],
  ]);
});
