# Pochinka

**Discord, YouTube, games and Telegram with one button.**

[⬇ Download for Windows](https://github.com/LoogeZZZ/pochinka/releases/latest) · Windows 10/11, x64

[Русская версия](README.md) · English

---

## Screenshots

| Main screen | VPN | Settings |
|---|---|---|
| ![Main screen](docs/screenshots/main.png) | ![VPN](docs/screenshots/vpn.png) | ![Settings](docs/screenshots/settings.png) |

---

## Sound familiar?

Using the internet properly in Russia currently requires a whole zoo:

- **zapret** for Discord and YouTube. A folder with twenty `.bat` files: `general (ALT)`, `general (ALT2)`, `general (FAKE TLS AUTO)`... You run them one by one and guess which one works today. When a new version comes out, you download and unpack everything again.
- **tg-ws-proxy** for Telegram. Another program to keep running, and another link to paste into Telegram settings.
- **A VPN client** for everything else: Happ, v2rayN, Hiddify. Subscription, server choice, "system proxy or TUN?".
- **Conflicts.** Turn the VPN on and zapret starts interfering. Forget to turn one off, turn the other on, and nothing loads. Yandex and banks open through a foreign server and start asking for captchas.
- **A UAC prompt on every launch.** Every morning again: open three programs, click three buttons, check that everything started.

Each of these programs is good on its own. Using them together hurts.

## What Pochinka does

It collects all of this into one window with one big button.

- **Unblocking.** Built on [zapret-discord-youtube](https://github.com/Flowseal/zapret-discord-youtube): the app downloads and updates it itself, and strategies switch in one click. After turning on, it checks whether Discord and YouTube open, and suggests switching strategies if needed. There are lists for games: Valorant, Steam, HoYoverse, gacha and others, toggled with switches.
- **VPN.** Paste a subscription link (Remnawave, Marzban, 3x-ui, or just `vless://`, `vmess://`, `trojan://`, `ss://`, `hysteria2://`, `wg://`). You can keep several subscriptions, each remembering its server: search in the list, sort by ping, and an "Auto" mode that picks the fastest server by itself. If a subscription stops responding, Pochinka switches to another one. It warns when traffic is running low or the subscription is about to expire.
- **Kill Switch.** While the VPN is on, no other traffic leaves to the internet: nothing leaks directly if the connection drops. Toggle it on the VPN screen.
- **Telegram.** A built-in proxy, a port of [tg-ws-proxy](https://github.com/Flowseal/tg-ws-proxy). Press "Connect Telegram", Telegram Desktop asks "Enable proxy?", you agree, done. No VPN needed.
- **Hotkeys.** Your own combinations for the main button, unblocking and VPN, configured in the editor (Settings → Hotkeys) and working from anywhere.

## Without the headaches

- **They don't interfere.** Unblocking and VPN are mutually exclusive: turning one on turns the other off.
- **Russian sites go direct.** Yandex, banks, Gosuslugi and VK never go through the VPN, so services don't see a foreign IP. Only blocked content goes through the VPN - or everything except Russian, if you choose so.
- **Remembers what was on.** Close the app or reboot the computer - the same thing turns back on at startup.
- **Watches unblocking.** While it's on, it periodically checks Discord, YouTube and Twitch - and your own sites, if you add them. It tells you if a strategy stops working.
- **Notifies.** Windows notifications about connections, disconnections, errors and updates. Can be disabled in settings.
- **Backup.** Settings, subscriptions and lists are saved to one file and restored from it - in settings.
- **A tray with everything you need.** Server and strategy names in the tooltip, switching servers and strategies right from the menu.
- **Autostart to the tray**, if you want. Enabled in settings.
- **UAC only once**, at installation. After that the app starts without a prompt.
- **Warns about a foreign VPN.** If another VPN in TUN mode is running in parallel (Happ, v2rayN), Pochinka tells you instead of silently not working.

## Getting started

1. Download `Pochinka-x.y.z.exe` from the [releases page](https://github.com/LoogeZZZ/pochinka/releases/latest).
2. Run it and confirm the administrator prompt, once.
   If SmartScreen appears, click "More info" → "Run anyway": the exe is not signed.
3. Press the big button.

VPN is optional: arrow next to VPN → paste a subscription link.

## FAQ

**Why does it need administrator rights?**
Without them the WinDivert driver behind zapret and TUN mode can't work. The app asks for rights once, when installing to `C:\Program Files\Pochinka`.

**Antivirus complains about zapret.**
WinDivert is often flagged as suspicious. Add `C:\ProgramData\Pochinka\zapret` to Defender exclusions.

**Discord or YouTube still don't open.**
Gear → "Unblocking" → choose another strategy. It applies immediately; the check shows the result.

**I turned on Kill Switch and some programs lost internet.**
That's the point: while the VPN is on, only the VPN reaches the internet. In "System proxy" mode, programs that don't support proxies won't work - switch to "TUN - all apps" or turn Kill Switch off.

**Notifications don't arrive.**
Check Settings → "Show notifications" and Windows settings: "System → Notifications → Pochinka". After enabling notifications for the first time, Pochinka may not appear in that list immediately.

**Where is the log?**
`C:\ProgramData\Pochinka\logs\pochinka.log` or Settings → Log. Subscription links and keys are stripped from the log, so it's safe to share.

## Building from source

You need [Go](https://go.dev/dl/) 1.27+ and [Wails](https://wails.io/) v2.16.

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
wails build -skipbindings -trimpath -ldflags "-s -w"
```

The exe appears in `build/bin/`. Tests run with `go test ./...`.

## Community

- [GitHub Discussions](https://github.com/LoogeZZZ/pochinka/discussions) for questions and feedback
- [Issues](https://github.com/LoogeZZZ/pochinka/issues) for bugs and feature requests

## Thanks

- [Flowseal](https://github.com/Flowseal) for [zapret-discord-youtube](https://github.com/Flowseal/zapret-discord-youtube) and [tg-ws-proxy](https://github.com/Flowseal/tg-ws-proxy)
- [bol-van](https://github.com/bol-van) for [zapret](https://github.com/bol-van/zapret)
- [XTLS](https://github.com/XTLS) for [Xray-core](https://github.com/XTLS/Xray-core)
- [runetfreedom](https://github.com/runetfreedom) for the blocked-domain and address databases

## License

[MIT](LICENSE). Third-party components have their own licenses, listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
