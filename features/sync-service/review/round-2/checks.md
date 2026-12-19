# Round 2 checks (HEAD c942bd6)

| Command | Exit | Notes |
|---|---|---|
| make lint | 0 | |
| make test | 0 | unit -race incl. new TestPairRequestSizeCap (plain + gzip, mutation-checked: fails without either cap) and TestHelpListsEveryCommand; acceptance (31 ACs) |
| make check | 0 | proto doc change regenerated (connect.go, openapi) |
