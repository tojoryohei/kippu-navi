# 忍者AdMaxの広告フレーム

AdMax は生成した about:blank の document に書き込むため、iframe と CSP の両方で allow-same-origin が必要です。広告から本体の DOM へのアクセスを防ぐため、このディレクトリの public だけを専用の Cloudflare Worker で配信します。本体と同じオリジンには配置しないでください。

初回と広告ファイル変更時は、本体のリリース前にリポジトリ直下で `npx wrangler deploy --config admax/wrangler.jsonc` を実行します。初回は ads.kippu-navi.com のカスタムドメイン設定権限も必要です。本体のデプロイ処理はこの Worker を更新しません。

配信開始後に https://ads.kippu-navi.com/ の HTTPS 応答と CSP を確認し、ステージングで幅 1536px 以上の PC ブラウザから左右の広告枠を確認します。広告の応答がある場合、render_banner が SecurityError で停止せず内部 iframe に書き込めることを確認します。

広告用のレスポンスヘッダーは `admax/public/_headers` で管理します。変更時は広告専用 Worker を再公開してください。
