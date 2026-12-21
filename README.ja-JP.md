<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind Toolkit｜風行" />

# GoWind Toolkit｜風行

**Go-Kratos マイクロサービスエコシステムのためのオールインワンツールキット：スキャフォールド・自動コード生成・開発支援・運用ツール・CLI と可視化デスクトップクライアント**

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev/)
[![Kratos](https://img.shields.io/badge/Kratos-2.x-00ADD8?logo=go&logoColor=white)](https://go-kratos.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vuedotjs)](https://vuejs.org/)
[![Wails](https://img.shields.io/badge/Wails-v2-DF6C75)](https://wails.io/)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-toolkit?style=flat-square)](https://github.com/tx7do/go-wind-toolkit/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)

[English](./README.en-US.md) | [中文](./README.md) | **日本語**

</div>

---

Go-Kratos マイクロサービスエコシステム向けの**オールインワンツールキット**です。スキャフォールド、自動コード生成、開発支援、運用ツール、CLI、可視化デスクトップクライアントを含みます。

## プロジェクト構成

```
go-wind-toolkit/
├── gowind/            # モジュール 1: CLI + 共有ライブラリ
│   ├── cmd/gow/       # CLI エントリポイント (go install .../cmd/gow@latest)
│   ├── pkg/           # エクスポートライブラリ（CLI と UI の共用）
│   │   ├── generators/      # コード生成テンプレート & エンジン
│   │   ├── sqlkratos/       # SQL → 完全な Kratos サービス生成
│   │   ├── sqlorm/          # SQL → ORM (ent/gorm) 生成
│   │   ├── sqlproto/        # SQL → Protobuf/gRPC/REST 変換
│   │   ├── service/         # サービススキャフォールド生成
│   │   ├── extract/         # マイクロサービスモジュール抽出
│   │   └── configexporter/  # 設定エクスポート (Consul/Etcd/Nacos)
│   └── internal/     # CLI 固有コード
├── gowind-uiapp/      # モジュール 2: Wails デスクトップ UI
│   ├── main.go
│   ├── frontend/     # Vue.js フロントエンド
│   └── internal/     # UI 固有コード
├── protoc-gen-*/      # 独立公開の protoc プラグイン（go-http / typescript-http / dart-http / fieldmap / go-redact / wind-errors / common）
├── docs/              # コマンド別詳細ドキュメント（docs/gow-*.md）とブランド資産
└── README.md
```

## 機能一覧

| 機能 | CLI | デスクトップ UI |
|---|:---:|:---:|
| プロジェクトスキャフォールド (`gow new`) | ✅ | ✅ |
| マイクロサービス追加 (`gow add service`) | ✅ | ✅ |
| データベース駆動 CRUD コード生成 | ✅ | ✅ |
| Ent / GORM モデル生成 | ✅ | ✅ |
| Protobuf gRPC & REST 定義生成 | ✅ | ✅ |
| Wire 依存性注入生成 | ✅ | ✅ |
| フロントエンド CRUD ページ生成 (`gow frontend`) | ✅ | ✅ |
| マイクロサービスモジュール抽出 (`gow extract`) | ✅ | — |
| Consul / Etcd / Nacos への設定エクスポート (`gow config`) | ✅ | ✅ |
| ホットリロード実行 (`gow run --watch`) | ✅ | — |
| ent schema 逆引き DDL 出力 (`gow migrate`) | ✅ | — |
| OpenAPI ドキュメント生成 (`gow openapi`) | ✅ | — |
| TS / Dart クライアント SDK 生成 (`gow client`) | ✅ | — |
| テーブル設定とサービス割り当ての可視化 | — | ✅ |
| AI 支援 DDL 生成 & マイクロサービス分割 | — | ✅ |
| AI コードレビュー | — | ✅ |
| サービス起動/停止管理 | — | ✅ |
| 開発ツール (buf/wire/ent) | — | ✅ |

## コマンドドキュメント

各コマンドの詳細ドキュメント（使い方・動作詳細・全フラグ）— 中国語で記述：

| コマンド | 説明 |
|:---|:---|
| [`gow new`](./docs/gow-new.md) | プロジェクトスキャフォールド（内蔵/外部テンプレート、モジュール名書き換え） |
| [`gow add service`](./docs/gow-add-service.md) | マイクロサービス追加（grpc/rest/websocket × ent/gorm、手書き配線または wire） |
| [`gow run`](./docs/gow-run.md) | サービス実行とホットリロード（影響を受けたサービスのみ再起動） |
| [`gow generate`](./docs/gow-generate.md) | データベース駆動 CRUD フルチェーン生成（DSN/DDL/ent://gorm://、ドリフト検査） |
| [`gow frontend`](./docs/gow-frontend.md) | フロントエンド CRUD ページ生成（vue-element / vue-vben / react） |
| [`gow openapi`](./docs/gow-openapi.md) | OpenAPI 3.0 ドキュメント生成（frontend へ供給） |
| [`gow client`](./docs/gow-client.md) | TS / Dart クライアント SDK 生成 |
| [`gow config`](./docs/gow-config.md) | Consul / Etcd / Nacos への設定エクスポート |
| [`gow ent`](./docs/gow-ent.md) | Ent schema 管理とコード生成 |
| [`gow wire`](./docs/gow-wire.md) | Wire 依存性注入生成（wire 形態のサービスのみ） |
| [`gow api`](./docs/gow-api.md) | Protobuf / API コード生成 |
| [`gow migrate`](./docs/gow-migrate.md) | ent schema 逆引き DDL とバージョン化マイグレーション |
| [`gow extract`](./docs/gow-extract.md) | マイクロサービスモジュール抽出（漸進的分割） |
| [`gow doctor`](./docs/gow-doctor.md) | 環境チェック |
| [`gow version`](./docs/gow-version.md) | バージョンとビルド情報 |

## デスクトップクライアント — gowind-uiapp

[Wails](https://wails.io/)（Go + Vue 3）で構築されたクロスプラットフォームのデスクトップアプリケーション。Go-Kratos マイクロサービス開発に可視化されたオールインワンツールを提供します。

> 👉 はじめに[ハンズオンチュートリアル](./gowind-uiapp/docs/tutorial.md)（中国語）へ：1 枚のテーブルからフロント・バックエンド一式まで。

### バックエンドコード生成

ウィザード形式の画面で、データベーススキーマから完全なマイクロサービスコードまでの一連の生成フローを完結できます。スキーマの取り込みは、データベースへの直接接続（MySQL・PostgreSQL・SQLite）、SQL ファイル、リモート URL、オンラインエディタの 4 方式に対応。テーブルごとに所属マイクロサービスを割り当て、Proto パッケージ戦略（テーブル毎 / サービス毎 / カスタム）を設定し、ORM タイプ（Ent / GORM）を選択すれば、gRPC または REST のサービスコードをワンクリックで生成し、後処理（`go mod tidy` → `buf generate` → `ent generate` → `wire generate`）まで自動実行します。

> データソースは MySQL / PostgreSQL / SQLite 接続、DDL テキスト（SQL ファイル / リモート URL / オンラインエディタ）、`ent://<dir>` / `gorm://<dir>` の Go ソースディレクトリに対応。SQLite はデータベースファイルを直接指定します（`sqlite://<path>.db`、CLI では拡張子なしの `.db` パスも可）。Oracle 接続は生成データソースとして使用できません。

### フロントエンドコード生成

OpenAPI 定義をもとに、フロントエンド管理画面のコード一式を自動生成します。主要 3 フレームワークに対応：

- **Vue 3 + Element Plus**：API 呼び出しレイヤー、Vue Query Composable、一覧ページ（テーブル + 検索 + ページネーション）、編集ドロワー、ルーティング設定、i18n 言語ファイル
- **Vue 3 + Vben Admin**（VxeGrid + useVbenDrawer）：API 呼び出しレイヤー、Composable、一覧ページ、編集ドロワー、ルーティング設定、i18n（ページ + メニュー）
- **React + Ant Design Pro**（ProTable + DrawerForm）：API 呼び出しレイヤー、React Query Hooks、一覧ページ、編集ドロワー、ルーティング設定、i18n 言語ファイル

### リモート設定エクスポート

ローカルの設定ファイルを Consul・Etcd・Nacos へワンクリックでエクスポート。一括エクスポートとサービス単位の選択的エクスポートに対応します。

### AI アシスタント

複数の LLM プロバイダー（OpenAI、DeepSeek、Ollama など）を統合。自然言語の要件からの DDL 生成、AI によるマイクロサービス分割支援、コードレビューに対応し、開発の意思決定を加速します。

### 開発ツール

`buf generate`、`ent generate`、`wire generate`、`go mod tidy`、サービス起動/停止管理など、よく使う開発コマンドを内蔵。ターミナルを切り替える必要がありません。

## CLI のインストール

```shell
go install github.com/tx7do/go-wind-toolkit/gowind/cmd/gow@latest
```

## クイックスタート

### プロジェクトの作成

```shell
gow new myproject
cd myproject && go mod tidy
```

カスタムテンプレートの利用（ローカルディレクトリまたは任意の git リポジトリ。置換の仕組みは内蔵テンプレートと同一 — テンプレート go.mod の module 名がターゲットのモジュール名に書き換えられます）：

```shell
# ローカルのテンプレートディレクトリ（clone 不要。チーム保有スキャフォールド向け）
gow new myproject --template ./path/to/template-dir

# 任意のテンプレートリポジトリ（-r と同等）
gow new myproject --template https://github.com/your-org/your-template.git
```

### サービスの追加

```shell
# gRPC サービスを追加
gow add service admin -s grpc

# REST サービスを追加
gow add service admin -s rest

# gRPC + REST の両対応
gow add service admin -s rest -s grpc

# ORM を指定（gorm / ent）
gow add service admin -d gorm -s grpc

# サービス構成のプレビューのみ（変更なし）
gow add service admin -s grpc --dry-run
```

### サービスの実行

```shell
# サービスディレクトリ内で直接実行
gow run

# サービス名を指定して実行
gow run admin

# サービス名を省略するとモジュール内の全サービスを実行
gow run
```

### ホットリロード実行（--watch）

```shell
# watch モード: 保存すると自動で再ビルドし、影響を受けたサービスだけを再起動
gow run admin --watch

# 全サービスをまとめて watch（出力にはサービス名のプレフィックスが付く）
gow run --watch

# サービスディレクトリ内での実行も可
cd app/admin/service && gow run -w
```

watch モードの仕様：

- モジュールのルートを再帰的に監視（`.git`、`vendor`、`node_modules`、`bin`、隠しディレクトリ等は除外）。`.go`/`.yaml`/`.yml`/`.json`/`.toml`/`.properties`/`.proto` の変更で再ビルド & 再起動、`*_test.go` と隠しファイルは無視
- **影響を受けたサービスだけ**再ビルド再起動：あるサービスのディレクトリ内の変更はそのサービスのみ再起動、モジュール共有コードの変更は全体再起動
- 連続保存は 500ms のデバウンスで統合。**ビルド失敗時は旧プロセスを維持**し、修正後の次の保存で自動リトライ
- 停止時はまず SIGTERM で優雅に終了（5 秒猶予後に強制終了）；`.proto` の変更は再起動のみトリガーするため、先に `gow api` で再生成が必要

### バージョン確認

```shell
gow version

# リリースビルドでは ldflags で注入（リリースフローに組み込み済み）:
# go build -ldflags "-X main.version=v1.2.3 -X main.commit=abc1234 -X main.date=..."
gow version
# gow version v1.2.3 (commit: abc1234, built: 2026-09-12T08:00:00Z)
```

`go install` でインストールした場合はモジュールバージョンにフォールバックし、ローカルのソースビルドでは `dev` と表示されます。

### 環境チェック

```shell
gow doctor
```

gow と生成パイプラインが依存する外部ツール（go / git / protoc / buf / wire / node / 各 protoc-gen-* プラグイン）が利用可能かを確認し、`go install` のインストール先が PATH 上にあるかもレポートします（protoc がプラグインを見つけられない最も多い原因）。必須ツールが欠けている場合は終了コード非 0 で終了します。

### データベースから CRUD コードを生成

```shell
# 対話式（DSN とサービス名を入力）
gow generate

# データソースの検証・テーブル一覧の解析・計画のプレビュー（ファイルは書き込まない）
# （データベース DSN とインライン DDL テキストの両方に対応）
gow generate --dsn "mysql://user:pass@tcp(localhost:3306)/dbname" --service user --dry-run
# CRUD service の単体テストスキャフォールドも追加生成（fake リポジトリ、DB 不要）
gow generate --dsn "mysql://..." --service user --tests

# ドリフト検査: 一時ディレクトリに再生成してワークスペースと差分比較
# （差分があれば非 0 終了 — CI で「手書き変更された生成ファイル」をブロック）
gow generate --dsn "mysql://..." --service user --check

# フルコマンドライン
gow generate --dsn "mysql://user:pass@tcp(localhost:3306)/dbname" --service user

# ORM とテーブルを指定
gow generate --dsn "mysql://user:pass@tcp(localhost:3306)/dbname" \
  --service user --orm ent --servers grpc --tables users,roles

# proto ファイルのみ生成
gow generate --dsn "postgres://user:pass@localhost:5432/dbname" --service admin --proto-only

# REST サービスを生成（gRPC サービスのプロキシ）
gow generate --dsn "mysql://..." --service user-admin \
  --servers rest --source-module user --skip-orm
```

### フロントエンド CRUD ページ生成（gow frontend）

OpenAPI 3.0 スキーマからフロントエンド管理ページのコードを生成します。Vue 3 + Element Plus、Vue 3 + Vben Admin、React + Ant Design Pro の 3 フレームワークに対応し、出力はデスクトップ版と同一（同じ生成エンジン `pkg/frontendgen`）です：

```shell
# スキーマ内の生成可能なサービス（tag）を一覧表示
gow frontend parse --openapi ./api/openapi.yaml

# 生成されるファイル一覧をプレビュー（書き込みなし）
gow frontend gen --openapi http://localhost:8000/q/openapi.yaml \
  --framework vue-vben --dry-run

# フロントエンドプロジェクトの src ディレクトリへ生成
gow frontend gen --openapi ./api/openapi.yaml \
  --framework vue-element --out ./admin-web/src

# 特定のサービス / ファイルタイプのみ生成
gow frontend gen --openapi ./api/openapi.yaml --framework react \
  --out ./admin-web/src --tags RoleService --types composable,page,drawer
```

### OpenAPI ドキュメント生成（gow openapi）

gnostic の protoc-gen-openapi により、proto 定義（google.api.http アノテーション）から統合済みの OpenAPI 3.0 ドキュメントをワンクリックで生成し、`gow frontend` に供給します：

```shell
# プロジェクトルートで実行（既定は ./api、出力は api/openapi.yaml）
gow openapi

# api ディレクトリと出力先を指定（ディレクトリ指定時は <out>/openapi.yaml に書き込み）
gow openapi api --out app/admin/service/cmd/server/assets

# 依存: buf と protoc-gen-openapi（gow doctor で確認可）
go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
```

### クライアント SDK 生成（gow client）

本リポジトリのクライアントプラグインで proto から TS / Dart の HTTP クライアントを生成し、フロントエンド / モバイルリポジトリへ書き込みます：

```shell
gow client typescript api --out ../admin-web/src/api/generated
gow client dart api --out ../mobile/lib/api
```

### 設定エクスポート（gow config）

app/<サービス>/service/configs 配下の設定ファイルをリモート設定センターへエクスポート。デスクトップ版と同じエンジンを使用します：

```shell
gow config services --path ./backend          # エクスポート可能なサービスを一覧表示
gow config export --type consul --endpoint http://localhost:8500   --project demo --path ./backend             # 全サービスをエクスポート
gow config export --type nacos --endpoint http://nacos:8848   --project demo --group DEFAULT_GROUP --service admin --dry-run
```

### Ent コード生成

```shell
# 全サービスの Ent コードを生成
gow ent

# 指定サービスの Ent コードを生成
gow ent admin

# 明示的なサブコマンド形式（同等）
gow ent generate admin

# スキーマを追加して Ent コードを自動再生成
gow ent add admin Role,Permission
```

### Wire 依存性注入生成

```shell
# 全サービスの Wire を生成
gow wire

# 指定サービスの Wire を生成
gow wire admin
```

### Protobuf / API コード生成

```shell
# 全サービスの Proto & API を生成
gow api
```

### ent schema の逆引き DDL 出力（migrate）

```shell
# ent スキーマを持つ全サービスの DDL を出力（既定の方言は mysql）
gow migrate

# サービスと方言を指定（mysql / postgres / sqlite）
gow migrate admin --dialect postgres

# 単一ディレクトリにまとめて出力（ファイル名は <service>.<dialect>.sql）
gow migrate --dialect sqlite -o ./dist/sql

# データベースのバージョンを指定して方言固有の構文を生成
gow migrate admin --dialect mysql --db-version 5.7
```

`gow migrate` は `app/<サービス>/service/internal/data/ent` の ent スキーマを `CREATE TABLE` スクリプトへ逆変換します（ent の `schema.DDL` によるオフライン生成で、**データベース接続は不要**）。既定では各サービスの `migrations/schema.<方言>.sql` に書き込まれます。不足している ent コード生成は自動で補完（`gow ent` と同様）。非 ent（gorm）サービスは自動スキップ。出力物は Atlas のベースラインマイグレーションやスキーマ状態のレビューにそのまま使えます。

バージョン化マイグレーション（ent の `NamedDiff` ベース。`--url` で実データベースを指定する必要あり）：

```shell
# Atlas 形式のバージョン化マイグレーション（実データベースの現状との差分から増分 SQL を生成）
gow migrate admin --versioned --url "mysql://user:pass@localhost:3306/dbname"

# マイグレーションツールの形式を指定（atlas / golang-migrate / goose / db-mate / flyway / liquibase）
gow migrate admin --versioned --tool goose --name init_schema \
  --url "postgres://user:pass@localhost:5432/dbname"
```

`--versioned` モードは（全量 DDL ではなく）**増分**マイグレーションファイルを生成し、各サービスの `migrations/` ディレクトリに書き込みます。`--name` はマイグレーションの命名（既定 `changes`、`[a-z0-9_-]` のみ保持）。

### マイクロサービスの進化（モジュール抽出）

```shell
# admin サービスから role モジュールを user サービスへ抽出
# 対象サービスが存在しない場合は自動作成、ORM タイプは自動検出
gow extract admin user -o role

# 複数エンティティを抽出
gow extract admin user -o role,permission

# ORM タイプを手動指定
gow extract admin user -o role --orm gorm

# すべてのファイル操作（コピー/変更/削除）をプレビューのみで実行
gow extract admin user -o role --dry-run

# ソースファイルを残す（既定では削除）
gow extract admin user -o role --keep-source

# スクリプト/CI 向けに削除確認をスキップ
gow extract admin user -o role --yes
```

抽出は**既定でソース側のファイルを削除**します。そのため、実行前に完全な計画（コピー・その場変更・削除の一覧）を表示し、削除前には対話確認を求めます（既定は拒否）。`--dry-run` は変更ゼロのプレビュー、`--keep-source` は非破壊で確認スキップ、`--yes` はスクリプト向けの確認スキップです。

## 特性まとめ

- Kratos 標準プロジェクトをワンクリック作成
- マルチプロトコルマイクロサービス（gRPC + REST）をワンクリック追加
- ホットリロード対応のサービスランナー（`gow run --watch`）
- データベース駆動の CRUD コード生成（proto、ORM、service、server、wire、config）
- Ent / GORM モデルの自動生成
- ent schema の逆引き DDL 出力（`gow migrate`、オフライン・接続不要）
- Protobuf & API 定義の自動生成
- Wire 依存性注入の自動生成
- マイクロサービスの漸進的な分割と進化（モジュール抽出）
- Consul / Etcd / Nacos への設定エクスポート
- デスクトップ UI の可視化パネル（Wails）

## コミュニティと貢献

- [コントリビューションガイド](./CONTRIBUTING.md) —— マルチモジュール開発環境、モジュール毎の検証、golden 回帰とコミット規約（中国語）
- [セキュリティポリシー](./SECURITY.md) —— 脆弱性の非公開報告フロー（中国語）

---

<div align="center">

**「其れ疾きこと風の如く」**——『孫子兵法』軍争篇

</div>
