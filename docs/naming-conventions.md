# 命名規則

## リポジトリ共通のパス

自分たちで命名するディレクトリとデータファイルの名前、およびURLパスの固定セグメントには、原則として kebab-case を使います。GoとTypeScriptで共有するデータにも同じ規則を適用します。

言語・フレームワーク・ツール固有のファイル名や記法は、それぞれの仕様や慣例に従います。たとえば Go の `*_test.go` や Astro の動的ルート `[name].astro` が該当します。

運賃データの原典は収録内容に合わせて命名します。特定運賃は `specific-fares.json`、調整運賃は `adjusted-fares.json` です。両方をまとめた公開ダウンロードには `special-fares.json` を使います。

## TypeScriptとフロントエンド

| 対象 | 規則 | 例 |
| --- | --- | --- |
| 変数、引数、関数、メソッド、内部プロパティ | camelCase | `stationData`、`parseRoute`、`isIcPass` |
| 型、クラス、Reactコンポーネント | PascalCase | `Station`、`StationSelect` |
| フロントエンドのソースファイル名 | kebab-case | `route-parser.ts`、`station-select.tsx` |
| 独自のCSSクラス、HTMLのID、`data-*` 属性名 | kebab-case | `station-select-option`、`site-menu`、`data-calculator-ready` |

駅データの集合には `stationData` を使います。配列も含め、`data` で集合を表せます。

公開URL、APIのキー、計測イベントのキーなど、既存の利用者やツールと共有する名前は互換性を維持します。変更が必要な場合は移行方法も検討します。

## IC定期券の表記

コードの識別子では、Go・TypeScriptともに `Ic` を使います（`NewIcPassGraph`、`splitIcPass`、`isIcPass`）。識別子の先頭を小文字にする場合は `ic` を使います。画面や文書での券種表記は「IC定期券」です。
