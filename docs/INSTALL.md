# OpenTheWindow インストールガイド


## 1. 前提条件

| 配備方式 | 必要なもの |
|---|---|
| ローカル実行 | Go 1.25 以降 |
| Docker | Docker（Engine 24系以降推奨）。`docker compose` サブコマンドを含むバージョン |
| systemd | systemd を備えた Linux、および本ガイド §4.3 で生成する静的バイナリ |

DB は `modernc.org/sqlite`（Pure Go ドライバ）を使用するため、libsqlite3 等の外部ライブラリ・パッケージのインストールは一切不要です。

---

## 2. ソースの配置

本リポジトリ一式を任意のディレクトリに配置してください。以降、そのディレクトリをカレントディレクトリとして進めます。

---

## 3. 環境変数の設定

```bash
cp .env.example .env
```

`.env` を編集してください。`cmd/server/main.go` は起動時に `godotenv.Load()` でカレントディレクトリの `.env` を読み込みます（Docker / systemd では後述の方式で注入します）。

`internal/config/config.go` が定義する設定項目は以下のとおりです。

| 変数名 | 既定値 | 説明 |
|---|---|---|
| `APP_PORT` | `8080` | リッスンポート（未設定時は `PORT` を参照し、それも未設定なら `8080`。`PORT` を自動注入する一部PaaS向け） |
| `APP_PUBLIC_URL` | `http://localhost:8080` | OGP 等で用いる公開URL |
| `DB_PATH` | `./data/openthewindow.db` | SQLite ファイルパス（親ディレクトリは起動時に自動作成されます） |
| `APP_TIMEZONE` | `Asia/Tokyo` | IANA タイムゾーン名（`time.LoadLocation` でパースします。不正値は起動エラーになります） |
| `APP_DEFAULT_ROLLOVER_HOUR` | `4` | 学習日ロールオーバ時刻の既定値（0–23。範囲外は起動エラーになります） |
| `SESSION_SECRET` | （空＝初回起動時に自動生成しDBへ保存） | セッションCookie署名鍵の元データ |
| `CSRF_SECRET` | （空＝初回起動時に自動生成しDBへ保存） | CSRFトークン署名鍵の元データ |
| `SESSION_SECURE` | `true` | セッションCookieの `Secure` 属性 |
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |
| `RATE_LIMIT_RPS` | `5` | 公開エンドポイントのレート制限（req/sec） |
| `RATE_LIMIT_BURST` | `20` | 同上バースト |
| `LOGIN_RATE_LIMIT_RPS` | `0.2` | 管理ログインのレート制限 |
| `LOGIN_RATE_LIMIT_BURST` | `5` | 同上バースト |
| `OG_FONT_REGULAR_PATH` | （空＝組み込み `goregular`） | OGP画像用レギュラーフォント |
| `OG_FONT_BOLD_PATH` | （空＝組み込み `gobold`） | OGP画像用ボールドフォント |
| `TRUSTED_PROXIES` | （空＝なし） | リクエスト元IP（`c.ClientIP()`）の判定で `X-Forwarded-For` 等を信頼するリバースプロキシのIP/CIDR（カンマ区切り）。レートリミットの基準IPに直結します（§3.1参照） |

### 3.1 本番運用前に確認すべき項目

- **`SESSION_SECRET` / `CSRF_SECRET`**
  未設定のままで構いません。サーバーは初回起動時に32バイトの乱数鍵を生成し `settings` テーブル（`session_secret` / `csrf_secret`）へ永続化し、以後の起動ではそれを再利用します（`internal/auth/secrets.go: ResolveSecrets`）。複数インスタンス間でセッションを共有したい場合や、鍵を環境変数側で一元管理したい場合のみ、明示的に値を設定してください（設定した場合はDB保存値より優先されます）。

  ```bash
  openssl rand -base64 32
  ```

- **`SESSION_SECURE`**
  既定値 `true` のまま、TLS終端なしのHTTP環境で運用するとセッションCookieが送信されずログイン不能になります。HTTPSでの運用を前提としており、ローカル検証時のみ `false` に変更してください。自己ホストでTLS終端を別途用意していない場合は、§4.2 の docker-compose（Caddyによる自動HTTPS同梱）を推奨します。

- **`APP_TIMEZONE`**
  「学習日」境界の算出に直結します。実運用タイムゾーンに合わせて設定してください。

- **`TRUSTED_PROXIES`**
  既定（未設定）では Gin は **いかなるプロキシも信頼せず**、`c.ClientIP()` は常に TCP接続元（`RemoteAddr`）を採用します。これは直接公開（プロキシなし）構成での安全側のデフォルトです。
  Nginx/Cloudflare 等のリバースプロキシ配下で運用し、`X-Forwarded-For` から実クライアントIPを取得したい場合は、当該プロキシ自身のIP/CIDR（例：リバースプロキシがlocalhostなら `127.0.0.1`、Dockerブリッジなら該当サブネット）を設定してください。
  **未設定のままプロキシ配下に置く（または逆に、直接公開なのに誤って `0.0.0.0/0` 等を設定する）と、クライアントが任意の `X-Forwarded-For` を送信するだけで `RATE_LIMIT_*` / `LOGIN_RATE_LIMIT_*`（ブルートフォース防御）を回避できてしまいます**。プロキシ構成と本設定が一致していることを必ず確認してください。

---

## 4. 起動方法

### 4.1 ローカル実行（Go ランタイム）

```bash
go run ./cmd/server
```

恒久的に動かす場合は静的バイナリをビルドしてください（`Dockerfile` と同等のフラグです）。

```bash
CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o ./bin/openthewindow-server ./cmd/server
./bin/openthewindow-server
```

初回起動時に `internal/db/migrations/*.sql` のマイグレーションが自動適用されます。事前の手動マイグレーション操作は不要です。

### 4.2 Docker

#### 4.2.1 docker-compose + Caddy（推奨・自動HTTPS同梱）

`docker-compose.yml` は、本体（`app`）に加えて [Caddy](https://caddyserver.com/) によるリバースプロキシを同梱し、Let's Encryptによる自動HTTPS（証明書取得・更新）を行います。`SESSION_SECURE=true`（既定）はHTTPS終端を前提とするため、自己ホストで他にTLS終端を用意していない場合はこの構成を用いてください。

`.env`（§3）には `APP_DOMAIN` に公開ドメイン（例: `study.example.com`）を、`APP_PUBLIC_URL` に `https://<APP_DOMAIN>` を設定しておいてください。

```bash
# 起動。事前にDNSを本ホストへ向け、80/443番ポートをインターネットに開放しておいてください。
docker compose up -d --build
```

- `app` コンテナのポートは公開せず、`caddy` コンテナ（80/443）経由でのみアクセス可能です（`docker-compose.yml` 参照）。
- 証明書・ACMEアカウント情報は名前付きボリューム `caddy-data` に永続化されます。
- ローカル動作確認のみであれば `APP_DOMAIN=localhost` とすると、Caddyの内蔵CAによる自己署名証明書でHTTPS化されます（ブラウザには警告が表示されます）。

#### 4.2.2 docker run（手動構成・TLS終端を別途用意済みの場合）

既存のリバースプロキシ（Nginx等）でTLS終端を行う場合は、イメージを直接起動できます。

```bash
# イメージビルド
docker build -t openthewindow:latest .

# 起動（.env は§3で作成済みのものを使用。DB永続化用の名前付きボリュームを指定）
docker run -d --name openthewindow \
  --env-file .env \
  -p 8080:8080 \
  -v openthewindow-data:/data \
  openthewindow:latest
```

- イメージは `gcr.io/distroless/static-debian12:nonroot`（UID/GID 65532）上で動作します。`/data` はビルド時に当該UID/GIDへ`chown`済みであり、ボリュームマウント時もその所有権が引き継がれます。
- `.env` 内の `DB_PATH` は指定しないでください。イメージの `Dockerfile` で `DB_PATH=/data/openthewindow.db` が固定設定されています。`.env` で上書きすると `/data` ボリューム外に書き込まれ永続化されません。
- ヘルスチェックは `GET /healthz`（`{"status":"ok"}` を200で返却）で行います。配布イメージは `distroless`（シェル・`curl`/`wget`を含まない）のため、`docker`/`docker-compose` の `healthcheck`（exec方式）はこのコンテナ単体では実行できません。`/healthz` はリバースプロキシやモニタリングツールなど**外部**からの監視に用いてください。
- `SESSION_SECURE=true`（既定）のまま手前にTLS終端を置かない場合、ログインがCookie未送信により失敗します（§3.1参照）。

### 4.3 systemd

1. 静的バイナリをビルドし配置します。

   ```bash
   CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /usr/local/bin/openthewindow-server ./cmd/server
   ```

2. 環境変数ファイルを作成します（`systemd/openthewindow.service` の `EnvironmentFile=/etc/openthewindow/openthewindow.env` に対応）。

   ```bash
   sudo install -d -m 0750 /etc/openthewindow
   sudo install -m 0640 .env /etc/openthewindow/openthewindow.env
   ```

   - このファイルから **`DB_PATH` は除外してください**。unit ファイル側で `Environment=DB_PATH=/var/lib/openthewindow/openthewindow.db` が固定指定されており、`StateDirectory=openthewindow`（`DynamicUser=yes` により動的生成されるユーザーが書込可能な `/var/lib/openthewindow`）と整合させてあります。`.env` 側で別パスを指定すると `ProtectSystem=strict` により書き込み不可でクラッシュします。

3. unit ファイルを配置し、有効化します。

   ```bash
   sudo cp systemd/openthewindow.service /etc/systemd/system/
   sudo systemctl daemon-reload
   sudo systemctl enable --now openthewindow.service
   ```

4. ログを確認します。

   ```bash
   sudo journalctl -u openthewindow -f
   ```

---

## 5. 初回セットアップ（管理者アカウントの作成）

管理者アカウント（`settings.admin_username` / `admin_password_hash`）が未作成の間、サーバーは起動時に標準出力（§4の各ログ確認手段）へ次のような一回限りのセットアップURLを出力します。

```
admin account not configured, complete setup to continue setup_url=http://localhost:8080/admin/setup?token=xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

このURL（`APP_PUBLIC_URL` を反映した実際のホスト名・ポート）にブラウザでアクセスし、ユーザー名とパスワードを設定すると管理セッションが開始されます。トークンはプロセスの起動毎に再生成され、永続化されません。アカウント作成後は `/admin/setup` への全アクセスが `/admin/login` へリダイレクトされ、再度ウィザードを開くことはできません（パスワードを忘れた場合は `settings.admin_username` / `admin_password_hash` をDBから直接クリアし、再起動して新しいトークンを発行してください）。

---

## 6. 動作確認

```bash
# ヘルスチェック
curl -i http://localhost:8080/healthz

# 公開プロフィールページ
curl -i http://localhost:8080/

# 管理画面ログイン
open http://localhost:8080/admin/login
```

`SIGTERM`（`docker stop` / `systemctl stop`）受信時は最大10秒のグレースフルシャットダウンが行われます（`cmd/server/main.go`）。