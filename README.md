# きっぷナビ

きっぷナビでは、JR線の乗車券・定期券・IC定期券の運賃を調べられます。きっぷを分けて買った場合の運賃と、通しで買った場合の運賃を比較できます。

- 本番: https://kippu-navi.com

## 公開API

分割検索APIは、きっぷをどの駅で分けるかを駅名で返します。金額は応答に含まれません。認証やAPIキーは不要です。

- [APIの使い方](https://kippu-navi.com/developers/api)・[Markdown版](https://kippu-navi.com/developers/api.md)
- [OpenAPI仕様](https://kippu-navi.com/openapi.json)・[正式駅名一覧](https://kippu-navi.com/developers/stations.json)・[AI向け案内](https://kippu-navi.com/llms.txt)

駅名は一覧の`name`と完全一致が必要です（例: `（中）大久保`、`ＪＲ総持寺`、`姉ケ崎`）。同名駅は路線で確認してください。

## 構成

本番でオンライン検索するときの構成を示します。

![ブラウザ内の運賃計算と、Cloudflare を介して Cloud Run に分割駅を問い合わせる経路](docs/infrastructure.svg)

自動分割検索では、ブラウザが API に分割駅を問い合わせます。画面に表示する運賃は、ブラウザの Web Worker で動く Go / WASM が計算します。オフラインの場合や、通信エラー、タイムアウト、HTTP 408・429・5xx が起きた場合は、専用の Web Worker で分割駅の探索も行います。

[構成図の編集用ファイル（draw.io）](docs/infrastructure.drawio)

| 役割 | 実装 |
| --- | --- |
| 静的ページ・SEO | Astro、`src/pages`、`src/layouts/layout.astro` |
| 計算フォーム | React Islands、`src/app/fare`、`src/app/split` |
| 計算エンジン | Go / WASM、共有Web Worker |
| 分割経路探索API | Go、Cloud Run（本番・ステージング別サービス）、Cloudflare Edge Cache（本番のみ） |
| 静的配信 | Cloudflare Workers Static Assets |
| API・計測プロキシ | `workers/frontend.mjs` の `/api/*`、`/ingest/*`、`/monitoring` |
| フォント | Noto Sans JPを静的資材として自サイトから配信 |

画面遷移には Astro の ClientRouter を使います。内部リンクは画面内に入るとプリフェッチします。フッターのリンクは対象外です。

運賃計算、自動分割検索、経路指定の分割計算は、それぞれ画面遷移時にフォームを保持します。通常の計算では Web Worker を共有し、古いリクエストの結果は破棄します。

## ローカル開発

Node.js 26.13.1以上（`package.json` の `engines.node`）、および`calculation-engine/go.mod`に指定されたGoが必要です。

初回はGoの依存取得にTakumiGuardを設定します（認証不要のブロック機能を使用）。この設定は端末のGo設定に永続保存され、ほかのGoプロジェクトにも適用されます。

```sh
go env -w GOPROXY=https://golang.flatt.tech
go env GOPROXY
```

出力が `https://golang.flatt.tech` であることを確認してください。シェルで `GOPROXY` を指定している場合も同じ値を使い、`,direct` などのフォールバックは追加しません。設定は今後の依存取得に適用されます。

クラウド認証情報、`.env`、サーバー用の`pass.bin`・`ticket.bin`は不要です。以下の手順だけで乗車券・定期券・IC定期券を利用できます。

```sh
npm ci
npm run dev:api
```

API を起動したまま、別のターミナルで開発サーバーを起動します。

```sh
npm run dev
```

開発サーバーは http://localhost:3000 で起動します。自動分割検索は `/split/auto/ticket` で試せます。`/api/*` の転送先は `localhost:8080` です。`DEV_API_ORIGIN` で変更できます。

起動時に WASM と2種類のグラフを生成し、同じ Go に付属する `wasm_exec.js` をコピーします。Go のコードやグラフを変更したら、`npm run dev:engine` を実行してブラウザを再読み込みしてください。API 側にも変更を反映するには、`npm run dev:api` を再起動します。

### 探索を高速化する任意の準備

API は事前計算ファイルがなくても起動し、リクエストごとに計算します。探索を速くしたい場合は、必要なファイルを生成してください。

```sh
npm run generate:pass-fares
npm run generate:ticket-fares
```

生成先は `calculation-engine/data/precomputed/` です。API は定期券・IC定期券に `pass.bin`、乗車券に `ticket.bin` を使います。読み込みに失敗した場合や駅数が一致しない場合も、リクエストごとの計算に切り替えます。読み込み先は `PRECOMPUTED_DATA_DIR` で変更できます。

これらのファイルはサーバー専用です。API のデプロイ時には生成元のハッシュでキャッシュを照合し、必要なファイルを GitHub Actions で生成します。

## ビルド・検証

```sh
npm run typecheck
npm run lint
npm run format:check
npm run knip
npx playwright install chromium
npm run test:e2e
npm run test:dev
npm start
```

Astro・TypeScript・TSXの整形には `npm run format`、Goの整形にはリポジトリルートから `gofmt -w calculation-engine` を実行します。CIでも両方の整形をチェックします。

`test:e2e` は通常、アプリをビルドし、4321番ポートでブラウザテストを実行します。WASM は実物を使い、API の応答はテスト側で用意します。

`test:dev` は開発サーバー（3018番）と事前計算ファイルのない実 API（18080番）を起動します。起動確認では乗車券、3箇月の定期券、6箇月のIC定期券を検索し、経路指定の WASM 計算も確認します。

ローカルでは両テストが同じ WASM 資材を生成するため、順番に実行してください。インストール済みの Chrome を使う場合は `PLAYWRIGHT_CHANNEL=chrome` を指定します。

`npm run build` はステージング向けの静的資材を `dist/` に生成します。本番向けには `DEPLOY_ENVIRONMENT=production npm run build` を実行します。`npm start` でビルド結果をプレビューできます。

## 環境変数とキャッシュ

| 変数 | 用途 |
| --- | --- |
| `PUBLIC_GOOGLE_ANALYTICS_ID` | GA4測定ID。ページビューの集計だけに使用 |
| `PUBLIC_POSTHOG_KEY` | PostHogキー。ページ閲覧・検索・パフォーマンスの計測に使用 |
| `PUBLIC_SENTRY_DSN` | Sentry DSN。ブラウザのシステム例外だけに使用 |
| `PUBLIC_WASM_VERSION` | ビルドスクリプトが自動生成する内容ハッシュ。手動指定不要 |
| `DEPLOY_ENVIRONMENT` | `staging`または`production` |
| `API_ORIGIN` | Cloudflare Workerの転送先兼Cloud Run IDトークンのaudience。環境別の`run.app`サービスURL |
| `GCP_SERVICE_ACCOUNT_EMAIL` | Worker secret。環境別Cloud Run Invokerサービスアカウント |
| `GCP_SERVICE_ACCOUNT_PRIVATE_KEY` | Worker secret。InvokerサービスアカウントのPKCS#8秘密鍵 |
| `SENTRY_DSN` | Worker secret。`/monitoring`の固定転送先検証に使用 |
| `SENTRY_ORG` / `SENTRY_PROJECT` | Sentryのソースマップアップロード先 |
| `SENTRY_AUTH_TOKEN` | 本番公開時に Secret Manager から取得。リリースの作成・確定とソースマップのアップロードに使用 |

ローカルで計測を試す場合は、使うサービスの `PUBLIC_*` キーまたは DSN を `.env.local` に設定します。デプロイ時は GitHub の Repository Variables を使います。公開用の計測設定と `SENTRY_ORG`・`SENTRY_PROJECT` は、`PRODUCTION_` または `STAGING_` 付きの値が共通値より優先されます。

`SENTRY_AUTH_TOKEN` は [デプロイ手順](docs/deployment.md)に従って Google Cloud Secret Manager に、Cloudflare Worker の3つの secret は環境ごとに登録します。

### キャッシュ

WASM・Goランタイム・2種類のBINの内容からSHA-256を計算し、`/engine/<hash>/`へまとめて配置します。UIだけの変更ではエンジンURLは変わりません。エンジンは1年間のimmutableキャッシュ、HTMLはStatic Assetsの更新管理を使います。本番では、自動分割検索の3つのGET APIで、2xxの応答をCloudflareに30日間キャッシュする設定です。ブラウザ向けの有効期間は0秒です。ステージングでは共有キャッシュを使わず、応答に `Cache-Control: no-store` を付けます。`deployment.json`で環境・コミット・エンジンバージョンを確認できます。

## 監視と調査

| 基盤 | 責務 | 送信しない情報 |
| --- | --- | --- |
| Google Analytics 4 | 絶対URL（クエリ文字列を含む）とページタイトルを使ったページビュー集計 | 独立したイベント項目としての検索条件・計算結果・エラー情報 |
| PostHog | パス別ページビュー、検索条件（駅名・経路・検索URL）、検索種別・成否・時間区分、運賃・節約額の匿名集計 | エラー本文、一意の検索ID、個人プロファイル、セッション記録 |
| Sentry | ブラウザ、React、Web Worker、WASMのシステム例外 | Cookie、認証ヘッダー、ユーザー識別、成功検索 |
| Cloudflare Workers Logs | Edgeプロキシのstatus、遅延、キャッシュ、転送失敗 | 駅名や経路を独立フィールドまたはメッセージに複製しない |
| Google Cloud Logging | Cloud Run APIのstatus、遅延、panic、起動失敗 | 駅名や計算経路をログ本文に出さない |

PostHog は匿名の識別子を Cookie（365日）とローカルストレージに保存し、再訪も同じブラウザとして集計します。検索イベントには駅名、経路、検索 URL、計算結果を含めます。

API 障害は、記録された `request_id` で Sentry、Cloudflare Workers Logs、Google Cloud Logging を照合します。ブラウザ内の計算エラーは、Sentry の `error_code`、`error_stage`、`engine_version` と障害時の URL を確認してください。

GA4 にアプリから送るイベントはページビューです。タグは `www.googletagmanager.com` から読み込む実装で、Google tag gateway は Cloudflare 側で設定します。

## デプロイ

本番・ステージングのデプロイ、Cloud Run認証、鍵ローテーションは[運用手順](docs/deployment.md)を参照してください。API更新時はCloud Runの配信Revision・SHAと固定3ケースの直接検索を検証します。公開サイト・Cloudflare接続・公開WASM・画面上の計算結果はデプロイ後検証の対象外です。

## 著作権

Copyright © 2025-2026 きっぷナビ. All Rights Reserved.
