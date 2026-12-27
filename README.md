# CraBot

[![Support Me Badge](https://img.shields.io/badge/Support_Me-blue?logo=kofi)](https://ko-fi.com/arkhamcookie)
[![Go Reference](https://pkg.go.dev/badge/github.com/arkhamcookie/crabot/.svg)](https://pkg.go.dev/github.com/arkhamcookie/crabot/)

Whether you need a basic Discord bot in a *pinch* or want to spice up your server with style, CraBot is the bot for you.

## Features/Libraries

### Util

- `/timer minutes:5` shows a countdown and mentions you in the same channel after five minutes.
  You can set one timer per channel for 1–1440 minutes. Restarting CraBot cancels pending timers.
- [lastupload](/lib/lastupload/)
  — Get info about a YouTuber's last upload
- [timestamp](/lib/timestamp/)
  — Generate timestamps for Discord
  - [unixtime](/lib/timestamp/unixtime/)
    — Get unix time from given time variables

### Fun

- [crabtalk](/lib/crabtalk/)
  — Communicate in crab!
- [dice](/lib/dice/)
  — For most of your dice rolling needs
  - [roll](/lib/dice/roll/)
    — For the rest of your dice rolling needs
