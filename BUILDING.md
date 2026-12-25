# Building Solless Sync

It needs only Go:

    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o solless-sync .
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o solless-sync.exe .

Use `GOARCH=arm64` for a Raspberry Pi and similar computers. The version is in `main.go`.

`js/` is shared with Neptune and Tempest, which keep their own copies: `sync.js` and `words.js` do the locking and the calls, and `notebooks.js`, `paper.js` and `draw.js` show Tempest notebooks in another app.

Test: `go build -o solless-sync . && node js/test.js ./solless-sync` (needs Node.js)
