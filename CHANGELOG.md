# Changelog

## [6.9.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.9...kippu-navi-v6.9.0) (2027-01-01)


### Features

* 乗車券の最安モードにおける割引延長探索と経路補正を改善する ([#1560](https://github.com/tojoryohei/kippu-navi/issues/1560)) ([ef1940c](https://github.com/tojoryohei/kippu-navi/commit/ef1940cd7937d8f25c7c6978519921866bb01c5e))

## [6.8.9](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.8...kippu-navi-v6.8.9) (2026-12-31)


### Bug Fixes

* 身体障害者割引（単独）の運賃計算をJR線内に限定する ([#1557](https://github.com/tojoryohei/kippu-navi/issues/1557)) ([a497ed7](https://github.com/tojoryohei/kippu-navi/commit/a497ed7b2cce7fbe948896a160ed84a655ecc14a))

## [6.8.8](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.7...kippu-navi-v6.8.8) (2026-12-30)


### Bug Fixes

* しなの鉄道の通算運賃と北千住〜綾瀬の事業者・発売判定を修正する ([#1552](https://github.com/tojoryohei/kippu-navi/issues/1552)) ([cd38956](https://github.com/tojoryohei/kippu-navi/commit/cd3895690da14589f9b953987c3c3ef9bd2fce6c))

## [6.8.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.6...kippu-navi-v6.8.7) (2026-12-30)


### Bug Fixes

* 博多で地下鉄に乗り継ぐ場合に小倉の折返し特例を適用する ([#1550](https://github.com/tojoryohei/kippu-navi/issues/1550)) ([cdebbbc](https://github.com/tojoryohei/kippu-navi/commit/cdebbbc30c9877a451818e0878862af0410a9248))

## [6.8.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.5...kippu-navi-v6.8.6) (2026-12-30)


### Bug Fixes

* 業務エラーの判定漏れと定期券の会社線入力チェックを修正する ([#1547](https://github.com/tojoryohei/kippu-navi/issues/1547)) ([be59e52](https://github.com/tojoryohei/kippu-navi/commit/be59e5247d8366d47301c98fd7ae8d7391054b84))

## [6.8.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.4...kippu-navi-v6.8.5) (2026-12-30)


### Bug Fixes

* 博多南線の定期券・会社線の学割・第70条の経路補正について記事の説明を修正 ([#1540](https://github.com/tojoryohei/kippu-navi/issues/1540)) ([c13f107](https://github.com/tojoryohei/kippu-navi/commit/c13f1071527e3e97c8b96297fe974af9b5b40c3b))

## [6.8.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.3...kippu-navi-v6.8.4) (2026-12-30)


### Bug Fixes

* 計算準備でWorkerの起動を待っているときに限り一度だけ再試行する ([#1535](https://github.com/tojoryohei/kippu-navi/issues/1535)) ([a57e044](https://github.com/tojoryohei/kippu-navi/commit/a57e04420fc7c89885d51b438aea44ff647c0221))

## [6.8.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.2...kippu-navi-v6.8.3) (2026-12-29)


### Bug Fixes

* 外部スクリプトに由来する既知の5種類の例外をSentryの送信対象から除外する ([#1532](https://github.com/tojoryohei/kippu-navi/issues/1532)) ([f99a122](https://github.com/tojoryohei/kippu-navi/commit/f99a12275c031a1ed1764ee1cda5c731df509c87))

## [6.8.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.1...kippu-navi-v6.8.2) (2026-12-29)


### Bug Fixes

* 乗車券の自動分割検索で長距離経路のスタック超過を防ぐ ([#1529](https://github.com/tojoryohei/kippu-navi/issues/1529)) ([aa156c7](https://github.com/tojoryohei/kippu-navi/commit/aa156c7784648b624912105456042c2382c7420d))

## [6.8.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.8.0...kippu-navi-v6.8.1) (2026-12-29)


### Bug Fixes

* 旧WebKitでWorker内の動的importに失敗した場合に更新を案内する ([#1526](https://github.com/tojoryohei/kippu-navi/issues/1526)) ([cdcacfd](https://github.com/tojoryohei/kippu-navi/commit/cdcacfd6488338506e49bc0a166315f5c5d3da03))

## [6.8.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.7.1...kippu-navi-v6.8.0) (2026-12-28)


### Features

* 運賃計算・分割検索の解説記事を拡充し、サイト内の案内を再編 ([#1522](https://github.com/tojoryohei/kippu-navi/issues/1522)) ([c1a5658](https://github.com/tojoryohei/kippu-navi/commit/c1a5658c9e4ebefb37d526a8ea53cfdf375336cb))

## [6.7.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.7.0...kippu-navi-v6.7.1) (2026-12-27)


### Bug Fixes

* 乗車券1枚の自動検索で市内接続と経由駅による最安経路の取りこぼしを修正 ([#1509](https://github.com/tojoryohei/kippu-navi/issues/1509)) ([8de25f6](https://github.com/tojoryohei/kippu-navi/commit/8de25f6a52ddd9250cb50774b39041fef8b4e193))

## [6.7.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.6.4...kippu-navi-v6.7.0) (2026-12-26)


### Features

* 乗車券の自動分割検索に拡張ダイクストラ法を導入 ([#1501](https://github.com/tojoryohei/kippu-navi/issues/1501)) ([de1d708](https://github.com/tojoryohei/kippu-navi/commit/de1d70898e41fa5899499f9612cf0190b507bc75))

## [6.6.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.6.3...kippu-navi-v6.6.4) (2026-12-26)


### Performance Improvements

* 乗車券の最安運賃計算における経路補正とメモリ確保を最適化 ([#1499](https://github.com/tojoryohei/kippu-navi/issues/1499)) ([ac71e88](https://github.com/tojoryohei/kippu-navi/commit/ac71e887a84df55de2b00e698d3a7d0230580d3d))

## [6.6.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.6.2...kippu-navi-v6.6.3) (2026-12-26)


### Bug Fixes

* 乗車券1枚の運賃比較に経由駅グループで絞った迂回経路を加える ([#1487](https://github.com/tojoryohei/kippu-navi/issues/1487)) ([a8c3135](https://github.com/tojoryohei/kippu-navi/commit/a8c3135c335828f131be5ec6b8aeabeb10a7a5d8))

## [6.6.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.6.1...kippu-navi-v6.6.2) (2026-12-25)


### Bug Fixes

* 2028年版定期の特定運賃0を未設定として扱う ([#1472](https://github.com/tojoryohei/kippu-navi/issues/1472)) ([c645093](https://github.com/tojoryohei/kippu-navi/commit/c645093b7c5b98ee03f0a325c78d12b9ee3dd937))

## [6.6.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.6.0...kippu-navi-v6.6.1) (2026-12-24)


### Bug Fixes

* 2028年版の大阪市内で大阪〜新大阪の往復控除を止める ([#1466](https://github.com/tojoryohei/kippu-navi/issues/1466)) ([486257b](https://github.com/tojoryohei/kippu-navi/commit/486257bf6889fb943b74257a56fe89c59cd8f424))

## [6.6.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.5.7...kippu-navi-v6.6.0) (2026-12-23)


### Features

* 2028年3月運賃改定版の運賃計算を追加 ([#1460](https://github.com/tojoryohei/kippu-navi/issues/1460)) ([637c0a6](https://github.com/tojoryohei/kippu-navi/commit/637c0a6ad1d0a3ea9906620de1a65609e2a4a84a))

## [6.5.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.5.6...kippu-navi-v6.5.7) (2026-12-23)


### Bug Fixes

* 経路自動検索で乗車券1枚の最安運賃を事前計算と復元で共通化する ([#1456](https://github.com/tojoryohei/kippu-navi/issues/1456)) ([e22384a](https://github.com/tojoryohei/kippu-navi/commit/e22384a60f20a826e82c736c21788149caf9129b))

## [6.5.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.5.5...kippu-navi-v6.5.6) (2026-12-20)


### Bug Fixes

* データ一覧の新幹線停車駅を修正 ([#1423](https://github.com/tojoryohei/kippu-navi/issues/1423)) ([a06e05a](https://github.com/tojoryohei/kippu-navi/commit/a06e05a1396f9aa9f3eff14694a773b0dc17f5be))

## [6.5.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.5.4...kippu-navi-v6.5.5) (2026-12-20)


### Bug Fixes

* 画面遷移時のi-mobile広告の二重読み込みを防ぐ ([#1420](https://github.com/tojoryohei/kippu-navi/issues/1420)) ([b6b0351](https://github.com/tojoryohei/kippu-navi/commit/b6b035125edf4816d70a06b49683521bc55b9d59))

## [6.5.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.5.3...kippu-navi-v6.5.4) (2026-12-19)


### Performance Improvements

* 乗車券の最安検索で不要な延長探索を省き、第69条の候補漏れを修正 ([#1417](https://github.com/tojoryohei/kippu-navi/issues/1417)) ([745e2ec](https://github.com/tojoryohei/kippu-navi/commit/745e2ec68ac8b1e3b9f3d24ba160f732e176b1f0))

## [6.5.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.5.2...kippu-navi-v6.5.3) (2026-12-18)


### Performance Improvements

* 大都市近郊区間の経路探索で作業用配列を再利用 ([#1405](https://github.com/tojoryohei/kippu-navi/issues/1405)) ([654fc1d](https://github.com/tojoryohei/kippu-navi/commit/654fc1da238ffa854fc4169cca9b822f76d5aa28))

## [6.5.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.5.1...kippu-navi-v6.5.2) (2026-12-18)


### Bug Fixes

* 大都市近郊区間で運賃と距離が同じ場合に入力経路を維持する ([#1403](https://github.com/tojoryohei/kippu-navi/issues/1403)) ([c6daa71](https://github.com/tojoryohei/kippu-navi/commit/c6daa7150e2ad7a6dc090deac1a35505728905a8))

## [6.5.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.5.0...kippu-navi-v6.5.1) (2026-12-17)


### Bug Fixes

* OIDC 経由の分割検索でエッジキャッシュを復旧する ([#1387](https://github.com/tojoryohei/kippu-navi/issues/1387)) ([1dee71a](https://github.com/tojoryohei/kippu-navi/commit/1dee71ae230641c7c850c56cff76a2a0c82b1d06))

## [6.5.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.4.0...kippu-navi-v6.5.0) (2026-12-17)


### Features

* PC画面の左右にi-mobile広告を表示 ([#1384](https://github.com/tojoryohei/kippu-navi/issues/1384)) ([ab10b5b](https://github.com/tojoryohei/kippu-navi/commit/ab10b5b6e2475129d86f2551b863e194facce8b9))

## [6.4.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.3.10...kippu-navi-v6.4.0) (2026-12-17)


### Features

* Workers から Cloud Run への認証を OIDC に移行する ([#1381](https://github.com/tojoryohei/kippu-navi/issues/1381)) ([c776451](https://github.com/tojoryohei/kippu-navi/commit/c776451e115505480d848bf46c6b57abcdffe467))

## [6.3.10](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.3.9...kippu-navi-v6.3.10) (2026-12-16)


### Bug Fixes

* 新幹線と在来線で同一区間を往復する経路の重複を検出 ([#1371](https://github.com/tojoryohei/kippu-navi/issues/1371)) ([48c940a](https://github.com/tojoryohei/kippu-navi/commit/48c940aa25b14930c4c96da9b01113c002784f10))

## [6.3.9](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.3.8...kippu-navi-v6.3.9) (2026-12-15)


### Bug Fixes

* 定期券の分割候補を期間別の最小キロ単価で絞り込む ([#1366](https://github.com/tojoryohei/kippu-navi/issues/1366)) ([78ade05](https://github.com/tojoryohei/kippu-navi/commit/78ade05802c921b85bc67c9ad6afc4ed71ce4ed2))

## [6.3.8](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.3.7...kippu-navi-v6.3.8) (2026-12-14)


### Bug Fixes

* 本文リンクとパンくずの装飾を統一し、新規タブのリンクにアイコンを表示する ([#1358](https://github.com/tojoryohei/kippu-navi/issues/1358)) ([1f8c45e](https://github.com/tojoryohei/kippu-navi/commit/1f8c45ec733980a8207efb92353c821beb360886))

## [6.3.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.3.6...kippu-navi-v6.3.7) (2026-12-14)


### Bug Fixes

* データページの幅を解説記事に揃える ([#1355](https://github.com/tojoryohei/kippu-navi/issues/1355)) ([3e550b0](https://github.com/tojoryohei/kippu-navi/commit/3e550b08758ecc97c45446861b9d154bd29bca08))

## [6.3.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.3.4...kippu-navi-v6.3.5) (2026-12-13)


### Bug Fixes

* 大都市近郊区間の最安運賃候補に地方交通線のみの経路を採用 ([#1345](https://github.com/tojoryohei/kippu-navi/issues/1345)) ([5a6942a](https://github.com/tojoryohei/kippu-navi/commit/5a6942ae299db4c8b8f8c7d62ac2609b49766cbd))

## [6.3.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.3.2...kippu-navi-v6.3.3) (2026-12-12)


### Bug Fixes

* 第69条の区間内で完結する経路を定期券の最安候補に含める ([#1323](https://github.com/tojoryohei/kippu-navi/issues/1323)) ([285806d](https://github.com/tojoryohei/kippu-navi/commit/285806d0d0c58ef4b14fc5f02e6f40191b2e5d20))

## [6.3.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.3.1...kippu-navi-v6.3.2) (2026-12-12)


### Bug Fixes

* 定期券の分割探索で距離上限の丸め誤差を防ぐ ([#1319](https://github.com/tojoryohei/kippu-navi/issues/1319)) ([147f456](https://github.com/tojoryohei/kippu-navi/commit/147f4563ca20256e51fd029f36109258c4937e4b))

## [6.2.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.2.0...kippu-navi-v6.2.1) (2026-12-07)


### Bug Fixes

* 記事カテゴリの重複表示を解消し、運賃計算ページの説明を明確化 ([#1284](https://github.com/tojoryohei/kippu-navi/issues/1284)) ([b61da16](https://github.com/tojoryohei/kippu-navi/commit/b61da169d47403459a039aaa0a0a05205b8e5317))

## [6.2.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.1.7...kippu-navi-v6.2.0) (2026-12-05)


### Features

* 普通乗車券の運賃計算と経路補正の解説を追加 ([#1267](https://github.com/tojoryohei/kippu-navi/issues/1267)) ([ec0bd05](https://github.com/tojoryohei/kippu-navi/commit/ec0bd05c3c84c0fa5860ccfe345cfbf7a9da4996))

## [6.1.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.1.6...kippu-navi-v6.1.7) (2026-12-05)


### Bug Fixes

* 路線別ページの距離項目に合わせてタイトルを修正 ([#1264](https://github.com/tojoryohei/kippu-navi/issues/1264)) ([3f13216](https://github.com/tojoryohei/kippu-navi/commit/3f132163d4b7ccaa9ebe80276044ba2c50db182f))

## [6.1.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.1.5...kippu-navi-v6.1.6) (2026-12-04)


### Bug Fixes

* 乗車券ごとに乗継割引と会社線の学割を反映 ([#1254](https://github.com/tojoryohei/kippu-navi/issues/1254)) ([9a84e3d](https://github.com/tojoryohei/kippu-navi/commit/9a84e3de56daf1882cecfe626d26d059587ac8b7))

## [6.1.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.1.4...kippu-navi-v6.1.5) (2026-12-03)


### Bug Fixes

* 乗車券の共用区間の経由印字を整理 ([#1250](https://github.com/tojoryohei/kippu-navi/issues/1250)) ([552133b](https://github.com/tojoryohei/kippu-navi/commit/552133b4f8afc1783b5184365b8e76a8d4a21e9a))

## [6.1.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.1.3...kippu-navi-v6.1.4) (2026-12-02)


### Bug Fixes

* Firefox Reader由来の例外を全ページで除外する ([#1243](https://github.com/tojoryohei/kippu-navi/issues/1243)) ([5ccc68e](https://github.com/tojoryohei/kippu-navi/commit/5ccc68e116d588f71ff4484f004e8c45814764c5))

## [6.1.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.1.2...kippu-navi-v6.1.3) (2026-12-01)


### Bug Fixes

* ステージング公開時のカスタムドメイン再設定を省く ([#1236](https://github.com/tojoryohei/kippu-navi/issues/1236)) ([cd882a4](https://github.com/tojoryohei/kippu-navi/commit/cd882a4f114b39240b29af8ef34085493faf9ac0))

## [6.1.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.1.1...kippu-navi-v6.1.2) (2026-12-01)


### Bug Fixes

* ナビゲーションのキーボード操作と計算エラーの読み上げを改善する ([#1229](https://github.com/tojoryohei/kippu-navi/issues/1229)) ([83ebde7](https://github.com/tojoryohei/kippu-navi/commit/83ebde7866872dd3e9d7ebddafca8b650c4a688d))

## [6.1.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.1.0...kippu-navi-v6.1.1) (2026-12-01)


### Bug Fixes

* 計算URLの経路検証と路線訂正後のエラー表示を修正 ([#1220](https://github.com/tojoryohei/kippu-navi/issues/1220)) ([2ecbb0f](https://github.com/tojoryohei/kippu-navi/commit/2ecbb0fdc0e8b59825549c681e0b9a42d0f95cdb))

## [6.1.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.19...kippu-navi-v6.1.0) (2026-11-29)


### Features

* アプリの状態をサイト情報に移し保存進捗を表示 ([#1209](https://github.com/tojoryohei/kippu-navi/issues/1209)) ([e409ef7](https://github.com/tojoryohei/kippu-navi/commit/e409ef743866f8e051dd29b4d7010910ad4032b2))

## [6.0.19](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.18...kippu-navi-v6.0.19) (2026-11-29)


### Bug Fixes

* Workerの型参照をファイル先頭に移動 ([#1200](https://github.com/tojoryohei/kippu-navi/issues/1200)) ([a79917a](https://github.com/tojoryohei/kippu-navi/commit/a79917adc075d276beac169a74f6e9f570711ec5))

## [6.0.18](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.17...kippu-navi-v6.0.18) (2026-11-28)


### Bug Fixes

* 路線データの見出しとパンくずを分かりやすくする ([#1181](https://github.com/tojoryohei/kippu-navi/issues/1181)) ([9175c92](https://github.com/tojoryohei/kippu-navi/commit/9175c924060623bfad3e1d4e98703de1eeabd711))

## [6.0.17](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.16...kippu-navi-v6.0.17) (2026-11-28)


### Bug Fixes

* 乗車券の経路重複を判定するタイミングを見直す ([#1178](https://github.com/tojoryohei/kippu-navi/issues/1178)) ([d858375](https://github.com/tojoryohei/kippu-navi/commit/d858375f4af45d781ba17f90a964978fa06cf465))

## [6.0.16](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.15...kippu-navi-v6.0.16) (2026-11-28)


### Bug Fixes

* 通過連絡乗車券のバリアフリー料金判定を修正 ([#1174](https://github.com/tojoryohei/kippu-navi/issues/1174)) ([20cc80d](https://github.com/tojoryohei/kippu-navi/commit/20cc80d9278f13e9dc62752ca89103d5325bd660))

## [6.0.15](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.14...kippu-navi-v6.0.15) (2026-11-27)


### Bug Fixes

* 通過連絡乗車券に特定都区市内制度を適用 ([#1170](https://github.com/tojoryohei/kippu-navi/issues/1170)) ([290cbc3](https://github.com/tojoryohei/kippu-navi/commit/290cbc33ceee885b694e6f09fcdd19a838e142b2))

## [6.0.14](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.13...kippu-navi-v6.0.14) (2026-11-27)


### Bug Fixes

* 連絡乗車券のJR区間に都区市内運賃と経由印字を適用 ([#1162](https://github.com/tojoryohei/kippu-navi/issues/1162)) ([14a09f2](https://github.com/tojoryohei/kippu-navi/commit/14a09f22c483164b61e609790f0cc9131e643edb))

## [6.0.13](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.12...kippu-navi-v6.0.13) (2026-11-26)


### Bug Fixes

* npmのロックファイル更新PRに更新先バージョンを表示 ([#1157](https://github.com/tojoryohei/kippu-navi/issues/1157)) ([b794534](https://github.com/tojoryohei/kippu-navi/commit/b79453437fb433beac840b359b3b1c932fcd9824))

## [6.0.12](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.11...kippu-navi-v6.0.12) (2026-11-25)


### Bug Fixes

* 補正禁止の東京山手線内特例を第70条の境界に統一 ([#1151](https://github.com/tojoryohei/kippu-navi/issues/1151)) ([8f326e7](https://github.com/tojoryohei/kippu-navi/commit/8f326e74597f4ea08e08236abace925e18590b72))

## [6.0.11](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.10...kippu-navi-v6.0.11) (2026-11-25)


### Bug Fixes

* 自動分割検索で通し運賃の計算エラーを返す ([#1147](https://github.com/tojoryohei/kippu-navi/issues/1147)) ([aee7909](https://github.com/tojoryohei/kippu-navi/commit/aee79098f3361293bab95af6ddd79d13bf616e79))

## [6.0.10](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.9...kippu-navi-v6.0.10) (2026-11-24)


### Bug Fixes

* 計算に必要なブラウザ機能の欠如を業務エラーにする ([#1145](https://github.com/tojoryohei/kippu-navi/issues/1145)) ([649d6d9](https://github.com/tojoryohei/kippu-navi/commit/649d6d91b42aac19d224e2d27f32f401831338d8))

## [6.0.9](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.8...kippu-navi-v6.0.9) (2026-11-23)


### Bug Fixes

* 経路自動探索の分割前評価に最安モードを使う ([#1140](https://github.com/tojoryohei/kippu-navi/issues/1140)) ([fbd8846](https://github.com/tojoryohei/kippu-navi/commit/fbd88462f0bc6ac23c9ff8a3eb1ca57ce7aa5291))

## [6.0.8](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.7...kippu-navi-v6.0.8) (2026-11-23)


### Bug Fixes

* 私鉄区間とJR区間の経路重複判定を分離 ([#1138](https://github.com/tojoryohei/kippu-navi/issues/1138)) ([528446e](https://github.com/tojoryohei/kippu-navi/commit/528446e67a273a681ba693542bfe6afea1ceb1ed))

## [6.0.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.6...kippu-navi-v6.0.7) (2026-11-23)


### Bug Fixes

* 私鉄に接続するJR区間に特定区間運賃を適用 ([#1135](https://github.com/tojoryohei/kippu-navi/issues/1135)) ([4a61037](https://github.com/tojoryohei/kippu-navi/commit/4a61037ae95c55b5516c09883f1850a8f6ce30c9))

## [6.0.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.5...kippu-navi-v6.0.6) (2026-11-22)


### Bug Fixes

* 分割乗車券の迂回許容距離に7.5 kmと市内中心駅までの距離を使用 ([#1125](https://github.com/tojoryohei/kippu-navi/issues/1125)) ([502d0ca](https://github.com/tojoryohei/kippu-navi/commit/502d0ca52c1d706741974b234405d1a9f0ed8516))

## [6.0.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.4...kippu-navi-v6.0.5) (2026-11-21)


### Bug Fixes

* 同じ都区市内を出て戻る経路に運賃特例を適用 ([#1118](https://github.com/tojoryohei/kippu-navi/issues/1118)) ([6ff5c9d](https://github.com/tojoryohei/kippu-navi/commit/6ff5c9d9b678c5efac5a05f064a1e77eef26762a))

## [6.0.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.3...kippu-navi-v6.0.4) (2026-11-20)


### Bug Fixes

* 北千住・綾瀬間の乗車券と定期券を発売不可にする ([#1116](https://github.com/tojoryohei/kippu-navi/issues/1116)) ([642fabe](https://github.com/tojoryohei/kippu-navi/commit/642fabe446094263c81e3abcd77862223ae7de33))

## [6.0.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.2...kippu-navi-v6.0.3) (2026-11-20)


### Bug Fixes

* 第70条の通過補正でも東京〜上野の要求区間を検証 ([#1114](https://github.com/tojoryohei/kippu-navi/issues/1114)) ([a2f4d94](https://github.com/tojoryohei/kippu-navi/commit/a2f4d94b17384de4a4f1d2463d426189e22fa910))

## [6.0.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.1...kippu-navi-v6.0.2) (2026-11-20)


### Bug Fixes

* 都区市内の運賃計算区間を経路重複判定から除外 ([#1112](https://github.com/tojoryohei/kippu-navi/issues/1112)) ([443f160](https://github.com/tojoryohei/kippu-navi/commit/443f1605d5665a049e21dbee4aff79cf001d36e5))

## [6.0.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v6.0.0...kippu-navi-v6.0.1) (2026-11-20)


### Bug Fixes

* 折り返し控除前に経路重複を判定 ([#1110](https://github.com/tojoryohei/kippu-navi/issues/1110)) ([2c494f0](https://github.com/tojoryohei/kippu-navi/commit/2c494f0a9a93aa5cd5688ea4b27301000ccf26b9))

## [6.0.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.14.2...kippu-navi-v6.0.0) (2026-11-19)


### Features

* 路線別距離と特例運賃のデータ一覧を公開 ([#1102](https://github.com/tojoryohei/kippu-navi/issues/1102)) ([2fb461d](https://github.com/tojoryohei/kippu-navi/commit/2fb461d44aacc12d19426f581df3cb9f46801f45))

## [5.14.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.14.1...kippu-navi-v5.14.2) (2026-11-18)


### Bug Fixes

* 分割候補の迂回許容距離を変更 ([#1090](https://github.com/tojoryohei/kippu-navi/issues/1090)) ([3a6fcfd](https://github.com/tojoryohei/kippu-navi/commit/3a6fcfdd7671140c76f7f3abe4747a4cdb179320))

## [5.14.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.14.0...kippu-navi-v5.14.1) (2026-11-17)


### Bug Fixes

* エンジン障害の表示環境と資材配信経路を診断する ([#1088](https://github.com/tojoryohei/kippu-navi/issues/1088)) ([42c68ee](https://github.com/tojoryohei/kippu-navi/commit/42c68ee72be6049c24cac5b2e35b1e4af88732a6))

## [5.14.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.13.2...kippu-navi-v5.14.0) (2026-11-17)


### Features

* エンジン通信失敗と回復結果を関連付けて配信診断を残す ([#1086](https://github.com/tojoryohei/kippu-navi/issues/1086)) ([660d753](https://github.com/tojoryohei/kippu-navi/commit/660d753b04aca5ec2b5f66112cb3eb59b05f1ad4))

## [5.13.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.13.1...kippu-navi-v5.13.2) (2026-11-16)


### Bug Fixes

* Worker依存モジュールの取得と評価の失敗診断を保持する ([#1084](https://github.com/tojoryohei/kippu-navi/issues/1084)) ([d21fc6a](https://github.com/tojoryohei/kippu-navi/commit/d21fc6ae3e07743eb1eb209b607901822636ffa2))

## [5.13.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.13.0...kippu-navi-v5.13.1) (2026-11-16)


### Bug Fixes

* 経路逆転直後の駅と路線の検証を修正 ([#1081](https://github.com/tojoryohei/kippu-navi/issues/1081)) ([abd6f23](https://github.com/tojoryohei/kippu-navi/commit/abd6f2324e317db1f4514822942a684d61d492b3))

## [5.13.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.10...kippu-navi-v5.13.0) (2026-11-16)


### Features

* Worker再読み込み後の検索結果を元障害と関連付ける ([#1079](https://github.com/tojoryohei/kippu-navi/issues/1079)) ([9e581ed](https://github.com/tojoryohei/kippu-navi/commit/9e581ed7c148166fc6aec2c6a522cec0ea3a1c96))

## [5.12.10](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.9...kippu-navi-v5.12.10) (2026-11-16)


### Bug Fixes

* 自動分割探索の部分経路コピーによるメモリ増大を抑制 ([#1077](https://github.com/tojoryohei/kippu-navi/issues/1077)) ([a36f2d2](https://github.com/tojoryohei/kippu-navi/commit/a36f2d26e6186f0e488e5db789e95b9ffc125b69))

## [5.12.9](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.8...kippu-navi-v5.12.9) (2026-11-15)


### Bug Fixes

* 分割前乗車券の最安経路比較と候補探索を改善 ([#1075](https://github.com/tojoryohei/kippu-navi/issues/1075)) ([887a81b](https://github.com/tojoryohei/kippu-navi/commit/887a81bf7f2662a5b9e4432c181d224129ef7352))

## [5.12.8](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.7...kippu-navi-v5.12.8) (2026-11-15)


### Bug Fixes

* Cloud Runのdigestを実行対象manifestと照合 ([#1073](https://github.com/tojoryohei/kippu-navi/issues/1073)) ([e424d28](https://github.com/tojoryohei/kippu-navi/commit/e424d28bdff51d101dd56cd9e019b7153d7e3a88))

## [5.12.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.6...kippu-navi-v5.12.7) (2026-11-15)


### Bug Fixes

* 乗車券の事前計算で従来の経路補正範囲を維持 ([#1071](https://github.com/tojoryohei/kippu-navi/issues/1071)) ([7954d54](https://github.com/tojoryohei/kippu-navi/commit/7954d543dd34dae95149b15da4d7eef0f2fae835))

## [5.12.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.5...kippu-navi-v5.12.6) (2026-11-14)


### Bug Fixes

* 分割後の乗車券に通常の経路補正を適用 ([#1069](https://github.com/tojoryohei/kippu-navi/issues/1069)) ([220f700](https://github.com/tojoryohei/kippu-navi/commit/220f70093aa825ff18382b34bfeddd024caf65b5))

## [5.12.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.4...kippu-navi-v5.12.5) (2026-11-14)


### Bug Fixes

* Go終了後のWorker復旧と原因診断を追加する ([#1067](https://github.com/tojoryohei/kippu-navi/issues/1067)) ([45932cb](https://github.com/tojoryohei/kippu-navi/commit/45932cb7df9cb0feed320e2854336c75b8c61158))

## [5.12.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.3...kippu-navi-v5.12.4) (2026-11-14)


### Bug Fixes

* Workerの404時に入力を保持して一度だけ自動更新する ([#1065](https://github.com/tojoryohei/kippu-navi/issues/1065)) ([a2746a8](https://github.com/tojoryohei/kippu-navi/commit/a2746a834e8ad04dc79d0034a4f8489a766bba4c))

## [5.12.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.2...kippu-navi-v5.12.3) (2026-11-13)


### Bug Fixes

* 本体WASMの実行拒否も未対応環境として案内する ([#1063](https://github.com/tojoryohei/kippu-navi/issues/1063)) ([5c8f388](https://github.com/tojoryohei/kippu-navi/commit/5c8f388ac9c1f341a2e3c334604f9f9fbc5713c9))

## [5.12.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.1...kippu-navi-v5.12.2) (2026-11-12)


### Bug Fixes

* 山形での経由印字の省略方向を修正 ([#1061](https://github.com/tojoryohei/kippu-navi/issues/1061)) ([834d42a](https://github.com/tojoryohei/kippu-navi/commit/834d42ac79d89133dbb582d5b728e4631b0336c3))

## [5.12.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.12.0...kippu-navi-v5.12.1) (2026-11-12)


### Bug Fixes

* WASM未対応環境を業務エラーとして案内する ([#1059](https://github.com/tojoryohei/kippu-navi/issues/1059)) ([292cbfc](https://github.com/tojoryohei/kippu-navi/commit/292cbfcfc86f4dac16d6bdd50eae727af18fb3c4))

## [5.12.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.17...kippu-navi-v5.12.0) (2026-11-12)


### Features

* PostHogの自動PV・離脱・Web Vitals計測を有効化 ([#1057](https://github.com/tojoryohei/kippu-navi/issues/1057)) ([01a9301](https://github.com/tojoryohei/kippu-navi/commit/01a9301a64a52f1d6b482f83393733c503c53c0b))

## [5.11.17](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.16...kippu-navi-v5.11.17) (2026-11-12)


### Bug Fixes

* 第114条の経路延長を営業キロ60km以内に変更 ([#1055](https://github.com/tojoryohei/kippu-navi/issues/1055)) ([785c388](https://github.com/tojoryohei/kippu-navi/commit/785c38811cd504f648dae2830d9193ec740a6cb3))

## [5.11.16](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.15...kippu-navi-v5.11.16) (2026-11-12)


### Bug Fixes

* 計算Workerの起動診断と障害記録を改善する ([#1053](https://github.com/tojoryohei/kippu-navi/issues/1053)) ([b6f38da](https://github.com/tojoryohei/kippu-navi/commit/b6f38da43aeb2510c1ec94e1699e50c498667c5f))

## [5.11.15](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.14...kippu-navi-v5.11.15) (2026-11-12)


### Bug Fixes

* 近郊区間の候補経路を無割引の大人運賃で比較 ([#1050](https://github.com/tojoryohei/kippu-navi/issues/1050)) ([e575be3](https://github.com/tojoryohei/kippu-navi/commit/e575be312b46be6e9adb4051fcbf9b7c67528a08))

## [5.11.14](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.13...kippu-navi-v5.11.14) (2026-11-11)


### Bug Fixes

* 新幹線接続時の第69条の経由印字を修正 ([#1048](https://github.com/tojoryohei/kippu-navi/issues/1048)) ([af07e67](https://github.com/tojoryohei/kippu-navi/commit/af07e67aa789273a9aff4f9fcb1a7d7a775e06af))

## [5.11.13](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.12...kippu-navi-v5.11.13) (2026-11-11)


### Bug Fixes

* 定期券の経由特例で終端駅を常に再評価 ([#1046](https://github.com/tojoryohei/kippu-navi/issues/1046)) ([7e17cf5](https://github.com/tojoryohei/kippu-navi/commit/7e17cf5ec964f48953d7aacc49bed4fc721f8ee5))

## [5.11.12](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.11...kippu-navi-v5.11.12) (2026-11-11)


### Bug Fixes

* 東京山手線内の対象駅を修正 ([#1043](https://github.com/tojoryohei/kippu-navi/issues/1043)) ([3280152](https://github.com/tojoryohei/kippu-navi/commit/32801527ad07549dd6b148831e7bc9a8c8674720))

## [5.11.11](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.10...kippu-navi-v5.11.11) (2026-11-10)


### Bug Fixes

* 計算Workerの診断と再計算案内のエラー分類を改善する ([#1039](https://github.com/tojoryohei/kippu-navi/issues/1039)) ([d9d4838](https://github.com/tojoryohei/kippu-navi/commit/d9d4838e8e5188533b7bcf6c393e39c6309ed348))

## [5.11.10](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.9...kippu-navi-v5.11.10) (2026-11-09)


### Performance Improvements

* 画面初期化時のDOM操作とデータ処理を削減 ([#1033](https://github.com/tojoryohei/kippu-navi/issues/1033)) ([875d260](https://github.com/tojoryohei/kippu-navi/commit/875d2604e2772ab8466bd7e52f5f03ce4379cdfe))

## [5.11.9](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.8...kippu-navi-v5.11.9) (2026-11-07)


### Bug Fixes

* 会社線の小児運賃を会社別に端数処理する ([#1015](https://github.com/tojoryohei/kippu-navi/issues/1015)) ([7832ad9](https://github.com/tojoryohei/kippu-navi/commit/7832ad934e64199a55c817e93fa679ebbe03b643))

## [5.11.8](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.7...kippu-navi-v5.11.8) (2026-11-07)


### Bug Fixes

* 東京山手線内適用時の70条内の経由印字を省略 ([#1013](https://github.com/tojoryohei/kippu-navi/issues/1013)) ([bc75584](https://github.com/tojoryohei/kippu-navi/commit/bc75584d03d6b9a53068441d8a5789d979aaa3b5))

## [5.11.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.6...kippu-navi-v5.11.7) (2026-11-07)


### Bug Fixes

* 換算キロの誤りを修正 ([#1011](https://github.com/tojoryohei/kippu-navi/issues/1011)) ([af90517](https://github.com/tojoryohei/kippu-navi/commit/af90517656471cab02c91cb2a71d50633c0c7b2b))

## [5.11.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.5...kippu-navi-v5.11.6) (2026-11-07)


### Bug Fixes

* PostHogの識別子をブラウザの再訪時も保持する ([#999](https://github.com/tojoryohei/kippu-navi/issues/999)) ([3a17b59](https://github.com/tojoryohei/kippu-navi/commit/3a17b598e03bcb9276ec2362a31c1fd59ef3cf2c))

## [5.11.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.4...kippu-navi-v5.11.5) (2026-11-07)


### Bug Fixes

* 他社線を含む近郊区間の経由印字を補正する ([#997](https://github.com/tojoryohei/kippu-navi/issues/997)) ([a2b6e9b](https://github.com/tojoryohei/kippu-navi/commit/a2b6e9bd31f23bdbc3fd7e42662e0192f9d464fd))

## [5.11.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.3...kippu-navi-v5.11.4) (2026-11-06)


### Bug Fixes

* 乗車券の割引判定に発着ゾーンのJR会社を含める ([#995](https://github.com/tojoryohei/kippu-navi/issues/995)) ([9686b72](https://github.com/tojoryohei/kippu-navi/commit/9686b7275f59a5f69af3c7e864b4afb7d6723cd7))

## [5.11.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.2...kippu-navi-v5.11.3) (2026-11-06)


### Bug Fixes

* 市内特例の延長判定をJRの営業キロに統一 ([#992](https://github.com/tojoryohei/kippu-navi/issues/992)) ([fc3a1d8](https://github.com/tojoryohei/kippu-navi/commit/fc3a1d8f959e7bc638186ac9b71cbd83c9c8d6b7))

## [5.11.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.1...kippu-navi-v5.11.2) (2026-11-05)


### Bug Fixes

* 経路入力の駅と路線の登録不備を修正 ([#989](https://github.com/tojoryohei/kippu-navi/issues/989)) ([57f77d0](https://github.com/tojoryohei/kippu-navi/commit/57f77d06c7d690b41ada822af289d725907b7f97))

## [5.11.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.11.0...kippu-navi-v5.11.1) (2026-11-05)


### Bug Fixes

* 第114条適用可能区間の調整運賃を追加 ([#987](https://github.com/tojoryohei/kippu-navi/issues/987)) ([00ac338](https://github.com/tojoryohei/kippu-navi/commit/00ac33820e6362dfc5a23f5a4cdc4c7f899b7ab3))

## [5.11.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.10.3...kippu-navi-v5.11.0) (2026-11-05)


### Features

* 定期券の会社別距離表を整備 ([#985](https://github.com/tojoryohei/kippu-navi/issues/985)) ([d6a883a](https://github.com/tojoryohei/kippu-navi/commit/d6a883af15f12a752224870154e3e908b29b86d2))

## [5.10.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.10.2...kippu-navi-v5.10.3) (2026-11-02)


### Bug Fixes

* 障害者割引の距離判定に社線を含め、定期券の説明を明確化 ([#981](https://github.com/tojoryohei/kippu-navi/issues/981)) ([f226964](https://github.com/tojoryohei/kippu-navi/commit/f226964527d50e3107be5ebfa1efbf06fe3c0978))

## [5.10.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.10.1...kippu-navi-v5.10.2) (2026-11-02)


### Bug Fixes

* 北新地ルール適用後の営業キロを実経路から表示する ([#980](https://github.com/tojoryohei/kippu-navi/issues/980)) ([78c4c37](https://github.com/tojoryohei/kippu-navi/commit/78c4c37fd855ec654bcda0995bd788b2ba83e314))

## [5.10.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.10.0...kippu-navi-v5.10.1) (2026-11-01)


### Bug Fixes

* 計算エンジンの準備表示と低速回線の読み込みを改善 ([#977](https://github.com/tojoryohei/kippu-navi/issues/977)) ([16d1f19](https://github.com/tojoryohei/kippu-navi/commit/16d1f1915d5083f8a053c60f03b9c0a54b4e9c0f))

## [5.10.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.9.0...kippu-navi-v5.10.0) (2026-10-31)


### Features

* 経路入力の分割計算に小児運賃と割引を対応 ([#975](https://github.com/tojoryohei/kippu-navi/issues/975)) ([0284120](https://github.com/tojoryohei/kippu-navi/commit/0284120b0873099f19849881d274319e7bbb6a07))

## [5.9.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.8.1...kippu-navi-v5.9.0) (2026-10-30)


### Features

* 乗車券の発着別単駅指定オプションを追加 ([#972](https://github.com/tojoryohei/kippu-navi/issues/972)) ([0ee2c30](https://github.com/tojoryohei/kippu-navi/commit/0ee2c301bcda95b4ce9ad947f2e564a54a3bdfab))

## [5.8.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.8.0...kippu-navi-v5.8.1) (2026-10-30)


### Bug Fixes

* 通常モードのURLと計算画面の表示を整える ([#970](https://github.com/tojoryohei/kippu-navi/issues/970)) ([dc3aa7e](https://github.com/tojoryohei/kippu-navi/commit/dc3aa7ea33ef1af1e0ec61bbb40b5cf760fc35eb))

## [5.8.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.7.0...kippu-navi-v5.8.0) (2026-10-30)


### Features

* 最安運賃計算で割引の距離条件を満たす延長乗車券を比較する ([#968](https://github.com/tojoryohei/kippu-navi/issues/968)) ([3d9a0a9](https://github.com/tojoryohei/kippu-navi/commit/3d9a0a97e7008b6351c880437ab7a5a57f4ef292))

## [5.7.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.6.0...kippu-navi-v5.7.0) (2026-10-30)


### Features

* 運賃計算ページに小児運賃と各種割引を追加する ([#966](https://github.com/tojoryohei/kippu-navi/issues/966)) ([624a752](https://github.com/tojoryohei/kippu-navi/commit/624a752be12eea6652fd84ce4de5602f06f4042e))

## [5.6.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.5.3...kippu-navi-v5.6.0) (2026-10-30)


### Features

* 運賃計算結果を会社別の営業キロ・換算キロ表に変更 ([#964](https://github.com/tojoryohei/kippu-navi/issues/964)) ([13d8646](https://github.com/tojoryohei/kippu-navi/commit/13d8646c838e1f5c648402c47ee13765dcd346ea))

## [5.5.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.5.2...kippu-navi-v5.5.3) (2026-10-29)


### Bug Fixes

* 折り返し特例の経由印字で第70条を優先する ([#959](https://github.com/tojoryohei/kippu-navi/issues/959)) ([eb7971a](https://github.com/tojoryohei/kippu-navi/commit/eb7971ad9a05cc0bc3bf209f124791bd7fb78490))

## [5.5.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.5.1...kippu-navi-v5.5.2) (2026-10-29)


### Bug Fixes

* 常磐線から上野経由の新幹線への折り返し特例を修正する ([#957](https://github.com/tojoryohei/kippu-navi/issues/957)) ([db1b2a4](https://github.com/tojoryohei/kippu-navi/commit/db1b2a4206e10af70700e7f502d4fdfbfd7140f4))

## [5.5.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.5.0...kippu-navi-v5.5.1) (2026-10-29)


### Bug Fixes

* 山形新幹線の折り返し特例と分割禁止駅の候補に対応する ([#955](https://github.com/tojoryohei/kippu-navi/issues/955)) ([3769239](https://github.com/tojoryohei/kippu-navi/commit/3769239a01af53199d3a03ca5315084a3895ccda))

## [5.5.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.4.1...kippu-navi-v5.5.0) (2026-10-28)


### Features

* エラー診断とWorkerの共有自動復旧を追加 ([#951](https://github.com/tojoryohei/kippu-navi/issues/951)) ([36ea862](https://github.com/tojoryohei/kippu-navi/commit/36ea86257b046b9db7131da87ea5d02340459d43))

## [5.4.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.4.0...kippu-navi-v5.4.1) (2026-10-27)


### Bug Fixes

* 最安経路の在来線置換後に有効日数と途中下車制限を判定 ([#948](https://github.com/tojoryohei/kippu-navi/issues/948)) ([f30d8ea](https://github.com/tojoryohei/kippu-navi/commit/f30d8eac938b55df42ab0aed765c1e58a0dff0a0))

## [5.4.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.3.7...kippu-navi-v5.4.0) (2026-10-27)


### Features

* 乗車券の有効日数の下に途中下車制限を表示 ([#945](https://github.com/tojoryohei/kippu-navi/issues/945)) ([2b51170](https://github.com/tojoryohei/kippu-navi/commit/2b51170a0c3f425bcb2a9479946d2fb904113943))

## [5.3.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.3.6...kippu-navi-v5.3.7) (2026-10-27)


### Bug Fixes

* 鹿島線の東京近郊区間設定を修正 ([#943](https://github.com/tojoryohei/kippu-navi/issues/943)) ([02dcee1](https://github.com/tojoryohei/kippu-navi/commit/02dcee1ed8bf908180565c97af3a2a2e2b714f77))

## [5.3.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.3.5...kippu-navi-v5.3.6) (2026-10-27)


### Bug Fixes

* 近郊区間内の同駅発着を要求区間誤りにする ([#941](https://github.com/tojoryohei/kippu-navi/issues/941)) ([8b06b0b](https://github.com/tojoryohei/kippu-navi/commit/8b06b0beec33f00ecd3c6f7587d3aca8b8db3504))

## [5.3.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.3.4...kippu-navi-v5.3.5) (2026-10-26)


### Bug Fixes

* 路線距離と近郊区間データを修正 ([#936](https://github.com/tojoryohei/kippu-navi/issues/936)) ([138e339](https://github.com/tojoryohei/kippu-navi/commit/138e3390ded84aaae3616aa82b4e523ba5ccd9a7))

## [5.3.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.3.3...kippu-navi-v5.3.4) (2026-10-26)


### Bug Fixes

* 駅名の読み仮名を修正 ([#934](https://github.com/tojoryohei/kippu-navi/issues/934)) ([4a2b55e](https://github.com/tojoryohei/kippu-navi/commit/4a2b55e4b993454e4d5b796f16e31274c56c387e))

## [5.3.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.3.2...kippu-navi-v5.3.3) (2026-10-26)


### Performance Improvements

* PWA更新で変更のない資材の再ダウンロードを防ぐ ([#932](https://github.com/tojoryohei/kippu-navi/issues/932)) ([f11f852](https://github.com/tojoryohei/kippu-navi/commit/f11f85233f267994497fe838bd60acffbf42cd03))

## [5.3.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.3.1...kippu-navi-v5.3.2) (2026-10-26)


### Bug Fixes

* 全ページ共通のCSPをビルド後に生成する ([#929](https://github.com/tojoryohei/kippu-navi/issues/929)) ([80b77e4](https://github.com/tojoryohei/kippu-navi/commit/80b77e48572c5851d2d8ae6e9b36d00e19822107))

## [5.3.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.3.0...kippu-navi-v5.3.1) (2026-10-24)


### Bug Fixes

* 計算時間の表示による結果の位置ずれを防ぐ ([#924](https://github.com/tojoryohei/kippu-navi/issues/924)) ([4549833](https://github.com/tojoryohei/kippu-navi/commit/4549833b77963583f5f67c2af0e76b1f524b52d0))

## [5.3.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.2.5...kippu-navi-v5.3.0) (2026-10-24)


### Features

* 経路自動検索の最安分割結果を段階表示する ([#921](https://github.com/tojoryohei/kippu-navi/issues/921)) ([2030b22](https://github.com/tojoryohei/kippu-navi/commit/2030b221f961d9ed8d8551a1da68d2fab8a8fe2b))

## [5.2.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.2.4...kippu-navi-v5.2.5) (2026-10-24)


### Bug Fixes

* 計算フォーム初期化中のページ遷移エラーを防止 ([#919](https://github.com/tojoryohei/kippu-navi/issues/919)) ([1266e76](https://github.com/tojoryohei/kippu-navi/commit/1266e76b3e8d8b84dd798cc5d5b3d96a1f9f045d))

## [5.2.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.2.3...kippu-navi-v5.2.4) (2026-10-23)


### Bug Fixes

* 私鉄運賃を会社別に計算し途中駅での分割に対応 ([#914](https://github.com/tojoryohei/kippu-navi/issues/914)) ([9c0beef](https://github.com/tojoryohei/kippu-navi/commit/9c0beef27699d742adb45048e8c15c2fa1ffed1c))

## [5.2.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.2.2...kippu-navi-v5.2.3) (2026-10-23)


### Bug Fixes

* APIビルド用DockerイメージをGo 1.27.3に更新 ([#911](https://github.com/tojoryohei/kippu-navi/issues/911)) ([87f0c4a](https://github.com/tojoryohei/kippu-navi/commit/87f0c4a6ce3966cad8fad30cbf72fdf6e54e234e))

## [5.2.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.2.1...kippu-navi-v5.2.2) (2026-10-23)


### Bug Fixes

* Renovateの既存PRを時間外も自動rebaseする ([#908](https://github.com/tojoryohei/kippu-navi/issues/908)) ([2b1b973](https://github.com/tojoryohei/kippu-navi/commit/2b1b973ba8441b6b7db11653c3f64e2133383820))

## [5.2.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.2.0...kippu-navi-v5.2.1) (2026-10-22)

### Bug Fixes

* API更新時のCloud Run直接検証を必須化し、デプロイ制御・認証・診断記録を整備して検証範囲を固定3ケースに整理 ([#884](https://github.com/tojoryohei/kippu-navi/pull/884), [#886](https://github.com/tojoryohei/kippu-navi/pull/886), [#888](https://github.com/tojoryohei/kippu-navi/pull/888), [#890](https://github.com/tojoryohei/kippu-navi/pull/890), [#891](https://github.com/tojoryohei/kippu-navi/pull/891))

## [5.2.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.1.0...kippu-navi-v5.2.0) (2026-10-20)


### Features

* エージェント向けAPI公開情報とMarkdown配信を整備 ([#876](https://github.com/tojoryohei/kippu-navi/issues/876)) ([3b39eca](https://github.com/tojoryohei/kippu-navi/commit/3b39eca30daaff7f0cb67320cd3a6d2bac78493c))

## [5.1.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.0.4...kippu-navi-v5.1.0) (2026-10-19)


### Features

* 解説記事と購入ガイドを計算例と出典付きで再構成する ([#874](https://github.com/tojoryohei/kippu-navi/issues/874)) ([e5ad2c9](https://github.com/tojoryohei/kippu-navi/commit/e5ad2c9b8d26f802abaead1779ba456243fb5469))

## [5.0.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.0.3...kippu-navi-v5.0.4) (2026-10-18)


### Bug Fixes

* APIの408・429時に端末内計算へ切り替える ([#857](https://github.com/tojoryohei/kippu-navi/issues/857)) ([540c411](https://github.com/tojoryohei/kippu-navi/commit/540c4114b9b1cdd7bf9097ccc6c471bb1d90290f))

## [5.0.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.0.2...kippu-navi-v5.0.3) (2026-10-17)


### Bug Fixes

* 経路APIの429を業務エラー扱いにする ([#854](https://github.com/tojoryohei/kippu-navi/issues/854)) ([1ab92ba](https://github.com/tojoryohei/kippu-navi/commit/1ab92ba0ef75d6777aedabbed34bdc8db9e8ff84))

## [5.0.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.0.1...kippu-navi-v5.0.2) (2026-10-17)


### Bug Fixes

* 近郊区間の運賃評価で経路が壊れる不具合を修正する ([#852](https://github.com/tojoryohei/kippu-navi/issues/852)) ([faab577](https://github.com/tojoryohei/kippu-navi/commit/faab577d879f0bba523dafb5707b979525c6d14a))

## [5.0.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v5.0.0...kippu-navi-v5.0.1) (2026-10-17)


### Performance Improvements

* 広告・解析の初期負荷を抑え計算画面のアクセシビリティを改善する ([#850](https://github.com/tojoryohei/kippu-navi/issues/850)) ([1b2379e](https://github.com/tojoryohei/kippu-navi/commit/1b2379e98e0c16e2dc668c88b0b07cbb672b1206))

## [5.0.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.5.5...kippu-navi-v5.0.0) (2026-10-15)


### Features

* 公開APIの仕様とAI向け案内を追加 ([#848](https://github.com/tojoryohei/kippu-navi/issues/848)) ([c61a48e](https://github.com/tojoryohei/kippu-navi/commit/c61a48e935e548879360529f67ba4ae363717266))

## [4.5.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.5.4...kippu-navi-v4.5.5) (2026-10-15)


### Bug Fixes

* 定期券の期間パラメーターをmonthsに統一 ([#846](https://github.com/tojoryohei/kippu-navi/issues/846)) ([1da2a02](https://github.com/tojoryohei/kippu-navi/commit/1da2a02666a4a4927aaad4a50a25b937a568e742))

## [4.5.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.5.3...kippu-navi-v4.5.4) (2026-10-15)


### Bug Fixes

* 普通乗車券の分割計算APIから不要な期間を除外 ([#843](https://github.com/tojoryohei/kippu-navi/issues/843)) ([2e46c5f](https://github.com/tojoryohei/kippu-navi/commit/2e46c5ffe9685940b7e9e7ef5366c6529bc86bcc))

## [4.5.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.5.2...kippu-navi-v4.5.3) (2026-10-15)


### Bug Fixes

* 事前計算なしの開発環境と実API起動テストを整備 ([#841](https://github.com/tojoryohei/kippu-navi/issues/841)) ([0a05f21](https://github.com/tojoryohei/kippu-navi/commit/0a05f2164986905d79df05e81c3f6edb39bbbfe3))

## [4.5.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.5.1...kippu-navi-v4.5.2) (2026-10-14)


### Bug Fixes

* 定期券APIを事前計算データなしでも利用可能にする ([#835](https://github.com/tojoryohei/kippu-navi/issues/835)) ([f637ccb](https://github.com/tojoryohei/kippu-navi/commit/f637ccbfaf51d49df9ffdc3f890a940d3f58820d))

## [4.5.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.5.0...kippu-navi-v4.5.1) (2026-10-14)


### Bug Fixes

* PWAの即時更新ボタンを削除 ([#833](https://github.com/tojoryohei/kippu-navi/issues/833)) ([95fe3cc](https://github.com/tojoryohei/kippu-navi/commit/95fe3ccc28b6d0ee01885ccdc9449063dc1e3208))

## [4.5.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.4.3...kippu-navi-v4.5.0) (2026-10-14)


### Features

* ヘッダー移動で経路と計算条件を引き継ぐ ([#831](https://github.com/tojoryohei/kippu-navi/issues/831)) ([e8e5bf2](https://github.com/tojoryohei/kippu-navi/commit/e8e5bf2d007287214357c30ec46c6288c3076b25))

## [4.4.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.4.2...kippu-navi-v4.4.3) (2026-10-14)


### Bug Fixes

* IC定期券からの券種切替で分割上限を解除 ([#829](https://github.com/tojoryohei/kippu-navi/issues/829)) ([1e5681f](https://github.com/tojoryohei/kippu-navi/commit/1e5681f7d00325dd56c8ca6b930ec625e5b5a53c))

## [4.4.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.4.1...kippu-navi-v4.4.2) (2026-10-14)


### Performance Improvements

* 共通ヘッダーの圧縮禁止を解除する ([#827](https://github.com/tojoryohei/kippu-navi/issues/827)) ([f0facdd](https://github.com/tojoryohei/kippu-navi/commit/f0facdd38db45f7bcc805c7aec69912f411cadfd))

## [4.4.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.4.0...kippu-navi-v4.4.1) (2026-10-14)


### Bug Fixes

* 追加の分割パターンを一覧全体で開閉する ([#825](https://github.com/tojoryohei/kippu-navi/issues/825)) ([ed90e6b](https://github.com/tojoryohei/kippu-navi/commit/ed90e6b6e2b78daca7a1521aaf107aede5c2e9bb))

## [4.4.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.3.2...kippu-navi-v4.4.0) (2026-10-13)


### Features

* 更新履歴にPWA状態表示と即時更新を追加 ([#820](https://github.com/tojoryohei/kippu-navi/issues/820)) ([433ff96](https://github.com/tojoryohei/kippu-navi/commit/433ff9620e059a2f75ea328d31baabdf670ebb12))

## [4.3.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.3.1...kippu-navi-v4.3.2) (2026-10-10)


### Performance Improvements

* 駅候補を仮想化して入力時の描画負荷を軽減 ([#813](https://github.com/tojoryohei/kippu-navi/issues/813)) ([83fa39d](https://github.com/tojoryohei/kippu-navi/commit/83fa39d454e11d9f275aaf75dea6f59aa6c95260))

## [4.3.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.3.0...kippu-navi-v4.3.1) (2026-10-10)


### Bug Fixes

* 計算フォームを初期HTMLに含めて表示時のレイアウト移動を防止 ([#811](https://github.com/tojoryohei/kippu-navi/issues/811)) ([83dad5f](https://github.com/tojoryohei/kippu-navi/commit/83dad5f8fea99d4860ac2ff34a305f0fa5502b6f))

## [4.3.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.2.0...kippu-navi-v4.3.0) (2026-10-09)


### Features

* セキュリティヘッダーをアプリ側で管理する ([#808](https://github.com/tojoryohei/kippu-navi/issues/808)) ([c64f42d](https://github.com/tojoryohei/kippu-navi/commit/c64f42d11c60b4e16f3f0aa616b96ba49c1dab58))

## [4.2.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.1.1...kippu-navi-v4.2.0) (2026-10-08)


### Features

* PWAと全券種のオフライン計算に対応 ([#804](https://github.com/tojoryohei/kippu-navi/issues/804)) ([badf992](https://github.com/tojoryohei/kippu-navi/commit/badf992be1382d281bc3d675c05359e253ec3ca9))

## [4.1.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.1.0...kippu-navi-v4.1.1) (2026-10-08)


### Bug Fixes

* 70条補正で東京上野間の新幹線利用と経由印字の修正 ([#802](https://github.com/tojoryohei/kippu-navi/issues/802)) ([1ec386b](https://github.com/tojoryohei/kippu-navi/commit/1ec386b81bbf250a41cf3f560ef34ed173715b50))

## [4.1.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v4.0.0...kippu-navi-v4.1.0) (2026-10-08)


### Features

* 経路入力の分割計算に進捗バーを追加 ([#800](https://github.com/tojoryohei/kippu-navi/issues/800)) ([8187148](https://github.com/tojoryohei/kippu-navi/commit/81871488ea262f18c1735aba434f6aa38f7302db))

## [4.0.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.4.3...kippu-navi-v4.0.0) (2026-10-07)


### Features

* 経路指定の分割きっぷ計算を追加 ([#791](https://github.com/tojoryohei/kippu-navi/issues/791)) ([0bf5cd3](https://github.com/tojoryohei/kippu-navi/commit/0bf5cd3669570f928121a7747b4ad35631c4fdd0))

## [3.4.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.4.2...kippu-navi-v3.4.3) (2026-10-05)


### Bug Fixes

* 大阪周辺の補正ロジックを距離控除方式に統一 ([#793](https://github.com/tojoryohei/kippu-navi/issues/793)) ([66a86dc](https://github.com/tojoryohei/kippu-navi/commit/66a86dce1222dad21525a8f999adaef3c51bfdea))

## [3.4.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.4.1...kippu-navi-v3.4.2) (2026-10-05)


### Bug Fixes

* 定期券の私鉄線入力をバリデーションで拒否する ([#794](https://github.com/tojoryohei/kippu-navi/issues/794)) ([1bd2702](https://github.com/tojoryohei/kippu-navi/commit/1bd270203853ff6fa89bf53517659bb0ed24344d))

## [3.4.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.4.0...kippu-navi-v3.4.1) (2026-10-04)


### Bug Fixes

* 第157条の大阪周辺経路補正と市内経由表示を修正 ([#786](https://github.com/tojoryohei/kippu-navi/issues/786)) ([2243198](https://github.com/tojoryohei/kippu-navi/commit/2243198af04fad13907e3f323cdbb29ebf41cd04))

## [3.4.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.16...kippu-navi-v3.4.0) (2026-10-04)


### Features

* 乗車券の経由印字を実装し運賃補正・定期券の分岐判定を改善 ([#784](https://github.com/tojoryohei/kippu-navi/issues/784)) ([7ab5890](https://github.com/tojoryohei/kippu-navi/commit/7ab58902316dd13544b96fbf36d5721607283e24))

## [3.3.16](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.15...kippu-navi-v3.3.16) (2026-10-01)


### Bug Fixes

* DOMPurifyの脆弱性に対応しSentryとDependabotを更新 ([#780](https://github.com/tojoryohei/kippu-navi/issues/780)) ([8d7b784](https://github.com/tojoryohei/kippu-navi/commit/8d7b784be1a6ab89869202ebc9242599517bf645))

## [3.3.15](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.14...kippu-navi-v3.3.15) (2026-09-29)


### Bug Fixes

* 未登録運賃を業務エラーとして扱う ([#768](https://github.com/tojoryohei/kippu-navi/issues/768)) ([d2ad169](https://github.com/tojoryohei/kippu-navi/commit/d2ad1697a9c05ed44f963ecd05f498a14be41632))

## [3.3.14](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.13...kippu-navi-v3.3.14) (2026-09-26)


### Bug Fixes

* エンジン資材の403復旧とSentryの重複分類を改善 ([#759](https://github.com/tojoryohei/kippu-navi/issues/759)) ([48c0766](https://github.com/tojoryohei/kippu-navi/commit/48c07663cf5803184aaaca9bef52965832db9e04))

## [3.3.13](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.12...kippu-navi-v3.3.13) (2026-09-25)


### Bug Fixes

* 定期券で会社線を選べないようにする ([#757](https://github.com/tojoryohei/kippu-navi/issues/757)) ([083590b](https://github.com/tojoryohei/kippu-navi/commit/083590b7b09484d540e282491d55d1ab6a954142))

## [3.3.12](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.11...kippu-navi-v3.3.12) (2026-09-21)


### Bug Fixes

* Sentry未解決エラーの発生経路を修正 ([#749](https://github.com/tojoryohei/kippu-navi/issues/749)) ([de36a9f](https://github.com/tojoryohei/kippu-navi/commit/de36a9f71993e3e795d39c438e22110b26a86c5e))

## [3.3.11](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.10...kippu-navi-v3.3.11) (2026-09-21)


### Bug Fixes

* ブラウザAPI通信に15秒タイムアウトを追加 ([#747](https://github.com/tojoryohei/kippu-navi/issues/747)) ([0e57d5d](https://github.com/tojoryohei/kippu-navi/commit/0e57d5d12dcd7a91a0b1aca502922742e1567f55))

## [3.3.10](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.9...kippu-navi-v3.3.10) (2026-09-21)


### Bug Fixes

* エンジン遅延表示用の状態を削除 ([#745](https://github.com/tojoryohei/kippu-navi/issues/745)) ([f0e1dd5](https://github.com/tojoryohei/kippu-navi/commit/f0e1dd5c7e6401d6d7c771c1c04ac693af0a991e))

## [3.3.9](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.8...kippu-navi-v3.3.9) (2026-09-21)


### Performance Improvements

* DPスクラッチとCloud Runメモリを最適化 ([#743](https://github.com/tojoryohei/kippu-navi/issues/743)) ([e91e45a](https://github.com/tojoryohei/kippu-navi/commit/e91e45abdd9dea9608aa649d4c2950fd8a107264))

## [3.3.8](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.7...kippu-navi-v3.3.8) (2026-09-20)


### Bug Fixes

* 計算ボタンからエンジン再試行できるようにする ([#735](https://github.com/tojoryohei/kippu-navi/issues/735)) ([4fbda54](https://github.com/tojoryohei/kippu-navi/commit/4fbda547a346a352c747eb68df076c51c52dbcea))

## [3.3.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.6...kippu-navi-v3.3.7) (2026-09-20)


### Bug Fixes

* Sentry未解決エラーの復旧と除外を改善 ([#733](https://github.com/tojoryohei/kippu-navi/issues/733)) ([f7a0801](https://github.com/tojoryohei/kippu-navi/commit/f7a080180da2722abe7ef236f2f6d44c4eb3bbe7))

## [3.3.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.5...kippu-navi-v3.3.6) (2026-09-20)


### Bug Fixes

* Sentry未解決エラーの復旧処理を改善 ([#731](https://github.com/tojoryohei/kippu-navi/issues/731)) ([2255cdb](https://github.com/tojoryohei/kippu-navi/commit/2255cdbcb8ec749004f2f3154b8cabaa195b1c02))

## [3.3.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.4...kippu-navi-v3.3.5) (2026-09-19)


### Bug Fixes

* 在来線で非連結の区間を業務エラーとして扱うように修正 ([#729](https://github.com/tojoryohei/kippu-navi/issues/729)) ([a35db60](https://github.com/tojoryohei/kippu-navi/commit/a35db60bdba61dfd3260d6b175ba38368b748bd2))

## [3.3.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.3...kippu-navi-v3.3.4) (2026-09-19)


### Bug Fixes

* GA4のページビュー収集を復旧 ([#727](https://github.com/tojoryohei/kippu-navi/issues/727)) ([9a89bb8](https://github.com/tojoryohei/kippu-navi/commit/9a89bb8605864ec50129127b836000aa9be30016))

## [3.3.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.2...kippu-navi-v3.3.3) (2026-09-19)


### Performance Improvements

* Noto Sans JPの配信を最適化 ([#725](https://github.com/tojoryohei/kippu-navi/issues/725)) ([1ad132a](https://github.com/tojoryohei/kippu-navi/commit/1ad132a058adcbd73cbe61f36e36c894376d2111))

## [3.3.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.1...kippu-navi-v3.3.2) (2026-09-19)


### Bug Fixes

* 九州新幹線 新八代〜熊本間を含む運賃計算ができない問題を修正 ([#722](https://github.com/tojoryohei/kippu-navi/issues/722)) ([cfebe75](https://github.com/tojoryohei/kippu-navi/commit/cfebe756ab5273a23199b88c8c9967d75ab42df9))

## [3.3.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.3.0...kippu-navi-v3.3.1) (2026-09-19)


### Bug Fixes

* PostHogの検索URLをアクティビティに表示する ([#718](https://github.com/tojoryohei/kippu-navi/issues/718)) ([8944998](https://github.com/tojoryohei/kippu-navi/commit/894499856e4d07fec2e78fc4d13a0964d999e26c))

## [3.3.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.2.2...kippu-navi-v3.3.0) (2026-09-19)


### Features

* 検索内容をPostHogで分析可能にする ([#716](https://github.com/tojoryohei/kippu-navi/issues/716)) ([237f091](https://github.com/tojoryohei/kippu-navi/commit/237f0911a4ce15442f346a8d8c916b4eb78aec41))

## [3.2.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.2.1...kippu-navi-v3.2.2) (2026-09-19)


### Bug Fixes

* 要求区間誤りを業務エラーとして分類 ([#714](https://github.com/tojoryohei/kippu-navi/issues/714)) ([e7981bb](https://github.com/tojoryohei/kippu-navi/commit/e7981bbbd392c22547768b9040642c0fba52661a))

## [3.2.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.2.0...kippu-navi-v3.2.1) (2026-09-18)


### Bug Fixes

* 0分割を定期券の最適候補に含める ([#712](https://github.com/tojoryohei/kippu-navi/issues/712)) ([32443c3](https://github.com/tojoryohei/kippu-navi/commit/32443c3e34722d3b46b4fd1e7510854a568895e0))

## [3.2.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.1.5...kippu-navi-v3.2.0) (2026-09-18)


### Features

* 検索分析と障害監視の責務を分離 ([#710](https://github.com/tojoryohei/kippu-navi/issues/710)) ([bce62d7](https://github.com/tojoryohei/kippu-navi/commit/bce62d7a89cd646be9108a783f4ce3f2caac00a2))

## [3.1.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.1.4...kippu-navi-v3.1.5) (2026-09-18)


### Bug Fixes

* CloudflareでGET APIをキャッシュ ([#708](https://github.com/tojoryohei/kippu-navi/issues/708)) ([aa04262](https://github.com/tojoryohei/kippu-navi/commit/aa04262cbd175c18be313f9b569d3821115bef4c))

## [3.1.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.1.3...kippu-navi-v3.1.4) (2026-09-18)


### Bug Fixes

* 検索エラーの再試行と監視を改善 ([#706](https://github.com/tojoryohei/kippu-navi/issues/706)) ([296a522](https://github.com/tojoryohei/kippu-navi/commit/296a52242f05ec08f4b1a5cd8c972df981c03471))

## [3.1.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.1.2...kippu-navi-v3.1.3) (2026-09-17)


### Bug Fixes

* 偕楽園経由区間をIC定期券の対象に修正 ([#702](https://github.com/tojoryohei/kippu-navi/issues/702)) ([aa0a170](https://github.com/tojoryohei/kippu-navi/commit/aa0a170e87afd16f5bc83ebed112072a186dd923))

## [3.1.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.1.1...kippu-navi-v3.1.2) (2026-09-17)


### Bug Fixes

* 無制限時の分割数パラメーターを省略 ([#700](https://github.com/tojoryohei/kippu-navi/issues/700)) ([fee2aca](https://github.com/tojoryohei/kippu-navi/commit/fee2acaaef203d42a60f9b3e0545d934d22a4f2b))

## [3.1.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.1.0...kippu-navi-v3.1.1) (2026-09-17)


### Bug Fixes

* js-yamlを4.3.2へ更新 ([#698](https://github.com/tojoryohei/kippu-navi/issues/698)) ([5f6f48f](https://github.com/tojoryohei/kippu-navi/commit/5f6f48f5621e2dbc828daa5329061c40056a3fa9))

## [3.1.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.0.1...kippu-navi-v3.1.0) (2026-09-17)


### Features

* PostHogの検索イベント情報を拡充 ([#696](https://github.com/tojoryohei/kippu-navi/issues/696)) ([8fce801](https://github.com/tojoryohei/kippu-navi/commit/8fce801b2997e8ac27069f17998d6a0683098768))

## [3.0.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v3.0.0...kippu-navi-v3.0.1) (2026-09-17)


### Bug Fixes

* 第157条補正の重複を修正 ([#694](https://github.com/tojoryohei/kippu-navi/issues/694)) ([9c9df7f](https://github.com/tojoryohei/kippu-navi/commit/9c9df7fa7d5be5190e7920016307e8c6baeb8298))

## [3.0.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.21.7...kippu-navi-v3.0.0) (2026-09-17)


### Features

* 計算ロジック書き換え ([#687](https://github.com/tojoryohei/kippu-navi/issues/687)) ([1a31c6f](https://github.com/tojoryohei/kippu-navi/commit/1a31c6fecc56c5911de3352a43ffaf00bf5bfba0))

## [2.21.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.21.6...kippu-navi-v2.21.7) (2026-08-15)


### Bug Fixes

* Dockerfile・APIサーバーの事前計算データ参照パス修正および.gitignore・WASMバージョン更新 ([#645](https://github.com/tojoryohei/kippu-navi/issues/645)) ([71f02d1](https://github.com/tojoryohei/kippu-navi/commit/71f02d1b1fdcc0182f6594d45b9d476837a6f3ad)), closes [#644](https://github.com/tojoryohei/kippu-navi/issues/644)

## [2.21.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.21.5...kippu-navi-v2.21.6) (2026-08-14)


### Bug Fixes

* 定期券ページアクセス時のデフォルト検索タイプをpass6に修正 ([#641](https://github.com/tojoryohei/kippu-navi/issues/641)) ([5983d1a](https://github.com/tojoryohei/kippu-navi/commit/5983d1a3c74ff043e3cc4148ba9a638cd5951203)), closes [#640](https://github.com/tojoryohei/kippu-navi/issues/640)

## [2.21.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.21.4...kippu-navi-v2.21.5) (2026-08-14)


### Bug Fixes

* 乗車券計算時の重複経路による不要な API 通信を遮断 ([#638](https://github.com/tojoryohei/kippu-navi/issues/638)) ([0e62d8f](https://github.com/tojoryohei/kippu-navi/commit/0e62d8fed0754a18324007add81add46e6b4f2b9))

## [2.21.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.21.3...kippu-navi-v2.21.4) (2026-08-14)


### Bug Fixes

* URL直接アクセス時にWASM初期化を待機して計算エラーを防止 ([#635](https://github.com/tojoryohei/kippu-navi/issues/635)) ([3132192](https://github.com/tojoryohei/kippu-navi/commit/313219211f8646c4b6c798b19918ec3763e270dd)), closes [#634](https://github.com/tojoryohei/kippu-navi/issues/634)

## [2.21.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.21.2...kippu-navi-v2.21.3) (2026-08-11)


### Bug Fixes

* 運賃計算の結果未表示バグの修復 ([#622](https://github.com/tojoryohei/kippu-navi/issues/622)) ([ffb5445](https://github.com/tojoryohei/kippu-navi/commit/ffb544570b5689125e9ad87e54bb627d63cda20c))

## [2.21.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.21.1...kippu-navi-v2.21.2) (2026-08-11)


### Bug Fixes

* 分割乗車券の計算処理を Server Action から Route Handler へ移行 ([#619](https://github.com/tojoryohei/kippu-navi/issues/619)) ([c3a0b1f](https://github.com/tojoryohei/kippu-navi/commit/c3a0b1f3da8b407acb076fd6f6fae54d9035b223))

## [2.21.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.21.0...kippu-navi-v2.21.1) (2026-08-10)


### Performance Improvements

* 全計算ツールの完全静的化（SSG）とWASMロード連動による初期自動計算の実装 ([#616](https://github.com/tojoryohei/kippu-navi/issues/616)) ([c2cbea9](https://github.com/tojoryohei/kippu-navi/commit/c2cbea99b6c2aabbe3d104e524dbd1c59a92c74a))

## [2.21.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.20.3...kippu-navi-v2.21.0) (2026-08-10)


### Features

* 記事タイトルの表現調整・購入ガイド画像/カルーセル追加・不要記事削除 ([#613](https://github.com/tojoryohei/kippu-navi/issues/613)) ([1a2e088](https://github.com/tojoryohei/kippu-navi/commit/1a2e088621b674f1ee3fc724ef68c9f2460fbef1))

## [2.20.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.20.2...kippu-navi-v2.20.3) (2026-08-09)


### Bug Fixes

* 定期券の期間変更時のUI状態リセットとWorkerの競合状態を修正 ([#605](https://github.com/tojoryohei/kippu-navi/issues/605)) ([cfec879](https://github.com/tojoryohei/kippu-navi/commit/cfec8790c97b9cffe23f94b1e96b67828908dbcb))

## [2.20.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.20.1...kippu-navi-v2.20.2) (2026-08-05)


### Bug Fixes

* 大沼〜森間における定期券の経由印字ルールを削除 ([#601](https://github.com/tojoryohei/kippu-navi/issues/601)) ([d84f7ae](https://github.com/tojoryohei/kippu-navi/commit/d84f7ae0d1265b6df4cfb9ab7b31391ec59c646a)), closes [#600](https://github.com/tojoryohei/kippu-navi/issues/600)

## [2.20.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.20.0...kippu-navi-v2.20.1) (2026-08-05)


### Bug Fixes

* URLクエリからの復元ロジック改善・定期券新幹線バリデーション追加 ([#598](https://github.com/tojoryohei/kippu-navi/issues/598)) ([db621c7](https://github.com/tojoryohei/kippu-navi/commit/db621c794cc6c65e1681e3674f8c684b6c9f70a0)), closes [#597](https://github.com/tojoryohei/kippu-navi/issues/597)

## [2.20.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.10...kippu-navi-v2.20.0) (2026-08-03)


### Features

* 運賃計算ページのルーティング再構成とクエリパラメータ復元機能の実装 ([#593](https://github.com/tojoryohei/kippu-navi/issues/593)) ([49a8fbd](https://github.com/tojoryohei/kippu-navi/commit/49a8fbd8b04f1e453046e6882f8907c7f4ee5527))

## [2.19.10](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.9...kippu-navi-v2.19.10) (2026-08-03)


### Bug Fixes

* 経由印字用の新幹線駅リストから北山形・羽前千歳を除外 ([#590](https://github.com/tojoryohei/kippu-navi/issues/590)) ([ad833cd](https://github.com/tojoryohei/kippu-navi/commit/ad833cd4ec0c969e0156365143722feb9ccd2101))

## [2.19.9](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.8...kippu-navi-v2.19.9) (2026-07-31)


### Bug Fixes

* 不正な路線・駅選択時の経路逆転ボタン非活性化および経路展開ロジックの修正 ([#584](https://github.com/tojoryohei/kippu-navi/issues/584)) ([c53e946](https://github.com/tojoryohei/kippu-navi/commit/c53e946d48a25dc58b995f38fee3d9b54501d9ee))

## [2.19.8](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.7...kippu-navi-v2.19.8) (2026-07-30)


### Bug Fixes

* 電車特定区間の運賃計算バグを修正 ([#581](https://github.com/tojoryohei/kippu-navi/issues/581)) ([644a6c0](https://github.com/tojoryohei/kippu-navi/commit/644a6c0d08abb79d59f00260060d8e8e85f76ff7))

## [2.19.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.6...kippu-navi-v2.19.7) (2026-07-29)


### Bug Fixes

* 経由路線の前後で同一駅が選択された場合のバリデーション処理を追加 ([#577](https://github.com/tojoryohei/kippu-navi/issues/577)) ([6c19c74](https://github.com/tojoryohei/kippu-navi/commit/6c19c7481461eb46a058eb47390f50d45b43a6b1))

## [2.19.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.5...kippu-navi-v2.19.6) (2026-07-27)


### Bug Fixes

* 大阪環状線およびおおさか東線の経由印字ロジックを修正 ([#572](https://github.com/tojoryohei/kippu-navi/issues/572)) ([ea01f9d](https://github.com/tojoryohei/kippu-navi/commit/ea01f9d78781a6a2182539d7849d2b79c246d64b))

## [2.19.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.4...kippu-navi-v2.19.5) (2026-07-26)


### Bug Fixes

* 経路入力フォームにおける折り返し経路の重複検知ロジックを追加 ([#568](https://github.com/tojoryohei/kippu-navi/issues/568)) ([0f79dbb](https://github.com/tojoryohei/kippu-navi/commit/0f79dbbf46b9fdd115954d99ecccc129eeb9fcc8)), closes [#567](https://github.com/tojoryohei/kippu-navi/issues/567)

## [2.19.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.3...kippu-navi-v2.19.4) (2026-07-26)


### Bug Fixes

* 山手線・大阪環状線の経路逆転時に内外回りを自動反転するように修正 ([#565](https://github.com/tojoryohei/kippu-navi/issues/565)) ([70c1a07](https://github.com/tojoryohei/kippu-navi/commit/70c1a07d028388f6b068a3225a9b085f7f4201da))

## [2.19.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.2...kippu-navi-v2.19.3) (2026-07-25)


### Bug Fixes

* リアルタイム重複経路チェックに新幹線区間を反映 ([#558](https://github.com/tojoryohei/kippu-navi/issues/558)) ([62f847e](https://github.com/tojoryohei/kippu-navi/commit/62f847e8865d93e5a0c40c0d9aa70cef51aed777))

## [2.19.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.1...kippu-navi-v2.19.2) (2026-07-22)


### Reverts

* 新幹線利用時の重複駅判定からの西小倉・吉塚の除外処理を撤回 ([#551](https://github.com/tojoryohei/kippu-navi/issues/551)) ([86f5efe](https://github.com/tojoryohei/kippu-navi/commit/86f5efebccdfa17e53fdba5099bbca2049f98acd))

## [2.19.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.19.0...kippu-navi-v2.19.1) (2026-07-22)


### Bug Fixes

* 新幹線利用時の重複駅判定から西小倉・吉塚を除外 ([#547](https://github.com/tojoryohei/kippu-navi/issues/547)) ([06ac4f9](https://github.com/tojoryohei/kippu-navi/commit/06ac4f9b6b523f6edd11cae997375007230229a2))

## [2.19.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.18.1...kippu-navi-v2.19.0) (2026-07-21)


### Features

* ローダーの集約によるビルドエラー解消、定期券計算のクライアント移行、重複・新幹線バリデーションの追加 ([#531](https://github.com/tojoryohei/kippu-navi/issues/531)) ([3da8779](https://github.com/tojoryohei/kippu-navi/commit/3da8779c0d5342f361e5440635a2ae1e2d0f0ada))

## [2.18.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.18.0...kippu-navi-v2.18.1) (2026-07-19)


### Bug Fixes

* おおさか東線の経由印字重複の防止 ([#525](https://github.com/tojoryohei/kippu-navi/issues/525)) ([2b53272](https://github.com/tojoryohei/kippu-navi/commit/2b53272af07c4b37c52bfb4d3eed710d00505bde))

## [2.18.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.17.1...kippu-navi-v2.18.0) (2026-07-19)


### Features

* 新幹線の経由印字対応および経路補正パターンの追加・修正 ([#520](https://github.com/tojoryohei/kippu-navi/issues/520)) ([8ef3d7f](https://github.com/tojoryohei/kippu-navi/commit/8ef3d7ff8f6668b9f342c8edda4200a5ccc53a9b))

## [2.17.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.17.0...kippu-navi-v2.17.1) (2026-07-19)


### Performance Improvements

* DP探索のCSR構造を廃止し、密行列（Dense Matrix）方式への変更によるキャッシュ・プリフェッチ最適化 ([#517](https://github.com/tojoryohei/kippu-navi/issues/517)) ([f11b0d1](https://github.com/tojoryohei/kippu-navi/commit/f11b0d1f589ebb561a65eff15999da03a3a60e6c))

## [2.17.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.16.2...kippu-navi-v2.17.0) (2026-07-19)


### Features

* 候補経路探索をYen's Algorithmに移行し通常運賃のオーバーシュートを除外 ([#514](https://github.com/tojoryohei/kippu-navi/issues/514)) ([8b14bae](https://github.com/tojoryohei/kippu-navi/commit/8b14bae3f5126c36bb9f7d6e43759015388f1549)), closes [#513](https://github.com/tojoryohei/kippu-navi/issues/513)

## [2.16.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.16.1...kippu-navi-v2.16.2) (2026-07-19)


### Bug Fixes

* 運賃計算機の駅名入力幅を統一し、エラー時のレイアウト崩れと余白を微調整 ([#509](https://github.com/tojoryohei/kippu-navi/issues/509)) ([2ed168f](https://github.com/tojoryohei/kippu-navi/commit/2ed168f6179b7c0e0e34e91a7b79f924724ad74d))

## [2.16.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.16.0...kippu-navi-v2.16.1) (2026-07-18)


### Bug Fixes

* 運賃計算機の駅名入力ボックスの幅を分割計算機と統一 ([#506](https://github.com/tojoryohei/kippu-navi/issues/506)) ([1d3cda4](https://github.com/tojoryohei/kippu-navi/commit/1d3cda4d4af57e17891667634de8feb3c6d3f483))

## [2.16.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.15.1...kippu-navi-v2.16.0) (2026-07-18)


### Features

* WASMおよびグラフデータのロードにキャッシュバスターを導入 ([#503](https://github.com/tojoryohei/kippu-navi/issues/503)) ([cda02cb](https://github.com/tojoryohei/kippu-navi/commit/cda02cbf0be0aaa3c0d16e4b0302b3a5673e057e))

## [2.15.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.15.0...kippu-navi-v2.15.1) (2026-07-17)


### Bug Fixes

* WASM側の定期券補正における日暮里〜赤羽間の経路ルール逆転バグを修正 ([#500](https://github.com/tojoryohei/kippu-navi/issues/500)) ([9703038](https://github.com/tojoryohei/kippu-navi/commit/9703038afb25b3cb9e0487a2f78b237b45b1d204))

## [2.15.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.14.0...kippu-navi-v2.15.0) (2026-07-17)


### Features

* DFS経路の擬制キロ順ソートと遠回りルートの除外処理の追加 ([#497](https://github.com/tojoryohei/kippu-navi/issues/497)) ([9014127](https://github.com/tojoryohei/kippu-navi/commit/9014127bac1ef88d529092e421091e84674c99b0))

## [2.14.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.13.3...kippu-navi-v2.14.0) (2026-07-17)


### Features

* 新規解説記事の追加および各計算ツールのSEO・UIマークアップ改善 ([#492](https://github.com/tojoryohei/kippu-navi/issues/492)) ([ff59b28](https://github.com/tojoryohei/kippu-navi/commit/ff59b282c17afc7f3b6137dfc85889c1f84144ec)), closes [#491](https://github.com/tojoryohei/kippu-navi/issues/491)

## [2.13.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.13.2...kippu-navi-v2.13.3) (2026-07-12)


### Bug Fixes

* 経路判定およびキャッシュ生成ロジックの条件式タイポの修正 ([#479](https://github.com/tojoryohei/kippu-navi/issues/479)) ([8a7e1d8](https://github.com/tojoryohei/kippu-navi/commit/8a7e1d88282f8eebbc098b36290a4dd0ba1a9b8b))

## [2.13.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.13.1...kippu-navi-v2.13.2) (2026-07-10)


### Bug Fixes

* 同一の駅名が入力された場合の検索ボタンの非活性化 ([#476](https://github.com/tojoryohei/kippu-navi/issues/476)) ([dd3c78f](https://github.com/tojoryohei/kippu-navi/commit/dd3c78f8826ff8f1cd2bb579a197620d0c331372))

## [2.13.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.13.0...kippu-navi-v2.13.1) (2026-07-10)


### Bug Fixes

* バージョン乖離エラー（静的ファイル欠損・Server Action未検出）発生時に再読み込みを促すエラー境界を追加 ([#473](https://github.com/tojoryohei/kippu-navi/issues/473)) ([7a9403f](https://github.com/tojoryohei/kippu-navi/commit/7a9403f4fa925c150cfebed5d0429658bd8c08ff))

## [2.13.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.12.0...kippu-navi-v2.13.0) (2026-07-09)


### Features

* エージェント発見用 Link ヘッダー追加と .well-known エラー対策の空設定設置 ([#469](https://github.com/tojoryohei/kippu-navi/issues/469)) ([0505504](https://github.com/tojoryohei/kippu-navi/commit/05055047ad9853082ddddce90002e84871583d66))

## [2.12.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.11.6...kippu-navi-v2.12.0) (2026-07-08)


### Features

* 経路の重複バリデーション追加および経由路線上限の300件への緩和 ([#460](https://github.com/tojoryohei/kippu-navi/issues/460)) ([9c5a4d1](https://github.com/tojoryohei/kippu-navi/commit/9c5a4d10af69d2901886fe18ba08d555dceabda7))

## [2.11.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.11.5...kippu-navi-v2.11.6) (2026-07-08)


### Bug Fixes

* クライアントのAPIコールおよびCloud Buildのキャッシュパージの堅牢化 ([#457](https://github.com/tojoryohei/kippu-navi/issues/457)) ([282c8a0](https://github.com/tojoryohei/kippu-navi/commit/282c8a03c7c5a739d91179415b01f3f6b4f2e207))

## [2.11.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.11.4...kippu-navi-v2.11.5) (2026-07-07)


### Bug Fixes

* PostHogの広告ブロッカー回避用プロキシ設定の適用 ([#448](https://github.com/tojoryohei/kippu-navi/issues/448)) ([ed2c256](https://github.com/tojoryohei/kippu-navi/commit/ed2c25651c7a435fb9129763d96e84920b706f92))

## [2.11.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.11.3...kippu-navi-v2.11.4) (2026-07-06)


### Bug Fixes

* 各分割計算機ページのヘッダー説明文修正とレイアウト調整 ([#433](https://github.com/tojoryohei/kippu-navi/issues/433)) ([d8c747a](https://github.com/tojoryohei/kippu-navi/commit/d8c747a5a472542f641499de62e824f37c5a62f0))

## [2.11.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.11.2...kippu-navi-v2.11.3) (2026-07-04)


### Bug Fixes

* App Routerメタデータ規約への準拠および各ページの日本語表現を最適化 ([#424](https://github.com/tojoryohei/kippu-navi/issues/424)) ([0e28a85](https://github.com/tojoryohei/kippu-navi/commit/0e28a852197a01ccd5d82d61e7e0ebb6cea0116d))

## [2.11.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.11.1...kippu-navi-v2.11.2) (2026-07-03)


### Bug Fixes

* Firestoreのネスト配列保存エラーの解消および splitPatterns への名称変更 ([#421](https://github.com/tojoryohei/kippu-navi/issues/421)) ([f7a7259](https://github.com/tojoryohei/kippu-navi/commit/f7a7259a3df58cd32808856efdcfcbe8d2b7c746))

## [2.11.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.11.0...kippu-navi-v2.11.1) (2026-07-03)


### Bug Fixes

* Server ActionsのallowedOriginsにカスタムドメインを追加 ([#414](https://github.com/tojoryohei/kippu-navi/issues/414)) ([4834615](https://github.com/tojoryohei/kippu-navi/commit/4834615dee44dbcf1cb2aaaee64a51734d4e3e59))

## [2.11.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.10.1...kippu-navi-v2.11.0) (2026-07-03)


### Features

* 定期券分割計算のAPI連携最適化（キャッシュ導入）とGo backendのルート不整合の修正、および各種UI文言調整 ([#411](https://github.com/tojoryohei/kippu-navi/issues/411)) ([43759d9](https://github.com/tojoryohei/kippu-navi/commit/43759d99c3eb1f15aaddf5ac4e235ed3940013da))

## [2.10.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.10.0...kippu-navi-v2.10.1) (2026-07-03)


### Bug Fixes

* レイアウト構成の改善によるハイドレーションエラーの修正 ([#408](https://github.com/tojoryohei/kippu-navi/issues/408)) ([70d91e0](https://github.com/tojoryohei/kippu-navi/commit/70d91e096f29e4d1328f835975aba7d9adca020e))

## [2.10.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.9.0...kippu-navi-v2.10.0) (2026-07-01)


### Features

* 普通乗車券と定期券の分割計算ページの分離、およびクエリパラメータのmonth化 ([#406](https://github.com/tojoryohei/kippu-navi/issues/406)) ([329a819](https://github.com/tojoryohei/kippu-navi/commit/329a8195732215c36ec745a00c76053446dc696c))

## [2.9.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.11...kippu-navi-v2.9.0) (2026-06-30)


### Features

* 使い方ガイドページの追加とドキュメント・関連ページのUI/UXリファクタリング ([#403](https://github.com/tojoryohei/kippu-navi/issues/403)) ([c6ebe2d](https://github.com/tojoryohei/kippu-navi/commit/c6ebe2d42e7df4fecee68cbcd1207c249f3a38f1))

## [2.8.11](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.10...kippu-navi-v2.8.11) (2026-06-30)


### Bug Fixes

* Cloudflareのセキュリティブロック回避のためのWASM同一ドメイン配信化 ([#400](https://github.com/tojoryohei/kippu-navi/issues/400)) ([b72258c](https://github.com/tojoryohei/kippu-navi/commit/b72258ccd8d9df527da714456a00611b1b915610))

## [2.8.10](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.9...kippu-navi-v2.8.10) (2026-06-29)


### Bug Fixes

* Blob Worker環境下でのwasm_exec.js読み込みエラーを絶対URL解決で修正 ([#398](https://github.com/tojoryohei/kippu-navi/issues/398)) ([10830b1](https://github.com/tojoryohei/kippu-navi/commit/10830b1fbe0c5a9649e8638cea95e57a99a6dc0b))

## [2.8.9](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.8...kippu-navi-v2.8.9) (2026-06-29)


### Bug Fixes

* Web Worker起動のためのCSP (worker-src / child-src) の設定 ([#396](https://github.com/tojoryohei/kippu-navi/issues/396)) ([9c59bf4](https://github.com/tojoryohei/kippu-navi/commit/9c59bf47fde0b0f3c9558496d33d63acc2abc4c7))

## [2.8.8](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.7...kippu-navi-v2.8.8) (2026-06-29)


### Bug Fixes

* アナリティクスおよび広告ツール向けのCSP(script-src)許可ドメイン追加 ([#394](https://github.com/tojoryohei/kippu-navi/issues/394)) ([7141aa3](https://github.com/tojoryohei/kippu-navi/commit/7141aa350c52e6b86c27d0ff2ae2968adadac0b9))

## [2.8.7](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.6...kippu-navi-v2.8.7) (2026-06-29)


### Features

* 静的アセットとWASMのCloudflare R2配信への移行 ([#361](https://github.com/tojoryohei/kippu-navi/issues/361)) ([78574b0](https://github.com/tojoryohei/kippu-navi/commit/78574b07917c59134f74522523ee76178c8a3f13))


### Bug Fixes

* Cloud Buildでのローカル変数パースエラーを修正（エスケープ対応） ([#364](https://github.com/tojoryohei/kippu-navi/issues/364)) ([5f43cf9](https://github.com/tojoryohei/kippu-navi/commit/5f43cf91920eb7a8373a962fde5b403e46c215a3))
* CSPのstyle-srcにR2ドメインを追加してCSSブロックを解消 ([#367](https://github.com/tojoryohei/kippu-navi/issues/367)) ([084a143](https://github.com/tojoryohei/kippu-navi/commit/084a143a79711fcce3f52b7631be578cad03a768))
* CSPポリシーに Cloudflare Insights, PostHog, AdSense 用の外部ドメインを追加 ([#370](https://github.com/tojoryohei/kippu-navi/issues/370)) ([0b9d4b9](https://github.com/tojoryohei/kippu-navi/commit/0b9d4b9039fc9f9ad856851d9339e6a978a48745))
* Wasm/データのみのR2配信化およびNext.jsアセットの同一ドメイン配信への回帰 ([#385](https://github.com/tojoryohei/kippu-navi/issues/385)) ([9956f25](https://github.com/tojoryohei/kippu-navi/commit/9956f25ae6e9e21e9671fd0ceb4a7273218b9adb))
* Worker内のアセット読み込みを自ホスト(origin)に固定し、本番ビルドにエンジンDLを追加 ([#383](https://github.com/tojoryohei/kippu-navi/issues/383)) ([4e7781d](https://github.com/tojoryohei/kippu-navi/commit/4e7781ddff10c8598394f7c0dbf7144c59f89d76))
* 本番環境のCSP・Web Workerエラー修正およびPR環境のアセットCDN配信同期 ([#375](https://github.com/tojoryohei/kippu-navi/issues/375)) ([a881bd8](https://github.com/tojoryohei/kippu-navi/commit/a881bd853f3e7a3cb923849903c22fa15794e45f))


### Reverts

* CDN導入前のコミット 6711f7e に差し戻し ([#390](https://github.com/tojoryohei/kippu-navi/issues/390)) ([df8efc0](https://github.com/tojoryohei/kippu-navi/commit/df8efc00a66f9b11a9e6abcebdce6d12c4f44f94))

## [2.8.6](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.5...kippu-navi-v2.8.6) (2026-06-29)


### Bug Fixes

* Wasm/データのみのR2配信化およびNext.jsアセットの同一ドメイン配信への回帰 ([#385](https://github.com/tojoryohei/kippu-navi/issues/385)) ([9956f25](https://github.com/tojoryohei/kippu-navi/commit/9956f25ae6e9e21e9671fd0ceb4a7273218b9adb))

## [2.8.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.4...kippu-navi-v2.8.5) (2026-06-29)


### Bug Fixes

* Worker内のアセット読み込みを自ホスト(origin)に固定し、本番ビルドにエンジンDLを追加 ([#383](https://github.com/tojoryohei/kippu-navi/issues/383)) ([4e7781d](https://github.com/tojoryohei/kippu-navi/commit/4e7781ddff10c8598394f7c0dbf7144c59f89d76))

## [2.8.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.3...kippu-navi-v2.8.4) (2026-06-28)


### Bug Fixes

* 本番環境のCSP・Web Workerエラー修正およびPR環境のアセットCDN配信同期 ([#375](https://github.com/tojoryohei/kippu-navi/issues/375)) ([a881bd8](https://github.com/tojoryohei/kippu-navi/commit/a881bd853f3e7a3cb923849903c22fa15794e45f))

## [2.8.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.2...kippu-navi-v2.8.3) (2026-06-28)


### Bug Fixes

* CSPポリシーに Cloudflare Insights, PostHog, AdSense 用の外部ドメインを追加 ([#370](https://github.com/tojoryohei/kippu-navi/issues/370)) ([0b9d4b9](https://github.com/tojoryohei/kippu-navi/commit/0b9d4b9039fc9f9ad856851d9339e6a978a48745))

## [2.8.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.1...kippu-navi-v2.8.2) (2026-06-28)


### Bug Fixes

* CSPのstyle-srcにR2ドメインを追加してCSSブロックを解消 ([#367](https://github.com/tojoryohei/kippu-navi/issues/367)) ([084a143](https://github.com/tojoryohei/kippu-navi/commit/084a143a79711fcce3f52b7631be578cad03a768))

## [2.8.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.8.0...kippu-navi-v2.8.1) (2026-06-28)


### Bug Fixes

* Cloud Buildでのローカル変数パースエラーを修正（エスケープ対応） ([#364](https://github.com/tojoryohei/kippu-navi/issues/364)) ([5f43cf9](https://github.com/tojoryohei/kippu-navi/commit/5f43cf91920eb7a8373a962fde5b403e46c215a3))

## [2.8.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.7.0...kippu-navi-v2.8.0) (2026-06-28)


### Features

* 静的アセットとWASMのCloudflare R2配信への移行 ([#361](https://github.com/tojoryohei/kippu-navi/issues/361)) ([78574b0](https://github.com/tojoryohei/kippu-navi/commit/78574b07917c59134f74522523ee76178c8a3f13))

## [2.7.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.6.5...kippu-navi-v2.7.0) (2026-06-28)


### Features

* /mr への定期乗車券計算機能の追加および経由印字ロジックのGo側への集約 ([#358](https://github.com/tojoryohei/kippu-navi/issues/358)) ([12bc010](https://github.com/tojoryohei/kippu-navi/commit/12bc0105164d8ae4929b020359549e147d37334f))

## [2.6.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.6.4...kippu-navi-v2.6.5) (2026-06-26)


### Performance Improvements

* Wasmの経路復元アルゴリズムをDFSからダイクストラ法+特例枝刈りへ最適化 ([#355](https://github.com/tojoryohei/kippu-navi/issues/355)) ([74b3687](https://github.com/tojoryohei/kippu-navi/commit/74b36876df12a950788860572b27f4912b2bf070))

## [2.6.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.6.3...kippu-navi-v2.6.4) (2026-06-26)


### Bug Fixes

* 分割候補がない短距離区間でのエラー表示を解消し、通し運賃へフォールバックする ([#352](https://github.com/tojoryohei/kippu-navi/issues/352)) ([003513f](https://github.com/tojoryohei/kippu-navi/commit/003513fdc4605dab0949cd64c6d6cc099768b8d5))

## [2.6.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.6.2...kippu-navi-v2.6.3) (2026-06-26)


### Bug Fixes

* Docker実行イメージへの事前計算データ同梱漏れを修正し起動エラーを解消 ([#349](https://github.com/tojoryohei/kippu-navi/issues/349)) ([7980ef0](https://github.com/tojoryohei/kippu-navi/commit/7980ef074cc70a2b90c7d9d46cb13bb519ff56bd))

## [2.6.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.6.1...kippu-navi-v2.6.2) (2026-06-26)


### Performance Improvements

* ハイブリッドアーキテクチャへの完全移行（mmap + Wasm/Web Worker） ([#344](https://github.com/tojoryohei/kippu-navi/issues/344)) ([5cfceb3](https://github.com/tojoryohei/kippu-navi/commit/5cfceb3eb99cfb7e1655e5817b8128c456db19ee))

## [2.6.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.6.0...kippu-navi-v2.6.1) (2026-06-26)


### Bug Fixes

* 事前計算処理への特例混在排除ルールの適用（ロジック整合性の確保） ([#341](https://github.com/tojoryohei/kippu-navi/issues/341)) ([287b26c](https://github.com/tojoryohei/kippu-navi/commit/287b26c32889b967ed88d121de04294ac54815d9))

## [2.6.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.5.0...kippu-navi-v2.6.0) (2026-06-25)


### Features

* 遅延評価とDFSを用いた同額経路の全列挙および特例ルールの厳格化 ([#338](https://github.com/tojoryohei/kippu-navi/issues/338)) ([00525b7](https://github.com/tojoryohei/kippu-navi/commit/00525b7738fd634c6657806292eea90caad5ae8a))

## [2.5.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.4.0...kippu-navi-v2.5.0) (2026-06-21)


### Features

* 同額最安経路の直積展開および利用区間保持の対応 ([#329](https://github.com/tojoryohei/kippu-navi/issues/329)) ([5b228a3](https://github.com/tojoryohei/kippu-navi/commit/5b228a345b683bc174c8c1b406df9f1bcdb9348a))

## [2.4.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.3.0...kippu-navi-v2.4.0) (2026-06-21)


### Features

* ICエリア専用サブグラフの生成と分割IC定期券APIの実装 ([#324](https://github.com/tojoryohei/kippu-navi/issues/324)) ([339c2a9](https://github.com/tojoryohei/kippu-navi/commit/339c2a9672e9f5bd7018d799bf05f3d602ca9355))
* 同額最安経路の直積展開および利用区間保持の対応 ([#329](https://github.com/tojoryohei/kippu-navi/issues/329)) ([5b228a3](https://github.com/tojoryohei/kippu-navi/commit/5b228a345b683bc174c8c1b406df9f1bcdb9348a))

## [2.3.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.2.0...kippu-navi-v2.3.0) (2026-06-19)


### Features

* PostHogの直接通信への切り替え・負荷遮断およびプライバシーポリシーの改訂 ([#322](https://github.com/tojoryohei/kippu-navi/issues/322)) ([7908efd](https://github.com/tojoryohei/kippu-navi/commit/7908efd8f5a1b23f18d9053b54869a41973ef0a9))

## [2.2.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.1.0...kippu-navi-v2.2.0) (2026-06-18)


### Features

* PostHog導入とリバースプロキシ経由のトラッキング実装 ([#319](https://github.com/tojoryohei/kippu-navi/issues/319)) ([71ef726](https://github.com/tojoryohei/kippu-navi/commit/71ef7267ce1b6f0a42544000541ea59217532c23))

## [2.1.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v2.0.0...kippu-navi-v2.1.0) (2026-06-14)


### Features

* GA4トラッキング強化（分割成果の可視化とエラー検知の実装） ([#311](https://github.com/tojoryohei/kippu-navi/issues/311)) ([895faf8](https://github.com/tojoryohei/kippu-navi/commit/895faf8beaed5d71b3f01ca08a7cbc5147d2a4b9))

## [2.0.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.22.2...kippu-navi-v2.0.0) (2026-06-07)


### Features

* 定期券分割計算機能の追加 ([#293](https://github.com/tojoryohei/kippu-navi/issues/293)) ([81bae9c](https://github.com/tojoryohei/kippu-navi/commit/81bae9cf101e1faf168bcea661f4d848e49c2de1))

## [1.22.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.22.1...kippu-navi-v1.22.2) (2026-05-29)


### Bug Fixes

* トップへ戻るボタンの描画パフォーマンス向上およびフッター干渉回避の構造改善 ([#202](https://github.com/tojoryohei/kippu-navi/issues/202)) ([2d2a7d6](https://github.com/tojoryohei/kippu-navi/commit/2d2a7d6bd710341317a38fded1871118df58a245))

## [1.22.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.18.2...kippu-navi-v1.22.1) (2026-05-29)


### Bug Fixes

* トップへ戻るボタンのモバイル表示位置の修正およびコンポーネントの最適化 ([#199](https://github.com/tojoryohei/kippu-navi/issues/199)) ([8412a4e](https://github.com/tojoryohei/kippu-navi/commit/8412a4e5cb9702983ed0ecb733cb3fd6a74e534d))

## [1.18.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.18.1...kippu-navi-v1.18.2) (2026-05-23)


### Bug Fixes

* Int32ArrayのInfinityキャストによる運賃計算破綻の緊急修正 ([#149](https://github.com/tojoryohei/kippu-navi/issues/149)) ([1c47f9d](https://github.com/tojoryohei/kippu-navi/commit/1c47f9d594cc1fca7f8d7c925cdd56555f6b4cab))
* 検索ボタン押下時のURL即時反映 ([#147](https://github.com/tojoryohei/kippu-navi/issues/147)) ([10fcb2e](https://github.com/tojoryohei/kippu-navi/commit/10fcb2ea06a966447e27f4863b255abea8e13bc9))

## [1.18.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.18.0...kippu-navi-v1.18.1) (2026-05-23)


### Performance Improvements

* 運賃計算キロ20km閾値による枝刈り強化 ([#144](https://github.com/tojoryohei/kippu-navi/issues/144)) ([76bd4fb](https://github.com/tojoryohei/kippu-navi/commit/76bd4fbbb6dbbb74071290e391e0d6667c5f8919)), closes [#143](https://github.com/tojoryohei/kippu-navi/issues/143)

## [1.18.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.17.0...kippu-navi-v1.18.0) (2026-05-22)


### Features

* スクロールトップボタンの全ページ共通化とレイアウトの品質改善 ([#141](https://github.com/tojoryohei/kippu-navi/issues/141)) ([155c3f6](https://github.com/tojoryohei/kippu-navi/commit/155c3f69764b1f581d1770f8265c870985de9e28))

## [1.17.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.16.0...kippu-navi-v1.17.0) (2026-05-22)


### Features

* セキュリティヘッダ（CSP, HSTS等）の導入 ([#132](https://github.com/tojoryohei/kippu-navi/issues/132)) ([dc900b8](https://github.com/tojoryohei/kippu-navi/commit/dc900b80715b1a16be6e76edc9c30071efd927c4))

## [1.16.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.15.1...kippu-navi-v1.16.0) (2026-05-22)


### Features

* URLクエリパラメータを用いた検索状態の同期とUX最適化 ([#129](https://github.com/tojoryohei/kippu-navi/issues/129)) ([c4ca4d5](https://github.com/tojoryohei/kippu-navi/commit/c4ca4d5a2137b2045dc73502a4e969f771dc7ad3))

## [1.15.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.15.0...kippu-navi-v1.15.1) (2026-05-22)


### Bug Fixes

* SelectStationのハイドレーションエラー解消および状態同期の修正 ([#126](https://github.com/tojoryohei/kippu-navi/issues/126)) ([52625ae](https://github.com/tojoryohei/kippu-navi/commit/52625ae260553310e39c5b583c3a596bd60c32b8))

## [1.15.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.14.3...kippu-navi-v1.15.0) (2026-05-22)


### Features

* 乗車券の有効日数を表示する機能の追加 ([#124](https://github.com/tojoryohei/kippu-navi/issues/124)) ([515cb0a](https://github.com/tojoryohei/kippu-navi/commit/515cb0af5be4f93b70343d7df84a4d8bcef00520))

## [1.14.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.14.2...kippu-navi-v1.14.3) (2026-05-22)


### Bug Fixes

* SelectStationのハイドレーションエラー解消および状態同期の修正 ([#121](https://github.com/tojoryohei/kippu-navi/issues/121)) ([7edf934](https://github.com/tojoryohei/kippu-navi/commit/7edf934bb1b0b6e9451c69e0f4e129965159cfb8))

## [1.14.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.14.1...kippu-navi-v1.14.2) (2026-05-21)


### Bug Fixes

* 宇部線（宇部〜新山口）の経路補正処理における配列範囲外アクセスによるエラーの修正 ([#118](https://github.com/tojoryohei/kippu-navi/issues/118)) ([29e216a](https://github.com/tojoryohei/kippu-navi/commit/29e216ac53f3303a2336767f1e0027e2a765e3c4)), closes [#115](https://github.com/tojoryohei/kippu-navi/issues/115)

## [1.14.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.14.0...kippu-navi-v1.14.1) (2026-05-21)


### Bug Fixes

* 経路分割ロジックでの TypeError を防止し、バグ調査用のJSONダンプを出力するガード節を追加 ([#116](https://github.com/tojoryohei/kippu-navi/issues/116)) ([9063161](https://github.com/tojoryohei/kippu-navi/commit/906316143e7ff689d0d987c15806c92a538a0a10))

## [1.14.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.13.2...kippu-navi-v1.14.0) (2026-05-20)


### Features

* オブザーバビリティ向上のためのAPIログ拡張（キャッシュHit/Missステータスの可視化） ([#111](https://github.com/tojoryohei/kippu-navi/issues/111)) ([4fcdc4d](https://github.com/tojoryohei/kippu-navi/commit/4fcdc4d2405a3c4a62de0538aaf8a6d16b3691bd))

## [1.13.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.13.1...kippu-navi-v1.13.2) (2026-05-20)


### Performance Improvements

* 15kmルールのドメイン知識を活用した運賃計算DPの枝刈りと計算量爆発の抑制 ([#107](https://github.com/tojoryohei/kippu-navi/issues/107)) ([8cb06b2](https://github.com/tojoryohei/kippu-navi/commit/8cb06b2374d03f2c56bf4f2f80d3c5b1c2fb06c5))

## [1.13.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.13.0...kippu-navi-v1.13.1) (2026-05-20)


### Performance Improvements

* 経路計算の負荷対策を強化（経由駅数上限を200駅から100駅へ引き下げ） ([#103](https://github.com/tojoryohei/kippu-navi/issues/103)) ([9868a12](https://github.com/tojoryohei/kippu-navi/commit/9868a127a284ab307c73ec0551c2c1a39b79aa13))

## [1.13.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.12.0...kippu-navi-v1.13.0) (2026-05-19)


### Features

* 経路計算の負荷制限を「直線距離」から計算量に直結する「経由駅数（200駅）」へ変更 ([#101](https://github.com/tojoryohei/kippu-navi/issues/101)) ([6868eff](https://github.com/tojoryohei/kippu-navi/commit/6868efff6624a3268138ff48e5a547c00efadd3a))

## [1.12.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.11.1...kippu-navi-v1.12.0) (2026-05-19)


### Features

* 分割乗車券の経路計算に発着駅間の距離制限（300km）を追加 ([#99](https://github.com/tojoryohei/kippu-navi/issues/99)) ([cea29ec](https://github.com/tojoryohei/kippu-navi/commit/cea29ec8b81eecba52f6cf5b29349513a288bec0))

## [1.11.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.11.0...kippu-navi-v1.11.1) (2026-05-17)


### Bug Fixes

* トップページFAQの「仕組み」リンク先を修正 ([#96](https://github.com/tojoryohei/kippu-navi/issues/96)) ([707f8b2](https://github.com/tojoryohei/kippu-navi/commit/707f8b2687e422686dc3eb3f773eeae1870be99e))

## [1.11.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.10.0...kippu-navi-v1.11.0) (2026-05-16)


### Features

* 長い計算結果一覧のナビゲーション改善（トップへ戻るボタンの追加） ([#85](https://github.com/tojoryohei/kippu-navi/issues/85)) ([e2bd1f1](https://github.com/tojoryohei/kippu-navi/commit/e2bd1f130bc4f20fcafc0964b9809c4987b72ca9))

## [1.10.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.9.3...kippu-navi-v1.10.0) (2026-05-16)


### Features

* 分割乗車券の計算結果表示の改善（複数パターンの折り畳みとアクセシビリティ対応） ([#83](https://github.com/tojoryohei/kippu-navi/issues/83)) ([82f50ae](https://github.com/tojoryohei/kippu-navi/commit/82f50ae1fb55f0b560b8384f04b9e3ff03d6f86f))

## [1.9.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.9.2...kippu-navi-v1.9.3) (2026-05-13)


### Bug Fixes

* 特定運賃の早期リターンによるバリデーション漏れの修正 ([#80](https://github.com/tojoryohei/kippu-navi/issues/80)) ([4cdc2b8](https://github.com/tojoryohei/kippu-navi/commit/4cdc2b8932fc54bd7475312eb78756ec568e5dd0))

## [1.9.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.9.1...kippu-navi-v1.9.2) (2026-05-13)


### Bug Fixes

* 経路が存在しない(経路数1未満)場合の運賃計算でエラーを投げる仕様変更 ([#78](https://github.com/tojoryohei/kippu-navi/issues/78)) ([77d2190](https://github.com/tojoryohei/kippu-navi/commit/77d219026670b71895e93b31c8e6d8b5475888a6))

## [1.9.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.9.0...kippu-navi-v1.9.1) (2026-05-09)


### Bug Fixes

* 新大阪・大阪〜姫路以遠の特例判定から「JR西日本完結」の誤条件を削除 ([#75](https://github.com/tojoryohei/kippu-navi/issues/75)) ([915ba20](https://github.com/tojoryohei/kippu-navi/commit/915ba20025e628701f3464bfed2e3685f4d1fa8d))

## [1.9.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.8.2...kippu-navi-v1.9.0) (2026-05-08)


### Features

* 大都市近郊区間の最安運賃算出ロジックの改善 ([#72](https://github.com/tojoryohei/kippu-navi/issues/72)) ([420c238](https://github.com/tojoryohei/kippu-navi/commit/420c238907542040adaa9925652aa9d9d11077c2))

## [1.8.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.8.1...kippu-navi-v1.8.2) (2026-05-07)


### Performance Improvements

* 距離に応じた最安キロ単価の算出による、経路探索の枝刈りの強化 ([#70](https://github.com/tojoryohei/kippu-navi/issues/70)) ([015a4fe](https://github.com/tojoryohei/kippu-navi/commit/015a4fe9a7ebe400f7d92c0cd2979bd9f6d4315b))

## [1.8.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.8.0...kippu-navi-v1.8.1) (2026-05-06)


### Bug Fixes

* 鉄道駅バリアフリー料金が運賃に加算されない不具合の修正 ([#64](https://github.com/tojoryohei/kippu-navi/issues/64)) ([9d9816e](https://github.com/tojoryohei/kippu-navi/commit/9d9816e1cd89886d89d5348ee52e2bd1af8daac3))

## [1.8.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.7.0...kippu-navi-v1.8.0) (2026-05-06)


### Features

* 大都市近郊区間内相互発着の最安経路計算特例の実装および最適化 ([#62](https://github.com/tojoryohei/kippu-navi/issues/62)) ([9ed9782](https://github.com/tojoryohei/kippu-navi/commit/9ed9782913d35c4a6b12310f6034b02a970c3bdf))

## [1.7.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.6.5...kippu-navi-v1.7.0) (2026-05-03)


### Features

* 比較基準となる非分割乗車券を「最短経路」から「最安経路」に変更 ([#59](https://github.com/tojoryohei/kippu-navi/issues/59)) ([f87709d](https://github.com/tojoryohei/kippu-navi/commit/f87709d7cb842d390b37d14c66ff0fd04cd1435f))

## [1.6.5](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.6.4...kippu-navi-v1.6.5) (2026-05-01)


### Bug Fixes

* PC表示時にヘッダーメニューが背景に隠れてしまう不具合を修正 ([#56](https://github.com/tojoryohei/kippu-navi/issues/56)) ([762a9af](https://github.com/tojoryohei/kippu-navi/commit/762a9afbf93da29b5f4f34285f5c1f86c1581e30))

## [1.6.4](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.6.3...kippu-navi-v1.6.4) (2026-04-30)


### Bug Fixes

* 上野～大宮を新幹線を使って70条区間を通過する際、最短経路で運賃計算されるように修正 ([#54](https://github.com/tojoryohei/kippu-navi/issues/54)) ([4231a71](https://github.com/tojoryohei/kippu-navi/commit/4231a71a5458710db07550aeb748e17e3f8312c0))

## [1.6.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.6.2...kippu-navi-v1.6.3) (2026-04-30)


### Bug Fixes

* スマホ用メニューがヘッダーの背面からスライドインするようにz-indexを修正 ([#52](https://github.com/tojoryohei/kippu-navi/issues/52)) ([b812461](https://github.com/tojoryohei/kippu-navi/commit/b812461a80f8bbdce33b659e58ddc7acf0ee343a))

## [1.6.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.6.1...kippu-navi-v1.6.2) (2026-04-30)


### Bug Fixes

* スマホ表示時のボタンテキストの意図しない改行を修正 ([#50](https://github.com/tojoryohei/kippu-navi/issues/50)) ([6009185](https://github.com/tojoryohei/kippu-navi/commit/600918529e47bf96e5324e47560b77ea03735fd4))

## [1.6.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.6.0...kippu-navi-v1.6.1) (2026-04-30)


### Bug Fixes

* 山手線内発着における第114条適用の足切り閾値を適正化し、適用漏れを解消 ([#48](https://github.com/tojoryohei/kippu-navi/issues/48)) ([b4f32ee](https://github.com/tojoryohei/kippu-navi/commit/b4f32eee26ab1183eaa4b82fcc61de7c6a5248e0))

## [1.6.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.5.2...kippu-navi-v1.6.0) (2026-04-29)


### Features

* 発着駅の入れ替えボタンおよび経路逆転機能の実装 ([#46](https://github.com/tojoryohei/kippu-navi/issues/46)) ([802b157](https://github.com/tojoryohei/kippu-navi/commit/802b1577c9695924e1436a961d4971fc4cea7f35))

## [1.5.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.5.1...kippu-navi-v1.5.2) (2026-04-28)


### Bug Fixes

* 依存パッケージの脆弱性対応 ([#44](https://github.com/tojoryohei/kippu-navi/issues/44)) ([550d4b3](https://github.com/tojoryohei/kippu-navi/commit/550d4b39f3ed3ce9f352f5ed210e589265dd7726))

## [1.5.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.5.0...kippu-navi-v1.5.1) (2026-04-27)


### Bug Fixes

* スマホメニュー展開時のオーバーレイ表示領域と背景スクロールのバグ修正 ([#38](https://github.com/tojoryohei/kippu-navi/issues/38)) ([cec6ec2](https://github.com/tojoryohei/kippu-navi/commit/cec6ec28b90389cc8d28046894de5c5b860fc45a))

## [1.5.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.4.1...kippu-navi-v1.5.0) (2026-04-27)


### Features

* 検索エンジン最適の強化とユーザー目線でのタイトル改修 ([#36](https://github.com/tojoryohei/kippu-navi/issues/36)) ([1042244](https://github.com/tojoryohei/kippu-navi/commit/10422441f15f22d0858140b3091c11753ba10304))

## [1.4.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.4.0...kippu-navi-v1.4.1) (2026-04-26)


### Bug Fixes

* 鉄道駅バリアフリー料金の判定条件の誤りを修正 ([#32](https://github.com/tojoryohei/kippu-navi/issues/32)) ([c29b834](https://github.com/tojoryohei/kippu-navi/commit/c29b834a4fc1fcdc8c9fdadced980a0afaf8335d))

## [1.4.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.3.3...kippu-navi-v1.4.0) (2026-04-26)


### Features

* 新幹線経由の運賃計算機能の追加 ([#30](https://github.com/tojoryohei/kippu-navi/issues/30)) ([2e94b13](https://github.com/tojoryohei/kippu-navi/commit/2e94b1352ea7d90554a10b3b11e82b8fb096c04e)), closes [#18](https://github.com/tojoryohei/kippu-navi/issues/18)

## [1.3.3](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.3.2...kippu-navi-v1.3.3) (2026-04-25)


### Bug Fixes

* JR東日本の幹線と地方交通線を連続乗車した際の運賃計算を修正 ([9abbb1f](https://github.com/tojoryohei/kippu-navi/commit/9abbb1f19d67226279ae8518e5f7c5db0d8869eb))

## [1.3.2](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.3.1...kippu-navi-v1.3.2) (2026-04-23)


### Bug Fixes

* 最安探索モード適用時に安くなった運賃が正しく出力・表示されない不具合を修正 ([c710d69](https://github.com/tojoryohei/kippu-navi/commit/c710d69d55258337e9f7f80b51e039867dc9928d))

## [1.3.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.3.0...kippu-navi-v1.3.1) (2026-04-22)


### Bug Fixes

* バリアフリー料金に伴う運賃逆転現象の特例マスタ更新対応 ([ff6b231](https://github.com/tojoryohei/kippu-navi/commit/ff6b231dc0e5c69a9baeaa139f10d556216737ca))

## [1.3.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.2.0...kippu-navi-v1.3.0) (2026-04-22)


### Features

* 運賃計算モード（通常/最安/補正禁止）の選択機能を追加 ([e4890c3](https://github.com/tojoryohei/kippu-navi/commit/e4890c32212ae12e0f5ea90c0aabdad0c269588d))

## [1.2.0](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.1.1...kippu-navi-v1.2.0) (2026-04-20)


### Features

* CHANGELOG.mdからの更新履歴自動生成ロジックを実装 ([8c85e40](https://github.com/tojoryohei/kippu-navi/commit/8c85e408510dbb88e8d13fe5e6086d721df30f9c))

## [1.1.1](https://github.com/tojoryohei/kippu-navi/compare/kippu-navi-v1.1.0...kippu-navi-v1.1.1) (2026-04-19)


### Bug Fixes

* 発着駅名が長い場合に画面外にはみ出るレイアウト問題を修正 ([3c6e0de](https://github.com/tojoryohei/kippu-navi/commit/3c6e0de03be2b23970eaa3879645bc4a22c11bac))


## [1.1.0](https://github.com/tojoryohei/kippu-navi/releases/tag/kippu-navi-v1.1.0) (2026-04-18)


### Features

* GitHub PRと連携したCI/CDパイプラインの構築 ([0e18ddd](https://github.com/tojoryohei/kippu-navi/commit/0e18ddddd88f4e2646d220144255d87ae55121a0))


### Bug Fixes

* 旅客営業取扱基準規程 第114条のバグ修正 ([babe053](https://github.com/tojoryohei/kippu-navi/commit/babe053f001070e58510d1fe5cbb92a2b8899604))


### Performance Improvements

* Core Web Vitals（INP/TBT）の改善とアクセシビリティ修正 ([7215bbf](https://github.com/tojoryohei/kippu-navi/commit/7215bbf0b47e3b2855c8efb2e18d3fa71e718720))


## [1.0.2](https://github.com/tojoryohei/kippu-navi/blob/main/CHANGELOG.md) (2026-04-18)


### Bug Fixes
* 運賃計算プログラムの鹿島線全駅において路線が選択できないバグを修正


## [1.0.1](https://github.com/tojoryohei/kippu-navi/blob/main/CHANGELOG.md) (2026-04-13)


### Documentation
* よくある質問（FAQ）のセクションを追加


## [1.0.0](https://github.com/tojoryohei/kippu-navi/blob/main/CHANGELOG.md) (2026-03-14)


### Features
* 公式版リリース
* JR東日本の運賃改定に対応
