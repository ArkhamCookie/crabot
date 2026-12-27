# CraBot

[![Support Me Badge](https://img.shields.io/badge/Support_Me-blue?logo=kofi)](https://ko-fi.com/arkhamcookie)
[![Go Reference](https://pkg.go.dev/badge/github.com/arkhamcookie/crabot/.svg)](https://pkg.go.dev/github.com/arkhamcookie/crabot/)

Whether you need a basic Discord bot in a *pinch* or want to spice up your server with style, CraBot is the bot for you.

## Logging

Log messages start with a severity label such as `[WARNING]: Unsupported dice type`
after the timestamp. Use `-log-level` to set the minimum severity to `INFO`
(the default), `WARNING`, or `ERROR`. For example, run
`go run . -log-level WARNING` to show warnings and errors.

## Features/Libraries

### Util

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
