# Building Gravity

It needs only Go:

    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o solless-sync .
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o solless-sync.exe .

Use `GOARCH=arm64` for a Raspberry Pi and similar computers. The version is `Version` in `synchome/home.go`; raise it with every change to that folder.

`synchome/` is the server itself. Neptune and Tempest carry copies of it for "Use this PC to sync my devices", so change it here and copy it to both. `java/Find.java` is how an Android app finds the server.

`js/` is shared with Neptune and Tempest, which keep their own copies: `sync.js` and `words.js` do the locking and the calls, and `notebooks.js`, `paper.js` and `draw.js` show Tempest notebooks in another app. `library.js` shows the server's library of PDFs. `friends.js` shares things for a friend to read; `invite.js` is the one message that lets two people write together in a share, and says at its top how an app uses it.

`synchome/apps.go` keeps the newest Tempest and Neptune on the server, `synchome/fresh.go` and `js/update.js` are the apps' side. `tools/publish` signs a new version and brings it to a server; the server and the apps only take what the update key signed. A fork puts its own public key in `apps.go`.

`node js/testupdate.js` (see its top) tries a real update of the Windows apps.

Tests: `go test ./...`, and with Node.js: `go build -o solless-sync .`, then `node js/test.js ./solless-sync`, `node js/testfriends.js ./solless-sync` and `node js/testlibrary.js ./solless-sync`
