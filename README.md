# Solless Sync

Keeps [Neptune](https://github.com/AuroraDizon/Neptune) and [Tempest](https://github.com/AuroraDizon/Tempest) the same on all your devices, through a computer at home that stays on. Made by Solless.

It keeps locked data that it can't read. The key is eight secret words that only your devices know.

**On Windows:** open the program. It shows its address and a server code.

**On Linux:** `sudo ./solless-sync install` starts it now and after every restart. `sudo solless-sync code` shows the address and code again. It listens on port 47931.

On your first device, choose sync in Neptune or Tempest and type the address and the code. You then get eight words to write down. Every other device needs only the words: it finds the server by itself on your home network, or you can type the address.

Neptune and Tempest for Windows also have this built in, as "Use this PC to sync my devices". You only need this program for a computer that has neither, such as a Linux home server.

To build it yourself, see [BUILDING.md](BUILDING.md). The word list's license is in [js/words-LICENSE.txt](js/words-LICENSE.txt).
