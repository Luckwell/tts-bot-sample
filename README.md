# TTS Bot Sample

Discordのテキストチャンネルの発言をOpen JTalkで音声合成し、ボイスチャンネルで読み上げるBotです。

## 必要な環境

- Go 1.27.3 以降
- cgoが利用できるC/C++コンパイラ
- Opusの開発ライブラリと `pkg-config`
  - Debian / Ubuntuの場合: `build-essential`、`libopus-dev`、`pkg-config`
- Open JTalk、HTS Engine APIのライブラリ
- Open JTalkの辞書とHTS音声データ
- DiscordアプリケーションとBot

## 音声エンジンの準備

このリポジトリには、Open JTalk、HTS Engine API、辞書、音声データは含まれていません。[Open JTalk](https://open-jtalk.sourceforge.net/)から取得してきてください。

`jtalk/jtalk.go` のcgo設定では、リポジトリ直下に次のディレクトリがあることを想定しています。

- `open_jtalk-1.11/`
- `hts_engine_API-1.10/`

それぞれのヘッダファイルとライブラリを、cgo設定で指定された場所から参照できるようにしてください。これらの取得・ビルド方法は本リポジトリでは管理していません。

実行時には、Open JTalkの辞書ディレクトリと `.htsvoice` ファイルも必要です。テストでは以下のパスを使用します。

- `open_jtalk_dic_utf_8-1.11/`
- `hts_voice_nitech_jp_atr503_m001-1.05/nitech_jp_atr503_m001.htsvoice`

## Discordの設定

1. Discord Developer PortalでアプリケーションとBotを作成します。
2. Botをサーバーに招待します。招待URLには `bot` と `applications.commands` のスコープを指定してください。
3. Botに、対象チャンネルの閲覧、ボイスチャンネルへの接続・発言に必要な権限を付与します。
4. Developer PortalのBot設定で **Message Content Intent** を有効にします。



## 環境変数

リポジトリのルートに `.env` ファイルを作成します。

```dotenv
DISCORD_TOKEN=Discord Botのトークン
JTALK_DICT=/path/to/open_jtalk_dic_utf_8-1.11
JTALK_VOICE=/path/to/nitech_jp_atr503_m001.htsvoice
```


## スラッシュコマンドの登録
利用できるコマンドは `/join`、`/leave`、`/credit` です。

コマンドの登録処理は `main.go` 内でコメントアウトされています。初回起動時は `ApplicationCommandBulkOverwrite` の処理を有効にしてBotを起動し、コマンドが登録されたらコメントアウトに戻してください
