# 連絡乗車券の割引照合記録（2026-12-03）

対象は探索グラフ内の会社線を含む普通乗車券。通常検索と分割検索の各券について、乗継割引と利用者が指定する割引を区別する。

## 学割の判定と券面

JR東海の旅客連絡運輸規則第17条・第53条では、JR区間と指定の連絡会社線区間の営業キロを別々に判定する。それぞれ100 kmを超える場合に該当部分が2割引になる。同規則の列挙のうち現グラフの会社は青い森鉄道と近畿日本鉄道。きっぷナビでは各社の普通券に対する学割を判定し、JR各社との連絡運輸の発売可否は判定条件に含めない。[旅客連絡運輸規則](https://railway.jr-central.co.jp/ticket-rule/carriage/_pdf/07.pdf)

| その券で学割を適用した運賃 | 表示 |
|---|---|
| JRのみ | [学割] |
| 私鉄のみ | [社学割] |
| JRと私鉄 | [鉄社学割] |
| 適用なし | 学割表示なし |

運賃計算結果の appliedDiscount は適用した割引を返す。学割の場合は student、studentPrivate、studentBoth で適用先を区別する。通常券と各分割券で独立に判定する。割引適用がない券では省略する。

## 公式資料で照合できた例

| 大人普通券 | 会社境界で2枚購入 | 連絡券1枚 |
|---|---:|---:|
| 福井―越前花堂―六条 | 320円 | 180円 |
| 福井―越前花堂―一乗谷 | 380円 | 260円 |
| 福井―越前花堂―越前大野 | 760円 | 760円 |
| 金沢―津幡―中津幡 | 420円 | 390円 |

[ハピラインふくいの運賃表](https://www.hapi-line.co.jp/timetable/fare)・[金沢発](https://www.ishikawa-railway.jp/station/kanazawa/)・[津幡発](https://www.ishikawa-railway.jp/station/tsubata/)

ハピラインふくいとIRいしかわ鉄道の規則では、小児運賃の計算に使う大人運賃に乗継割引普通旅客運賃を含む。各社線の端数処理、特定小児運賃、JR区間を含む連絡券の計算条件も確認する。[ハピライン旅客営業規則](https://www.hapi-line.co.jp/files/uploads/20240316%E6%97%85%E5%AE%A2%E5%96%B6%E6%A5%AD%E8%A6%8F%E5%89%87__2.pdf#page=20)・[IR旅客営業規則](https://www.ishikawa-railway.jp/ticket/rule/pdf/rule202504.pdf#page=23)

JR西日本は株主優待の対象を同社の営業路線に限り、他の割引との重複適用にも制限を設ける。福井―六条の連絡券180円にそのまま優待率を掛ける根拠にはできない。[株主優待制度Q&A](https://www.westjr.co.jp/company/ir/stock/shareholder/faq.html)

## 会社別に追加確認できた条件

- 青い森鉄道は2026年3月14日にJR東日本・IGRとの乗継割引を廃止した。青い森線自体の学割は同社線内の距離で判定し、2割引後の10円未満を切り上げる。[運賃改定](https://aoimorirailway.com/unchin-kaitei)・[学生割引普通乗車券](https://aoimorirailway.com/unchin-kippu/waribiki/rule03)
- 近鉄は片道101 km以上の普通運賃を学生・生徒に対して2割引とする。[近鉄の乗車券案内](https://www.kintetsu.co.jp/gyoumu/kippu/jousyaken/jousyaken.html)
- 鹿島臨海鉄道の荒野台―鹿島神宮には大人380円・小児190円の設定がある。現グラフの水戸―鹿島サッカースタジアムに適用する根拠にはならない。[鹿島臨海鉄道の運賃表](https://www.rintetsu.co.jp/fare_chart)
- 土佐くろしお鉄道は、単独の障害者割引について自社線部分を距離によらず扱う。智頭急行のJR連絡には両社の営業キロを通算して101 km以上という条件がある。一律にJR部分だけを割り引く計算では網羅できない。[土佐くろしお鉄道](https://www.tosakuro.com/discounts-handicap)・[智頭急行](https://www.chizukyu.co.jp/chizukyu/tokutoku/handicapped/)

## 探索グラフ19社の普通片道券の学割

- **確認・実装**　青い森鉄道、近畿日本鉄道。会社ごとの連続乗車区間が100 kmを超える場合に適用する。
- **普通券は対象外と明記**　[えちごトキめき鉄道](https://www.echigo-tokimeki.co.jp/faq/)。土佐くろしお鉄道の窪川以西については[高知県立中村高校の学割証案内](https://www.kochinet.ed.jp/kennakamura-jh/mt/kou/files/9c6966663c64ee3775678377e11645c5.pdf)が対象外と説明している。
- **別の券種で学生割引を確認**　[あいの風とやま鉄道](https://ainokaze.co.jp/ticket/discount)、[IGRいわて銀河鉄道](https://igr.jp/wp-content/themes/igr/assets/pdf/igr_term01_alter.pdf#page=20)、[東京メトロ](https://www.tokyometro.jp/ticket/terms/pdf/ryokyaku_eigyo_230228.pdf#page=4)では通学用の割引回数券。福岡市地下鉄で確認した学割案内は定期券。これらを普通片道券には適用しない。
- **普通片道券の発売条件を特定できなかった会社**　北越急行、鹿島臨海鉄道、しなの鉄道、愛知環状鉄道、JR東海交通事業（城北線）、伊勢鉄道、IRいしかわ鉄道、ハピラインふくい、京都丹後鉄道、智頭急行、松浦鉄道。一部の会社の補充券様式には学割欄があるが、自社運賃を割り引く根拠には用いない。

11社の現グラフ上の同一会社連続区間は、最長でも京都丹後鉄道の89.3 km。自社区間が100 kmを超える学割の判定には影響しない。

## 今回の乗継運賃と個人向け割引

対象表の最長区間は福井―計石27.0 km、金沢―和倉温泉71.0 km、西日暮里―金町10.9 km。JR線を含む連絡券で単独の身体障害者割引を受ける距離条件には達しない。学割・ジパング・大人の休日倶楽部についても現行の計算対象区間では距離条件を満たさない。[ハピラインの規則・別表](https://www.hapi-line.co.jp/files/uploads/250613_%E6%97%85%E5%AE%A2%E5%96%B6%E6%A5%AD%E8%A6%8F%E5%89%87.pdf#page=53)・[IRの単独利用条件](https://www.ishikawa-railway.jp/ticket/ticket_others/index.html)・[東京メトロの割引基準](https://www.tokyometro.jp/ticket/terms/pdf/shintai_shogai_240801.pdf#page=1)

JR東日本・西日本の株主優待は各社の営業路線内が対象。福井―六条の1枚は180円。境界で分けてJR側の優待を使う場合は、ハピライン170円とJRの優待運賃70円で240円になる。[JR西日本の株主優待](https://www.westjr.co.jp/company/ir/stock/shareholder/faq.html)・[JR東日本の株主優待](https://www.jreast.co.jp/company/ir/information/treat01/)
