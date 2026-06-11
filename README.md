# OpenTheWindow

毎日の勉強時間を記録し、カテゴリ別の統計とともに「公開プロフィール」として提示するセルフホスト型 Web アプリケーションです。
自身の学習状況を外部に公開することで自分自身にプレッシャーをかけ学習量を増やせるのではないかと思い自分向けに開発しました。

## コンセプト

- **閲覧は認証不要**(read-only・誰でも閲覧可能)です。記録の入力・管理は単一ユーザー向けの管理画面(`/admin`)で行えます。
- 匿名の統計ページではなく、`display_name`(実名・ハンドルネーム)を明示した公開プロフィールとして運用できます。

## 主な機能

- 日次の勉強記録(カテゴリ・時間・メモ)の手動入力と管理(カテゴリは論理削除によりアーカイブ)
- カテゴリ別の日／週／月単位の統計グラフ
- 連続学習日数(ストリーク)の表示
- 日次目標（勉強時間）の設定と、達成／未達の公開表示
- コントリビューション・ヒートマップ
- 認証不要の公開 read API(`/api/v1`)。公開プロフィールと同一のデータソースのみを返し、AIエージェントや自分用ダッシュボードと連携できるようにしています。

## 技術スタック

- Go 1.25 / [Gin](https://github.com/gin-gonic/gin)
- SQLite([`modernc.org/sqlite`](https://gitlab.com/cznic/sqlite)、Pure Goドライバ。CGO不要)
- セッション認証(`gorilla/sessions`)+ argon2id(`golang.org/x/crypto`)
- CSRF対策(`gorilla/csrf`)
- レートリミット(`golang.org/x/time/rate`)
- OGP画像生成(`fogleman/gg` + `golang.org/x/image`)
- 構造化ログ(標準ライブラリ `log/slog`)

## クイックスタート

```bash
cp .env.example .env

# 起動(マイグレーションは初回起動時に自動適用)
go run ./cmd/server
```

Docker のみで完結させる場合(Go 不要):

```bash
cp .env.example .env
docker compose up -d --build
```

起動ログに表示される `/admin/setup?token=...` へアクセスすると、初回起動セットアップウィザードで管理者アカウント(ユーザー名・パスワード)を作成できます。`SESSION_SECRET` / `CSRF_SECRET` は未設定のままでよく、サーバーが自動生成してDBへ永続化します。`.env` の他の項目については [docs/INSTALL.md](docs/INSTALL.md)を参照してください。

```bash
curl -i http://localhost:8080/healthz   # ヘルスチェック
open  http://localhost:8080/            # 公開プロフィール
open  http://localhost:8080/admin/login # 管理画面
```

## 公開API(`/api/v1`)

認証不要・read-onlyのJSON APIを提供します。書き込みAPIは持ちません。

| エンドポイント | 内容 |
|---|---|
| `GET /api/v1` | ディスカバリ(提供エンドポイント一覧) |
| `GET /api/v1/profile` | 当日サマリ(合計時間・達成/サボり・カテゴリ別)・目標・ストリーク |
| `GET /api/v1/stats` | 日／週／月単位のカテゴリ別集計 |
| `GET /api/v1/timeline` | 直近30日の公開タイムライン |

## デプロイ

- **docker-compose + Caddy**(推奨)：本体に加えCaddyによるリバースプロキシを同梱し、Let's Encryptによる自動HTTPSを行います(`docker-compose.yml` / `Caddyfile`)。`SESSION_SECURE=true`(既定)が前提とするTLS終端を自己ホストでも満たせます。
- **Docker**：マルチステージビルドで `gcr.io/distroless/static-debian12:nonroot` 上に静的バイナリを配置しています(`Dockerfile`)。TLS終端を別途用意済みの場合の手動構成です。
- **systemd**：`DynamicUser=yes` ・ `ProtectSystem=strict` でサンドボックス化されたunit定義(`systemd/openthewindow.service`)を用意しています。

いずれも手順は [docs/INSTALL.md](docs/INSTALL.md) に記載しています。

## ライセンス

GNU Affero General Public License v3.0 (AGPL-3.0) のもとで公開しています。
