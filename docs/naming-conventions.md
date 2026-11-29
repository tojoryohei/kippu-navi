# 命名規則

## TypeScriptとフロントエンド

| 対象 | 規則 | 例 |
| --- | --- | --- |
| 変数、引数、関数、メソッド、内部プロパティ | camelCase | `stationData`、`parseRoute`、`isIcPass` |
| 型、クラス、Reactコンポーネント | PascalCase | `Station`、`StationSelect` |
| フロントエンドのディレクトリとファイルのベース名 | kebab-case | `route-parser.ts`、`station-select.tsx`、`station-data.json` |
| URLパスの固定セグメント | kebab-case | `/split/auto/ic-pass` |
| 独自のCSSクラス、HTMLのID、`data-*` 属性名 | kebab-case | `station-select-option`、`site-menu`、`data-calculator-ready` |

駅データの集合には `stationData` を使います。配列も含め、`data` で集合を表せます。

フレームワークやツールが決めるファイル名と記法は、それぞれの仕様に従います。たとえば `[name].astro` の角括弧はAstroの動的ルートを表します。

公開URL、APIのキー、計測イベントのキーなど、既存の利用者やツールと共有する名前は互換性を維持します。変更が必要な場合は移行方法も検討します。

## IC定期券の表記

コードの識別子では、Go・TypeScriptともに `Ic` を使います（`NewIcPassGraph`、`splitIcPass`、`isIcPass`）。識別子の先頭を小文字にする場合は `ic` を使います。画面や文書での券種表記は「IC定期券」です。
