# デプロイ・運用手順

## デプロイ構成

本番は `deploy-production.yml`、ステージングは `deploy-staging.yml` を使います。どちらも GitHub Actions で main を選んで手動で実行します。push や PR のマージでデプロイが始まることはありません。

両方のワークフローが `deploy-release.yml` を呼び出します。同じ環境へのデプロイが重ならないようにしたうえで、更新対象に応じてフロントエンドや API の子ワークフローを実行します。子ワークフローは直接起動できません。

[デプロイ後検証・初期設定・受入・復旧手順](deployment-verification.md)を参照してください。通常公開では本番は main、ステージングは指定ブランチの先頭 SHA を固定し、両サービス更新時はフロントエンド→API→Cloud Run直接検証の順に実行します。初回受入と本番有効化は完了しており、導入時だけの本番ゲートは撤去します。公開サイトへのHTTP・ブラウザー検証はデプロイ処理に含めず、フロントエンドのみの更新では公開後の動作確認を行いません。

## 手動デプロイ

1. 必要な変更をマージし、`Deploy staging`をmainから実行して、検証対象の非mainブランチを`branch`に指定します。
2. 動作確認とrelease-pleaseのリリースPRのマージを終えたら、`Deploy production`をmainから実行します。
3. ワークフローの最終結果と対象SHAを確認します。

両環境とも`components`は`auto`が既定です。実配信中のCloud Runリビジョンと比較し、APIの更新が不要ならフロントエンドだけを公開します。必要に応じて`all`・`frontend`・`api`を選べます。本番の通常公開は`mode=normal`でmain先頭のSHAを取得し、ステージングは指定ブランチの先頭SHAを取得します。待機中に先端が変わった場合は公開を拒否するため、最新の対象で再実行してください。

本番の復旧は`mode=restore`に切り替え、過去の検証済み完全SHAを`target_sha`、理由を`reason`に指定します。復旧時は`components`の選択にかかわらず両サービスを更新します。通常公開では復旧用のSHAと理由は空欄にしてください。

release-pleaseによるバージョン更新・CHANGELOG・GitHub Releaseの作成は引き続き自動処理します。GitHub Releaseの作成だけでは本番に反映されません。本番公開までにmainへ追加でマージした変更も公開対象になるため、実行時の対象SHAを確認してください。

## ステージングの検索エンジン設定

公開 API の案内は本番向けです。ステージングでは、静的ファイルと Worker が返す API 応答に `X-Robots-Tag: noindex, nofollow` を付けます。Googlebot がこのヘッダーを読めるよう、robots.txt では Googlebot にクロールを許可し、ほかのクローラーには全パスのクロールを拒否するよう指定します。

ステージングの llms.txt は本番を参照するよう案内します。API の場所を知らせる HTTP Link ヘッダー、workers.dev の URL、プレビュー URL は無効にしています。これらの設定は本番には適用しません。

クローラーへの指示だけでは、URL の発見やアクセスを防げません。Google の検索結果にすでに載った URL は、次のクロールまで残る場合があります。削除を急ぐときは Search Console の削除ツールを使ってください。

## セキュリティヘッダー

Astroは`output: "static"`のため、HTML・JS・WASMなどの静的レスポンスのヘッダーは`public/_headers`で管理します。ビルド時に`dist/_headers`へコピーされ、Cloudflare Static Assetsが適用します。Astro middlewareやHTMLのmetaタグではHTTPレスポンスヘッダーの代替になりません。Workerが生成する`/api/*`、`/ingest/*`、`/monitoring`、`/manifest.webmanifest`のレスポンスにはこの設定は適用されません。

現行ポリシーは互換性を優先した移行用CSPであり、厳格なXSS対策が完成した状態ではありません。

- `script-src`の`unsafe-inline`はAstroの生成するインラインコードなどのために維持しています。任意のインラインスクリプトも許可するため、XSS防御には限界があります。
- 既存の`unsafe-eval`はWASM実行も許可します。`wasm-unsafe-eval`への制限強化は、広告撤去とは別に互換性を確認して行います。
- nonceと`strict-dynamic`への移行には、リクエストごとに予測不能なnonceを発行し、HTMLのスクリプトとヘッダーを一致させる配信設計、およびAstro ClientRouterの遷移検証が必要です。固定nonceをビルド成果物へ埋め込んではいけません。
- フォントは`@fontsource-variable/noto-sans-jp`で自己配信しています。外部Google Fonts、Firebase、旧`assets.kippu-navi.com`への直接通信は現在のソースにないため許可を削除しています。広告サービス専用の配信先許可は撤去しています。従来のPostHog許可と汎用の画像・スタイル設定は維持しています。
- `object-src 'none'`、`base-uri 'none'`、`form-action 'self'`で埋め込みオブジェクト・baseタグ・外部フォーム送信を制限します。問い合わせ先のGoogle Formsは別オリジンのiframe内で動作するため、親文書の`form-action`の対象ではありません。
- `Permissions-Policy`、`Referrer-Policy`、同一オリジンの埋め込みのみ許可する`frame-ancestors`と`X-Frame-Options`を維持し、MIME sniffingを防ぐ`X-Content-Type-Options: nosniff`を追加しています。

移行時は、まずステージングでレスポンスヘッダー、GA4、PostHog、問い合わせフォーム、計算用WASM、PWAとページ遷移を確認してください。Cloudflareの既存レスポンスヘッダールールが残っていると上書き・重複によって新しい設定を正しく検証できないため、対象環境のルールも確認します。本番デプロイ後にアプリのヘッダーが返ることを確認してから旧ルールを無効化し、再度確認してください。`astro dev`や通常のpreviewは`_headers`を適用しないため、そこで表示できるだけでは本番互換性の確認になりません。

参考: [Cloudflare Static Assetsのヘッダー](https://developers.cloudflare.com/workers/static-assets/headers/)、[MDN script-src](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy/script-src)。

## Cloud Run認証の初期設定

Cloud RunはIAM認証を必須とし、環境別のCloudflare Worker用SAと検証専用SAだけに、対象サービスの`roles/run.invoker`を付与します。API実行用サービスアカウントにはプロジェクトロールを付与しません。以下は初回のみ、Google Cloud管理権限を持つ端末で実行します。`GITHUB_DEPLOY_SA`には`WIF_PROVIDER`から利用しているGitHub Actions用サービスアカウントを指定してください。

```sh
PROJECT_ID=bubbly-trail-470023-e4
REGION=asia-northeast1
GITHUB_DEPLOY_SA=github-actions-deployer@bubbly-trail-470023-e4.iam.gserviceaccount.com

gcloud iam service-accounts create calculation-engine-runtime --project="$PROJECT_ID" --display-name='Calculation Engine runtime (production)'
gcloud iam service-accounts create calculation-engine-stg-runtime --project="$PROJECT_ID" --display-name='Calculation Engine runtime (staging)'
gcloud iam service-accounts create cloudflare-api-invoker --project="$PROJECT_ID" --display-name='Cloudflare API invoker (production)'
gcloud iam service-accounts create cloudflare-api-invoker-stg --project="$PROJECT_ID" --display-name='Cloudflare API invoker (staging)'

for runtime_account in calculation-engine-runtime calculation-engine-stg-runtime; do
  gcloud iam service-accounts add-iam-policy-binding \
    "$runtime_account@$PROJECT_ID.iam.gserviceaccount.com" \
    --project="$PROJECT_ID" \
    --member="serviceAccount:$GITHUB_DEPLOY_SA" \
    --role='roles/iam.serviceAccountUser'
done

gcloud run services add-iam-policy-binding calculation-engine \
  --project="$PROJECT_ID" --region="$REGION" \
  --member="serviceAccount:cloudflare-api-invoker@$PROJECT_ID.iam.gserviceaccount.com" \
  --role='roles/run.invoker'
gcloud run services add-iam-policy-binding calculation-engine-staging \
  --project="$PROJECT_ID" --region="$REGION" \
  --member="serviceAccount:cloudflare-api-invoker-stg@$PROJECT_ID.iam.gserviceaccount.com" \
  --role='roles/run.invoker'
```

環境ごとに鍵を一時ファイルへ作成し、Cloudflare Secretsへ登録します。`mktemp`が表示したパスを`KEY_FILE`へ指定し、登録後は秘密鍵ファイルを安全に削除してください。

```sh
KEY_FILE=$(mktemp)
INVOKER_ACCOUNT=cloudflare-api-invoker-stg
WORKER_ENV=staging
gcloud iam service-accounts keys create "$KEY_FILE" \
  --iam-account="$INVOKER_ACCOUNT@$PROJECT_ID.iam.gserviceaccount.com" \
  --project="$PROJECT_ID"
jq -r '.client_email' "$KEY_FILE" | npx wrangler secret put GCP_SERVICE_ACCOUNT_EMAIL --env "$WORKER_ENV"
jq -r '.private_key' "$KEY_FILE" | npx wrangler secret put GCP_SERVICE_ACCOUNT_PRIVATE_KEY --env "$WORKER_ENV"
```

ステージングでは`cloudflare-api-invoker-stg`と`staging`、本番では`cloudflare-api-invoker`と`production`を使います。初回設定では、両環境のWorker Secrets登録とフロントエンドデプロイを先に完了し、その後APIをデプロイしてIAM認証を有効化します。

## 鍵のローテーション

新しい鍵を作成して同じ2つのWorker Secretsを更新し、Cloudflare経由の疎通確認後に古い鍵を`gcloud iam service-accounts keys delete`で削除します。常に先に新しい鍵へ切り替え、障害時に戻せる状態で確認してください。

## Cloud Run認証の確認

- `run.app` URLへ認証なしでアクセスして403になることを確認します。IAMで拒否されたリクエストはコンテナログに到達しません。
- Cloudflareの対象環境から各`/api/*`を呼び、正常応答と`X-Request-ID`を確認します。トークン交換失敗時はWorkerが502を返します。
- `gcloud run services describe`の`spec.template.spec.serviceAccountName`が環境別ランタイムサービスアカウントになっていることを確認します。
- `gcloud run services get-iam-policy`に`allUsers`の`roles/run.invoker`がなく、対応するCloudflare Invokerと検証専用SAだけが登録されていることを確認します。

## APIキャッシュのパージ

本番で運賃・路線データまたは分割経路探索ロジックを更新した場合は、Cloudflare DashboardからAPIキャッシュを手動でパージします。WorkerのサブリクエストキャッシュはCloud Run側URLをキーにするため、Custom Purgeでは本番の`calculation-engine...run.app/api/` prefixを指定します。キャッシュと無関係なAPI変更ではパージ不要です。

## エージェント向けMarkdown配信

ビルド時にHTMLの本文をTurndownでMarkdownへ変換し、`dist/agent-markdown/` に保存します。サイト共通のナビゲーション・スクリプト・入力フォームを除去し、記事の見出し・表・リンクを残します。`/developers/api` は既存のMarkdown文書を利用します。

Workerは `Accept: text/markdown` がHTML以上の優先度で指定されたGET・HEADにMarkdownを返し、通常のブラウザにはHTMLを返します。両方に `Vary: Accept` を付与します。クエリに応じた計算結果は含まず、公開ページの説明文を返します。トークン数は算出していないため `x-markdown-tokens` は付与しません。

対象のHTMLルートだけ `wrangler.jsonc` の `assets.run_worker_first` に追加しています。ページを追加する際はこの設定も更新してください。設定漏れはビルド時に検出します。JS・CSS・WASM等の配信経路は維持します。Cloudflare有料プランのMarkdown for Agents設定は不要です。

### フロントエンドのデプロイ用トークン

切り替え前に Google Cloud プロジェクト `bubbly-trail-470023-e4` で Secret Manager API を有効化し、以下を `staging` と `production` の各環境で設定します。

| Secret Manager のシークレット名（ENV は環境名） | 保存する値 | GitHub Environment Variable に登録する専用サービスアカウントのメール |
|---|---|---|
| `kippu-navi-production-sentry-auth-token` | 本番だけで使用する Sentry のリリース・ソースマップ用トークン | `SENTRY_UPLOAD_SA` |
| `kippu-navi-ENV-cloudflare-workers-api-token` | 対象 Worker のデプロイ用トークン | `CLOUDFLARE_DEPLOY_SA` |

各シークレットに有効なバージョンを登録し、そのシークレット上で対応するサービスアカウントにだけ `roles/secretmanager.secretAccessor` を付与します。各アカウントの `roles/iam.workloadIdentityUser` は既存の WIF プロバイダー経由で対象リポジトリ・対象 Environment の保護されたデプロイだけに許可します。同じ Environment の両ジョブは同じ OIDC subject を持つため、専用アカウントへの分割はジョブ間の強制的なアクセス境界にはなりません。

既存の `WIF_PROVIDER`、`SA_EMAIL`、`CLOUDFLARE_ACCOUNT_ID` の識別子を、同名の GitHub Environment Variables に登録します。ステージングで Worker の公開、本番で Sentry のリリース確定と Worker の公開を確認してから旧 GitHub Secrets を削除します。
