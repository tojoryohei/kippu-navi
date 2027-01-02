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

test('東京〜新大阪の最安計算は100km超の割引の会社条件を両年度で判定する', () => {
    const stations = [...tokai, ...'三島 （東）新富士 静岡 掛川 浜松 豊橋 三河安城 名古屋 岐阜羽島 米原 京都 新大阪'.split(' ')];
    for (const fareEdition of ['2026', '2028']) {
        for (const [discountId, fare, applied] of [
            ['zipangu30', 6230, true], ['student', 7120, true], ['otona30', 8910, false],
            ['zipangu20', 7120, true], ['disability', 4450, true], ['otona05', 8910, false],
        ]) {
            const result = calculate(stations, { discountId, fareEdition, calculationMode: 'cheapest' });
            assert.equal(result.error, undefined);
            assert.deepEqual([result.data.fare, result.data.discountApplied], [fare, applied]);
        }
    }
});

test('2028年版の山陽新幹線を含む長距離の割引は通し・分割とも探索上限内で確定する', () => {
    const himeji = [...tokai, ...'三島 （東）新富士 静岡 掛川 浜松 豊橋 三河安城 名古屋 岐阜羽島 米原 京都 新大阪 新神戸 西明石 姫路'.split(' ')];
    const hakata = [...himeji, ...'相生 岡山 新倉敷 福山 新尾道 三原 東広島 広島 新岩国 徳山 新山口 厚狭 新下関 小倉 博多'.split(' ')];
    for (const [stations, discountId, fare] of [
        [himeji, 'student', 8150], [himeji, 'disability', 5090],
        [hakata, 'disability', 7590], [[...hakata].reverse(), 'zipangu30', 10620],
    ]) {
        const fullPath = stations.map(stationName => ({ stationName, lineName: 'シンカ' }));
        const options = { fullPath, fareEdition: '2028', calculationMode: 'cheapest', discountId };
        const through = calculate([], options);
        assert.equal(through.error, undefined);
        assert.equal(through.data.fare, fare);
        const split = JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify(options)));
        assert.equal(split.error, undefined);
        assert.equal(split.data.results[0].totalFare, fare);
    }
});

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

test('名古屋から鶴舞への延長で折り返し控除が成立し、120km以下になる券を両方向で残す', () => {
    const stations = ['磐田', '豊田町', '天竜川', '浜松', '豊橋', '三河安城', '名古屋'];
    for (const fareEdition of ['2026', '2028']) {
        for (const reverse of [false, true]) {
            const path = reverse ? [...stations].reverse() : stations;
            const fullPath = path.map(stationName => ({ stationName }));
            const options = { fullPath, fareEdition, discountId: 'disability' };
            const normal = calculate([], options).data;
            assert.deepEqual([normal.totalEigyoKilo, normal.fare], [1201, 1150]);
            const result = calculate([], { ...options, calculationMode: 'cheapest' });
            assert.equal(result.error, undefined);
            const ticket = result.data;
            assert.deepEqual([ticket.totalEigyoKilo, ticket.fare], [1191, 990]);
            assert.equal(reverse ? ticket.departureStation : ticket.arrivalStation, '鶴舞');
        }
    }
});

test('東京近郊区間の身障割引で発側の延長と分割による値下がりを取りこぼさない', () => {
    for (const [stations, passengerType, departure, fare, total] of [
        ['武蔵浦和 西浦和 北朝霞 新座 東所沢 新秋津 新小平 西国分寺 国立 立川 日野 豊田 八王子 片倉 八王子みなみ野 相原 （横）橋本 相模原 矢部 淵野辺 古淵 町田', 'adult', '熊谷', 1040, 1040],
        ['十日市場 長津田 成瀬 町田 古淵 淵野辺 矢部 相模原 （横）橋本 相原 八王子みなみ野 片倉 八王子 豊田 日野 立川 国立 西国分寺 新小平 新秋津 東所沢 新座 北朝霞', 'child', '下曽我', 600, 560],
        ['的場 笠幡 武蔵高萩 高麗川 東飯能 金子 箱根ケ崎 東福生 拝島 小宮 北八王子 八王子 片倉 八王子みなみ野 相原 （横）橋本 南橋本 上溝 番田 原当麻 下溝 相武台下 入谷 海老名 厚木 社家 門沢橋 倉見 宮山 寒川 香川 北茅ケ崎 茅ケ崎 辻堂 藤沢', 'adult', '的場', 1790, 1200],
    ]) {
        const fullPath = stations.split(' ').map(stationName => ({ stationName }));
        const options = { fullPath, fareEdition: '2026', calculationMode: 'cheapest', passengerType, discountId: 'disability' };
        const through = calculate([], options);
        assert.equal(through.error, undefined);
        assert.deepEqual([through.data.departureStation, through.data.fare], [departure, fare]);
        const split = JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify(options)));
        assert.equal(split.error, undefined);
        assert.equal(split.data.results[0].totalFare, total);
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
        for (const fareEdition of ['2026', '2028']) {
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

test('第157条第1項第26号の大阪〜西明石は現行版の最安分割だけで在来線駅を候補にする', () => {
    const fullPath = [
        ['大阪', 'トウカ'], ['新大阪', 'シンカ'], ['新神戸', 'シンカ'], ['西明石', ''],
    ].map(([stationName, lineName]) => ({ stationName, lineName }));
    const run = options => JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify({
        fullPath, calculationMode: 'cheapest', ...options,
    })));
    const candidates = run({ candidatesOnly: true });
    for (const name of ['塚本', '三ノ宮', '元町']) assert.ok(candidates.names.includes(name));
    const { normal, results } = run({ fareEdition: '2026' }).data;
    assert.equal(normal.fare, 960);
    assert.equal(results[0].totalFare, 830);
    assert.deepEqual(results[0].segments.map(s => [s.departureStation, s.arrivalStation, s.fare.fare]),
        [['大阪', '元町', 420], ['元町', '西明石', 410]]);
    const blocked = run({ noSplitStations: candidates.names }).data;
    assert.deepEqual(blocked.results[0].segments.map(s => s.fare), [normal]);
    for (const options of [{ calculationMode: 'normal' }, { fareEdition: '2028' }]) {
        assert.deepEqual(run({ ...options, candidatesOnly: true }).names, ['新大阪', '新神戸']);
    }
    const next = run({ fareEdition: '2028' }).data;
    assert.equal(next.normal.fare, calculate([], { fullPath, fareEdition: '2028', calculationMode: 'cheapest' }).data.fare);
    assert.ok(next.results.every(p => p.segments.some(s => s.fare.printedViaLines.includes('新幹線'))));
});

test('大阪〜姫路を灘で分けても西明石〜姫路は新幹線経由を維持する', () => {
    const stations = ['大阪', '新大阪', '新神戸', '西明石', '姫路'];
    const lines = ['トウカ', 'シンカ', 'シンカ', 'シンカ'];
    for (const reverse of [false, true]) {
        const names = reverse ? [...stations].reverse() : stations;
        const codes = reverse ? [...lines].reverse() : lines;
        const fullPath = names.map((stationName, i) => ({ stationName, lineName: codes.at(i) ?? '' }));
        const result = JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify({
            fullPath, calculationMode: 'cheapest', fareEdition: '2026',
        })));
        assert.equal(result.error, undefined);
        const plan = result.data.results.find(p => p.segments.length === 2 && p.segments[0].arrivalStation === '灘');
        assert.equal(plan?.totalFare, 1380);
        const via = plan.segments[reverse ? 0 : 1].fare.printedViaLines;
        assert.deepEqual(reverse ? via.slice(0, 3) : via.slice(-3), reverse ? ['姫路', '新幹線', '西明石'] : ['西明石', '新幹線', '姫路']);
    }
});

test('分割禁止駅は辰野〜塩尻の乗車経路の後に別経路の途中駅を進行方向順に並べる', () => {
    const okaya = ['川岸', '岡谷', 'みどり湖'];
    const ono = ['信濃川島', '（中）小野'];
    for (const [via, other] of [[okaya, ono], [ono, okaya]]) {
        const stations = ['羽場', '伊那新町', '宮木', '辰野', ...via, '塩尻', '洗馬'];
        const list = names => JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify({
            fullPath: names.map(stationName => ({ stationName })), calculationMode: 'cheapest', candidatesOnly: true,
        }))).names;
        assert.deepEqual(list(stations), ['伊那新町', '宮木', '辰野', ...via, ...other, '塩尻']);
        assert.deepEqual(list(stations.toReversed()), ['塩尻', ...via.toReversed(), ...other.toReversed(), '辰野', '宮木', '伊那新町']);
    }
});

test('岡谷経由の羽場〜洗馬は最安モードで小野分割を併用できる', () => {
    const stations = ['羽場', '伊那新町', '宮木', '辰野', '川岸', '岡谷', 'みどり湖', '塩尻', '洗馬'];
    for (const names of [stations, [...stations].reverse()]) {
        const fullPath = names.map(stationName => ({ stationName }));
        const run = options => JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify({
            fullPath, calculationMode: 'cheapest', fareEdition: '2026', ...options,
        })));
        const { normal, results } = run({ maxSplits: 1 }).data;
        assert.equal(normal.fare, 530);
        assert.equal(results[0].totalFare, 500);
        assert.deepEqual(results[0].segments.map(s => [s.fare.departureStation, s.fare.arrivalStation, s.fare.fare]),
            [[names[0], '（中）小野', 250], ['（中）小野', names.at(-1), 250]]);
        assert.equal(run({ noSplitStations: ['（中）小野'] }).data.results[0].totalFare, 530);
        for (const calculationMode of ['normal', 'uncorrect']) {
            assert.deepEqual(run({ calculationMode, candidatesOnly: true }).names, names.slice(1, -1));
        }
    }
});

test('長与着の券で現川経由の道ノ尾まで乗れるが、本川内経由の浦上までは乗れない', () => {
    const run = stations => JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify({
        fullPath: stations.map(stationName => ({ stationName })), calculationMode: 'cheapest', fareEdition: '2026',
    }))).data.results[0];
    const stop = run(['西諫早', '喜々津', '市布', '肥前古賀', '現川', '浦上', '西浦上', '道ノ尾']);
    assert.equal(stop.totalFare, 450);
    assert.equal(stop.segments[0].fare.arrivalStation, '長与');
    const through = run(['西諫早', '喜々津', '東園', '大草', '本川内', '長与', '（長）高田', '道ノ尾', '西浦上', '浦上']);
    assert.equal(through.totalFare, 560);
    assert.equal(through.segments.at(-1).fare.arrivalStation, '浦上');
});

test('第69条第1項第6号の米原経由は最安モードで湖西線の分割券も比べる', () => {
    const stations = '山科 大津 膳所 石山 （東）瀬田 南草津 草津 栗東 守山 野洲 篠原 近江八幡 安土 能登川 稲枝 河瀬 南彦根 彦根 米原 坂田 田村 長浜 虎姫 河毛 高月 木ノ本 余呉 近江塩津'.split(' ');
    const run = options => JSON.parse(globalThis.calculateRouteSplitTicket(JSON.stringify({
        fullPath: stations.map(stationName => ({ stationName })), calculationMode: 'cheapest',
        fareEdition: '2026', maxSplits: 1, ...options,
    })));
    const { normal, results } = run({}).data;
    assert.equal(normal.fare, 1340);
    assert.equal(results[0].totalFare, 1230);
    assert.deepEqual(results[0].segments.map(s => [s.fare.departureStation, s.fare.arrivalStation, s.fare.fare]),
        [['山科', 'おごと温泉', 240], ['おごと温泉', '近江塩津', 990]]);
    assert.equal(run({ noSplitStations: ['おごと温泉'] }).data.results[0].totalFare, 1270);
    for (const calculationMode of ['normal', 'uncorrect']) {
        assert.deepEqual(run({ calculationMode, candidatesOnly: true }).names, stations.slice(1, -1));
    }
});
