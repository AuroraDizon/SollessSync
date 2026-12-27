# Building Solless Sync

It needs only Go:

    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o solless-sync .
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o solless-sync.exe .

Use `GOARCH=arm64` for a Raspberry Pi and similar computers. The version is `Version` in `synchome/home.go`; raise it with every change to that folder.

`synchome/` is the server itself. Neptune and Tempest carry copies of it for "Use this PC to sync my devices", so change it here and copy it to both. `java/Find.java` is how an Android app finds the server.

`js/` is shared with Neptune and Tempest, which keep their own copies: `sync.js` and `words.js` do the locking and the calls, and `notebooks.js`, `paper.js` and `draw.js` show Tempest notebooks in another app. `library.js` shows the server's library of PDFs.

Tests: `go test ./...`, and with Node.js: `go build -o solless-sync .`, then `node js/test.js ./solless-sync` and `node js/testlibrary.js ./solless-sync`
