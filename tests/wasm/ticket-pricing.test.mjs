/* eslint-disable security/detect-non-literal-fs-filename -- ビルド済みのローカルWASMとグラフだけを読む。 */
import assert from 'node:assert/strict';
import test from 'node:test';
import { readFileSync } from 'node:fs';

const assets = new URL('../../public/engine/', import.meta.url);
await import(new URL('wasm_exec.js', assets).href);
const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(readFileSync(new URL('main.wasm', assets)), go.importObject);
go.run(instance);
const bytes = readFileSync(new URL('ticket_graph_data.bin', assets));
const ptr = globalThis.prepareTicketGraphBuffer(bytes.length);
new Uint8Array(instance.exports.mem.buffer).set(bytes, ptr);
assert.equal(globalThis.initTicketGraphFromBuffer(bytes.length), 'ok');
const tokai = ['東京','品川','新横浜','小田原','熱海'];
function calculate(stations, options = {}) {
    return JSON.parse(globalThis.calculateRouteTicket(JSON.stringify({ fullPath: stations.map(stationName => ({ stationName, lineName: 'シンカ' })), calculationMode: 'normal', ...options })));
}

test('宇治〜今宮は往復とも同距離の京都経由に補正し、補正禁止なら奈良経由を維持する', () => {
    // 最短擬制キロの候補は宇治発が奈良経由、今宮発が京都経由。
    const stations = [
        '宇治', 'ＪＲ小倉', '（奈）新田', '城陽', '長池', '山城青谷', '山城多賀', '玉水', '棚倉', '上狛',
        '木津', '平城山', '奈良', '（関）郡山', '大和小泉', '法隆寺', '王寺', '（関）三郷', '河内堅上',
        '高井田', '（関）柏原', '志紀', '八尾', '久宝寺', '加美', '平野', '東部市場前', '天王寺', '新今宮', '今宮',
    ];
    for (const path of [stations, [...stations].reverse()]) {
        const fullPath = path.map(stationName => ({ stationName }));
        const run = calculationMode => JSON.parse(globalThis.calculateRouteTicket(JSON.stringify({ fullPath, calculationMode, fareEdition: '2026' })));
        const normal = run('normal');
        assert.equal(normal.data.fare, 1120);
        assert.equal(normal.data.totalEigyoKilo, 665);
        assert.ok(normal.data.printedViaLines.includes('東海道'));
        assert.equal(run('uncorrect').data.fare, 1170);
    }
});

test('WASMの互換性、適用フラグ、未知値と小児不可割引', () => {
    const stations = tokai;
    const adult = calculate(stations);
    assert.equal(adult.error, undefined);
    assert.equal(adult.data.discountApplied, false);
    const student = calculate(stations, { discountId: 'student' });
    assert.equal(student.data.discountApplied, true);
    assert.equal(student.data.fare, Math.floor(adult.data.fare * 0.8 / 10) * 10);
    const child = calculate(stations, { passengerType: 'child', discountId: 'student' });
    assert.equal(child.data.discountApplied, false);
    assert.equal(child.data.fare, Math.floor(adult.data.fare / 20) * 10);
    assert.match(calculate(stations, { discountId: 'unknown' }).error, /不明な割引/);
    assert.match(calculate(stations, { passengerType: 'unknown' }).error, /不明な年齢区分/);
});

for (const mode of ['normal', 'cheapest', 'uncorrect']) {
    for (const [stations, originZone, destZone] of [
        [['東京', '品川', '新横浜', '小田原', '熱海'], '東京山手線内', null],
        [['東京', '品川', '新横浜', '小田原', '熱海', '三島', '（東）新富士', '静岡', '掛川', '浜松', '豊橋', '三河安城', '名古屋'], '東京都区内', '名古屋市内'],
        [['新大阪', '新神戸', '西明石', '姫路'], '大阪・新大阪', null],
    ]) {
        test(`単駅指定の発着別制御: ${stations[0]}→${stations.at(-1)} / ${mode}`, () => {
            for (const reverse of [false, true]) {
                const path = reverse ? [...stations].reverse() : stations;
                const zones = reverse ? [destZone, originZone] : [originZone, destZone];
                for (const departureSingleStation of [false, true]) {
                    for (const arrivalSingleStation of [false, true]) {
                        const result = calculate(path, { calculationMode: mode, departureSingleStation, arrivalSingleStation });
                        assert.equal(result.error, undefined);
                        const expected = [departureSingleStation ? path[0] : zones[0] ?? path[0], arrivalSingleStation ? path.at(-1) : zones[1] ?? path.at(-1)];
                        assert.deepEqual([result.data.departureStation, result.data.arrivalStation], expected);
                    }
                }
                // 同じ共有計算器への次のリクエストに指定を残さない。
                const baseline = calculate(path, { calculationMode: mode });
                assert.deepEqual([baseline.data.departureStation, baseline.data.arrivalStation], [zones[0] ?? path[0], zones[1] ?? path.at(-1)]);
            }
        });
    }
}

test('身障（単独）は会社線を含む経路を分割前に拒否し、JR線内では計算する', () => {
    const fullPath = [
        ['野辺地', '青い森鉄道'], ['青森', 'オウウ'], ['新青森', ''],
    ].map(([stationName, lineName]) => ({ stationName, lineName }));
    const message = '会社線を含む経路の身体障害者割引には対応していません。';
    for (const passengerType of ['adult', 'child']) {
        const options = { passengerType, discountId: 'disability', calculationMode: 'normal' };
        const request = JSON.stringify({ ...options, fullPath });
        assert.equal(JSON.parse(globalThis.calculateRouteSplitTicket(request)).error, message);
        for (const fareEdition of ['2026', '2028']) {
            assert.equal(calculate([], { ...options, fullPath, fareEdition }).error, message);
            assert.equal(calculate(tokai, { ...options, fareEdition }).data.discountApplied, true);
        }
    }
});

test('青い森鉄道とJRの学割適用先を分割券ごとに返す', () => {
    const fullPath = [
        ['目時', '青い森鉄道'], ['八戸', '青い森鉄道'], ['野辺地', '青い森鉄道'],
        ['青森', 'オウウ'], ['新青森', 'キタシ'], ['奥津軽いまべつ', 'キタシ'], ['木古内', ''],
    ].map(([stationName, lineName]) => ({ stationName, lineName }));
    const request = { fullPath, calculationMode: 'normal', discountId: 'student',
        maxSplits: 1, noSplitStations: ['八戸', '野辺地', '新青森', '奥津軽いまべつ'] };
    const result = JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify(request)));
    assert.equal(result.error, undefined);
    assert.equal(result.data.normal.appliedDiscount, 'studentBoth');
    const plan = result.data.results.find(plan => plan.segments.length === 2);
    assert.deepEqual(plan.segments.map(segment => segment.fare.appliedDiscount), ['studentPrivate', 'student']);
    assert.equal(plan.segments[0].fare.fare, 2960);
});

test('越前花堂で分割すると連絡運賃の対象から外れる', () => {
    const fullPath = [
        { stationName: '福井', lineName: 'ふくい' },
        { stationName: '越前花堂', lineName: 'エツホ' },
        { stationName: '六条', lineName: '' },
    ];
    const result = JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify({
        fullPath, calculationMode: 'normal', maxSplits: 1,
    })));
    assert.equal(result.error, undefined);
    assert.equal(result.data.normal.fare, 180);
    const coupon = path => calculate([], { fullPath: path, discountId: 'west50' }).data;
    assert.equal(coupon(fullPath).fare, 180);
    assert.equal(coupon(fullPath).discountApplied, false);
    assert.equal(coupon(fullPath.slice(1)).fare, 70);
    const price = path => calculate([], { fullPath: path }).data.fare;
    assert.equal(price(fullPath.slice(0, 2)) + price(fullPath.slice(1)), 320);
    assert.ok(result.data.results.every(plan => plan.totalFare >= 180));
});

test('博多で地下鉄に乗り継ぐ場合は姪浜止まりでも通し運賃を比較する', () => {
    const fullPath = [
        ['南小倉', 'ニツホ'], ['西小倉', 'カコシ'], ['小倉', 'シンカ'], ['博多', '地下鉄空港'],
        ['姪浜', 'チクヒ２'], ['下山門', ''],
    ].map(([stationName, lineName]) => ({ stationName, lineName }));
    const through = calculate([], { fullPath });
    assert.equal(through.error, undefined);
    assert.equal(through.data.fare, 1690);
    assert.equal(through.data.totalEigyoKilo, 805);
    const request = { fullPath: fullPath.slice(0, -1), calculationMode: 'normal', maxSplits: 1 };
    const fare = calculate([], request);
    assert.equal(fare.error, undefined);
    assert.equal(fare.data.fare, 1520);
    const split = JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify(request)));
    assert.equal(split.error, undefined);
    assert.equal(split.data.normal.fare, fare.data.fare);
    assert.ok(split.data.results.some(plan => plan.segments.length === 1 && plan.totalFare === 1520));
    assert.ok(split.data.results.some(plan => plan.segments.length === 2 && plan.totalFare === 1520));
});

test('しなの鉄道は長野支線の前後を通算する', () => {
    const fullPath = [
        ['小諸', 'しなの鉄道'], ['篠ノ井', 'シンエ３'], ['今井', 'シンエ３'], ['川中島', 'シンエ３'],
        ['安茂里', 'シンエ３'], ['長野', '北しなの'], ['豊野', ''],
    ].map(([stationName, lineName]) => ({ stationName, lineName }));
    for (const fareEdition of ['2026', '2028']) {
        const result = calculate([], { fullPath, fareEdition });
        assert.equal(result.error, undefined);
        assert.equal(result.data.fare, 1410);
    }
});

test('北千住〜綾瀬の単独発着を拒否し、券ごとにJRと千代田線を判定する', () => {
    const path = [
        ['田端', 'ヤマテ２'], ['西日暮里', 'メトロ千代'], ['北千住', 'シヨハ'],
        ['綾瀬', 'シヨハ'], ['亀有', ''],
    ].map(([stationName, lineName]) => ({ stationName, lineName }));
    for (const fareEdition of ['2026', '2028']) {
        for (const calculationMode of ['normal', 'cheapest', 'uncorrect']) {
            const options = { fareEdition, calculationMode };
            for (const names of [['北千住', '綾瀬'], ['綾瀬', '北千住']]) {
                const fullPath = names.map(stationName => ({ stationName, lineName: 'シヨハ' }));
                assert.match(calculate([], { ...options, fullPath }).error, /再考：要求区間誤り/);
                const split = JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify({ ...options, fullPath })));
                assert.match(split.error, /再考：要求区間誤り/);
            }
            const metro = calculate([], { ...options, fullPath: path.slice(1, 4), discountId: 'east40' }).data;
            assert.equal(metro.fare, 210);
            assert.equal(metro.discountApplied, false);
            assert.deepEqual(metro.printedViaLines, ['千代田線']);
            const connection = calculate([], { ...options, fullPath: path.slice(0, 4) }).data;
            assert.equal(connection.fare, 340);
            assert.equal(connection.correctedDistances[0].eigyoKilo, 68);
            const beyond = calculate([], { ...options, fullPath: path.slice(1) }).data;
            assert.equal(beyond.fare, 360);
            assert.equal(beyond.correctedDistances[0].eigyoKilo, 43);
        }
    }
});

test('100km超の割引は近郊区間内でも入力区間の外側へ延長できる', () => {
    const stations = '東京 有楽町 新橋 浜松町 田町 高輪ゲートウェイ 品川 大井町 大森 蒲田 川崎 鶴見 新子安 東神奈川 横浜 保土ケ谷 東戸塚 戸塚 大船 藤沢 辻堂 茅ケ崎 平塚 大磯 二宮 国府津 鴨宮 小田原'.split(' ');
    const fullPath = stations.map((stationName, i) => ({ stationName, lineName: i < stations.length - 1 ? 'トウカ' : '' }));
    for (const fareEdition of ['2026', '2028']) {
        const options = { fullPath, fareEdition, calculationMode: 'cheapest', discountId: 'disability' };
        const result = JSON.parse(globalThis.calculateRouteTicket(JSON.stringify(options)));
        assert.equal(result.error, undefined);
        const ticket = result.data;
        assert.deepEqual([ticket.departureStation, ticket.arrivalStation, ticket.fare], ['東京山手線内', '熱海', 1040]);
        assert.equal(ticket.inputDistances[2].eigyoKilo, 839);
        assert.equal(ticket.correctedDistances[2].eigyoKilo, 1046);
        assert.equal(ticket.validDays, 1);
        assert.equal(ticket.stopoverRestriction, '下車前途無効');
        const split = JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify(options)));
        assert.equal(split.error, undefined);
        assert.equal(split.data.normal.fare, ticket.fare);
        const [segment] = split.data.results[0].segments;
        assert.deepEqual([segment.departureStation, segment.arrivalStation], ['東京', '小田原']);
        assert.equal(segment.fare.arrivalStation, '熱海');
    }
});

test('採用した分割券の全項目が同じ利用区間の単独計算と一致する', () => {
    // 連絡券を含む分割と、市内発着で利用駅と券面の駅が異なる分割を比較する。
    const routes = [
        [
            ['目時', '青い森鉄道'], ['八戸', '青い森鉄道'], ['野辺地', '青い森鉄道'],
            ['青森', 'オウウ'], ['新青森', 'キタシ'], ['奥津軽いまべつ', 'キタシ'], ['木古内', ''],
        ],
        [...tokai, '三島', '（東）新富士', '静岡', '掛川', '浜松', '豊橋', '三河安城', '名古屋']
            .map(name => [name, 'シンカ']),
    ];
    for (const route of routes) {
        const fullPath = route.map(([stationName, lineName]) => ({ stationName, lineName }));
        fullPath.at(-1).lineName = '';
        for (const fareEdition of ['2026']) {
            for (const calculationMode of ['normal', 'uncorrect']) {
                const options = { fareEdition, calculationMode };
                const result = JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify({ fullPath, ...options, maxSplits: 1 })));
                assert.equal(result.error, undefined);
                const plan = result.data.results.find(p => p.segments.length === 2);
                assert.ok(plan, '通し券だけでは遅延作成を検証できない');
                for (const segment of plan.segments) {
                    const start = fullPath.findIndex(s => s.stationName === segment.departureStation);
                    const end = fullPath.findIndex(s => s.stationName === segment.arrivalStation);
                    const path = [...fullPath.slice(start, end), { stationName: segment.arrivalStation, lineName: '' }];
                    const ticket = calculate([], { ...options, fullPath: path });
                    assert.equal(ticket.error, undefined);
                    const face = { ...ticket.data };
                    delete face.inputDistances;
                    delete face.correctedDistances;
                    delete face.totalAmount;
                    assert.deepEqual(segment.fare, face);
                }
            }
        }
    }
});
