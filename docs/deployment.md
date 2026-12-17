# デプロイ・運用手順

## デプロイ構成

本番は `deploy-production.yml`、ステージングは `deploy-staging.yml` を使います。どちらも GitHub Actions で main を選んで手動で実行します。push や PR のマージでデプロイが始まることはありません。

両方のワークフローが `deploy-release.yml` を呼び出します。同じ環境へのデプロイが重ならないようにしたうえで、更新対象に応じてフロントエンドや API の子ワークフローを実行します。子ワークフローは直接起動できません。

[デプロイ後検証・初期設定・受入・復旧手順](deployment-verification.md)を参照してください。通常公開では本番は main、ステージングは指定ブランチの先頭 SHA を固定し、両サービス更新時はフロントエンド→API→Cloud Run直接検証の順に実行します。初回受入と本番有効化は完了しており、導入時だけの本番ゲートは撤去します。公開サイトへのHTTP・ブラウザー検証はデプロイ処理に含めず、フロントエンドのみの更新では公開後の動作確認を行いません。

## GitHub Environments の保護

GitHub の Settings → Environments で `staging` と `production` の両方に対し、Deployment branches and tags を「Selected branches and tags」に設定し、Branch の `main` だけを許可します。同名のタグも許可しません。環境を再作成した場合は、この制限を再設定してください。

GitHub が照合するのはワークフローを起動したブランチです。ステージングでは「Use workflow from」に `main` を選び、入力欄の `branch` に検証対象のブランチを指定できます。

GitHub CLI で対象リポジトリの環境設定を読み取れるアカウントにログインし、`node scripts/deploy/verify-environments.mjs` を実行すると、両環境の許可ルールを確認できます。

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

## Worker から Cloud Run への OIDC 認証

Cloudflare の `CLOUD_RUN` バインディングが対象サービスの ID トークンを付けます。公開用の設定は `scripts/deploy/wrangler-settings.json`、手元の設定は `wrangler.jsonc` にあります。各環境の `target_url` は `API_ORIGIN` と同じ値にします。

Google Cloud の `cloudflare-workers` プールの `cloudflare` プロバイダでは、対象アカウントの `https://oidc.cloudflare.com/accounts/<ACCOUNT_ID>/federated` を発行元とし、`google.subject=assertion.sub` を設定します。`assertion.execution == 'deployed'` と本番・ステージングの Worker ID の両方で制限します。

各サービスアカウントの `roles/iam.workloadIdentityUser` は、対応する環境の `principal://iam.googleapis.com/projects/198310540092/locations/global/workloadIdentityPools/cloudflare-workers/subject/worker:<WORKER_ID>` に限定します。Worker を作り直す場合は新しい ID を確認し、プロバイダの条件と対応する IAM バインディングを更新します。

認証方式を切り替える際はステージングから公開し、トークン更新後にも API が成功することを確認します。本番では同じ検索を繰り返してキャッシュと応答時間を比較します。旧鍵は両環境で新方式の動作を確認してから失効し、旧 Secrets を削除後に再度 API を確認します。

## Cloud Run認証の確認

- `run.app` URLへ認証なしでアクセスして403になることを確認します。IAMで拒否されたリクエストはコンテナログに到達しません。
- Cloudflareの対象環境から各`/api/*`を呼び、正常応答と`X-Request-ID`を確認します。トークン交換失敗時はWorkerが502を返します。
- `gcloud run services describe`の`spec.template.spec.serviceAccountName`が環境別ランタイムサービスアカウントになっていることを確認します。
- `gcloud run services get-iam-policy`に`allUsers`の`roles/run.invoker`がなく、対応するCloudflare Invokerと検証専用SAだけが登録されていることを確認します。

## APIキャッシュのパージ

本番で運賃・路線データまたは分割経路探索ロジックを更新した場合は、Cloudflare DashboardからAPIキャッシュを手動でパージします。Workers Cache API は正規化した公開URLをキーにするため、Custom Purgeでは本番の`kippu-navi.com/api/` prefixを指定します。同じ拠点で同じ検索を繰り返し、`X-Api-Cache` が `HIT` になることを確認します。キャッシュと無関係なAPI変更ではパージ不要です。

## エージェント向けMarkdown配信

ビルド時にHTMLの本文をTurndownでMarkdownへ変換し、`dist/agent-markdown/` に保存します。サイト共通のナビゲーション・スクリプト・入力フォームを除去し、記事の見出し・表・リンクを残します。`/developers/api` は既存のMarkdown文書を利用します。

Workerは `Accept: text/markdown` がHTML以上の優先度で指定されたGET・HEADにMarkdownを返し、通常のブラウザにはHTMLを返します。両方に `Vary: Accept` を付与します。クエリに応じた計算結果は含まず、公開ページの説明文を返します。トークン数は算出していないため `x-markdown-tokens` は付与しません。

対象のHTMLルートだけ `wrangler.jsonc` の `assets.run_worker_first` に追加しています。ページを追加する際はこの設定も更新してください。設定漏れはビルド時に検出します。JS・CSS・WASM等の配信経路は維持します。Cloudflare有料プランのMarkdown for Agents設定は不要です。

### フロントエンドのデプロイ用トークン

切り替え前に Google Cloud プロジェクト `bubbly-trail-470023-e4` で Secret Manager API を有効化し、以下を `staging` と `production` の各環境で設定します。

| Secret Manager のシークレット名（ENV は環境名） | 保存する値 | 公開設定に記載する専用サービスアカウントのメール |
|---|---|---|
| `kippu-navi-production-sentry-auth-token` | 本番だけで使用する Sentry のリリース・ソースマップ用トークン | `SENTRY_UPLOAD_SA` |
| `kippu-navi-ENV-cloudflare-workers-api-token` | 対象 Worker のデプロイ用トークン | `CLOUDFLARE_DEPLOY_SA` |

各シークレットに有効なバージョンを登録し、そのシークレット上で対応するサービスアカウントにだけ `roles/secretmanager.secretAccessor` を付与します。各アカウントの `roles/iam.workloadIdentityUser` は既存の WIF プロバイダー経由で対象リポジトリ・対象 Environment の保護されたデプロイだけに許可します。同じ Environment の両ジョブは同じ OIDC subject を持つため、専用アカウントへの分割はジョブ間の強制的なアクセス境界にはなりません。

公開可能な識別子と計測設定は [settings.json](../scripts/deploy/settings.json) で管理します。実行時に固定した main のコミットから読み込み、`common` に `staging` または `production` の値を上書きします。各ジョブは必要な項目だけを取得します。API トークンや秘密鍵は登録しないでください。GitHub Environments は公開先の制限と OIDC 認証に使用します。
