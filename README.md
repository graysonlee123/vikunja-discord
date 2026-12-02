# vikunja-discord

Relays [Vikunja](https://vikunja.io) webhooks to a Discord webhook.

Vikunja posts its own JSON (`{event_name, time, data}`), which Discord rejects
(`Cannot send an empty message`). This service converts it into Discord embeds.

- `task.overdue`, `task.reminder.fired`: one embed with task title, link, project, due date
- `tasks.overdue`: one embed listing all overdue tasks
- other `task.*` events: generic task embed
- anything else: plain text with the event name

Non-2xx from Discord is returned as `502`, so Vikunja retries.

## Configuration

| Env var                  | Required | Description                                      |
| ------------------------ | -------- | ------------------------------------------------ |
| `DISCORD_WEBHOOK_URL`    | yes      | Discord webhook URL                              |
| `VIKUNJA_URL`            | no       | Vikunja frontend base URL, for task links        |
| `VIKUNJA_WEBHOOK_SECRET` | no       | Verify `X-Vikunja-Signature` (HMAC-SHA256)       |
| `LISTEN_ADDR`            | no       | Default `127.0.0.1:8090`                         |

## NixOS

```nix
# flake.nix
inputs.vikunja-discord = {
  url = "github:graysonlee123/vikunja-discord";
  inputs.nixpkgs.follows = "nixpkgs";
};

# configuration
imports = [inputs.vikunja-discord.nixosModules.default];

services.vikunja-discord = {
  enable = true;
  vikunjaUrl = "https://vikunja.example.com";
  environmentFile = "/run/secrets/vikunja-discord.env";
};

# Vikunja blocks webhooks to private/loopback IPs by default.
services.vikunja.settings.outgoingrequests.allownonroutableips = true;
```

Then in Vikunja, create a webhook targeting `http://127.0.0.1:8090/`.

## Development

```sh
nix develop
go test ./...
```
