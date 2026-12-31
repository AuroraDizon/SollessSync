# Gravity

Keeps [Neptune](https://github.com/AuroraDizon/Neptune) and [Tempest](https://github.com/AuroraDizon/Tempest) the same on all your devices, through a computer at home that stays on. Made by Nox Requiem.

It keeps locked data that it can't read. The key is eight secret words that only your devices know.

Get it from the [newest release](https://github.com/AuroraDizon/SollessSync/releases/latest).

**On Windows:** open `Gravity.exe`. It shows its address and a server code.

**On Linux:** unpack the `.tar.gz`. In its folder, `sudo ./solless-sync install` starts it now and after every restart. `sudo solless-sync code` shows the address and code again. It listens on port 47931.

On your first device, choose sync in Neptune or Tempest and type the address and the code. You then get eight words to write down. Every other device needs only the words: it finds the server by itself on your home network, or you can type the address.

Neptune and Tempest for Windows also have this built in, as "Use this PC to sync my devices". You only need this program for a computer that has neither, such as a Linux home server.

## Writing together

In Neptune, two people can write in the same novel at once: one of them makes an invitation, a message to paste. The other one needs no server, code or secret words, only a way to reach yours: your home network, or a private network such as Tailscale. The invitation opens what the two share, and nothing else.

## Backups

It keeps backups by itself: every hour that something changed, for a day; one a day for a month; one a month after that. They start out beside the rest, on the same disk. To put them on another disk (Linux): `sudo solless-sync backup /srv/backup`.

`sudo solless-sync status` shows the last one. `sudo solless-sync restore` lists the moments you can go back to. Going back brings every novel and notebook back on every device, leaves what was made since, and first makes a backup of things as they are.

## A library of PDFs

`sudo solless-sync library /srv/pdfs` shows the PDFs and pictures in that folder in Neptune, to read beside your writing, and in Tempest. What's there is only read, never changed. Tempest can add new files, which go into a folder of their own, "Added from my devices". The first set of secret words that opens the library owns it; other people who sync through the same server don't see it. Unlike your novels and notebooks, these files aren't locked on the server. They are locked on the way to your devices.

On Windows, or when you run it yourself: `solless-sync -library FOLDER -backup FOLDER`.

To build it yourself, see [BUILDING.md](BUILDING.md). The word list's license is in [js/words-LICENSE.txt](js/words-LICENSE.txt).

## License

[MIT](LICENSE). Its older name was Solless Sync, which the repository and the Linux command still use.
