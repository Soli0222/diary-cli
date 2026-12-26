# diary-cli

Misskey のノートを AI で要約し、日記の下書きを生成する Go CLI。使い方と設定は [README.md](README.md) を参照。

- エントリポイントは `cmd/diary-cli`、コマンド定義は `internal/cli`。出力と stdout/stderr の使い分けは README の契約を維持する。
- ルートから、`go.mod` が指定する Go と golangci-lint v2.16.0 で `go mod tidy -diff`、`golangci-lint run`、`go test -race ./...`、`make build` を実行する。
- 認証なしのローカル QA は `make test` と、ビルド後の `./diary-cli --help`、`./diary-cli version`。ヘルプとバージョンの表示を確認する。実際の Misskey、AI、Discord や Git push は使わない。
- Lefthook は任意。導入済みなら `lefthook install` で Go ファイルの pre-commit lint を有効にできる。
