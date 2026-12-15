# Elmo Tracker 0.3.1

Download **ElmoTracker-0.3.1-windows-x64.zip** under Assets and compare its SHA-256 with `SHA256SUMS.txt`. To update, close the tracker, back up `ElmoBeacon.db`, and replace `ElmoTracker.exe` in the same folder. You can also export a private JSON backup from **Settings → Data**. Keep a copy of the old database if you might return to an earlier version.

## What’s new

- **Keep your place in history.** Browsing stays steady when banner schedules roll over. List, Cards and Grid each remember a page size of 25, 50, 100 or 200. Jump to a page or use **Load more** to keep reading. Saving a review keeps your current page and any pages opened with **Load more** while they still match your filters.
- **Show or hide unused pools from the sidebar.** The button shows how many pools are hidden and shares your Appearance setting. If hiding pools removes the current selection, the tracker returns to the most recent pool still visible on that account.
- **Choose when Review appears.** The shortcut defaults to **Unresolved pulls only**. Under **Settings → Appearance → Review buttons**, you can always show it on eligible pulls or hide it. Open an eligible pull’s details to edit it even when the shortcut is hidden.
- **See Standard 50/50 results by selected target.** In **Detailed**, expand **By selected target** to see wins, misses and guarantees for each doll or weapon you chose. Only known chance wins and losses count toward the 50/50 rate.
- **Read banner history at a glance.** Beginner and Exclusive Procurement have separate histories, each capped at 50 pulls with a first 5★ guaranteed by then. History labels identify the original international Tololo β, Daiyan α and Mosin-Nagant β rotations. Their matching Military Upgrade banners show the same letters after the localized reward names. Later reruns keep their usual labels.
- **Explore the examples.** The screenshot galleries use simulated pulls. [English gallery](https://github.com/vitafinn/elmo-tracker-gfl2/blob/v0.3.1/README.md) · [简体中文示例](https://github.com/vitafinn/elmo-tracker-gfl2/blob/v0.3.1/docs/README.zh-CN.md)

## Before you use it

The app is unsigned and runs on Windows x64. Importing from the Windows game client temporarily uses a local HTTPS proxy and requests certificate trust for your Windows user. Keep backups and account details private. Read the [capture, privacy, and troubleshooting guide](https://github.com/vitafinn/elmo-tracker-gfl2/blob/v0.3.1/docs/GUIDE.md#capture-privacy-and-troubleshooting) before connecting. Live imports have not been verified across all Darkwinter and Haoplay regions.

GitHub provides the corresponding GPL v3 source. Artwork adapted from [Dandegate](https://dandegate.net/) and [MccWiki](https://gf2.mcc.wiki/) belongs to its respective owners and is excluded from the code license.
