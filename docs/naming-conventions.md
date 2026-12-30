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

## 乗車券と定期券の計算

同じ処理には両券種で同じ名前を付けます。両方を扱うGoファイルでは `ticketusecase` と `passusecase` のように両方のimportに券種を付けます。共通の引数は同じ順番に並べ、定期券の `months` や乗車券の割引条件は必要な側だけが受け取ります。

| 識別子 | 意味 |
| --- | --- |
| `TotalEigyoKilo`・`TotalGiseiKilo` | 会社線を含む全経路の営業キロ・擬制キロ |
| `JREigyoKilo`・`JRGiseiKilo` | JR部分の営業キロ・擬制キロ |
| `CalculationResult.Fare` | 加算運賃を含む運賃。乗車券の割引・端数処理後は合算済みの金額 |
| `BarrierFreeFee`・`Charge` | 未合算のバリアフリー料金・定期券の特急料金など |
| `TotalAmount()`・`totalAmount` | 発売額。表示と計測には計算済みの値を使う |
| `RouteTicketCalculator.Split`・`RoutePassCalculator.Split` | 経路指定分割 |
| `SearchOptimalSplit` | 発着駅からの自動分割検索 |
| `CalculateUnsplitFare`・`GetCheapestUnsplitSegments` | 分割前の基準額の決定・分割後の各区間で最安になる券面の列挙 |

距離の単位は0.1 kmです。営業キロと擬制キロに異なる補正が必要な場合は、それぞれに対応する経路で集計します。既存の分割結果の `fare` と乗車券の券面の `fare` は引き続き発売額を表します。

WASMの計算関数は券種を末尾に置き、JSONのリクエストを第1引数、必要に応じて通知用コールバックを第2引数に取ります。経路指定計算は `{ data, time }`（時間はミリ秒）、分割候補駅は `{ names, replacements? }`、自動分割の確定結果は `{ normal, results }` です。自動分割で分割しない場合は1区間の案を返します。

グラフの `Validate` は検証を行い、`AssignGroupIDs` が探索用の連結成分を割り当てます。グループIDの0は未設定・対象外、1以上は有効な連結成分です。
