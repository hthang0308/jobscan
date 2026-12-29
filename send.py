#!/usr/bin/env python3
"""Read a digest on stdin and send it to the owner's Telegram Saved Messages,
reusing the existing Telethon user session (no bot needed). Telegram caps a
message at 4096 chars, so long digests are chunked."""
import os, sys, json, asyncio
from telethon import TelegramClient

G = os.path.expanduser("~/.local/share/claude-giao/tg")
cfg = json.load(open(os.path.join(G, "config.json")))
text = sys.stdin.read().strip()


async def main():
    if not text:
        return
    async with TelegramClient(os.path.join(G, "session"), cfg["api_id"], cfg["api_hash"]) as c:
        for i in range(0, len(text), 4000):
            await c.send_message("me", text[i:i + 4000], link_preview=False)


asyncio.run(main())
