# Elmo Tracker — GFL2: Exilium Pull Tracker

Elmo Tracker is a Windows pull tracker for **Girls’ Frontline 2: Exilium (GFL2 / GF2)**. Import your procurement history to track banner pity, see how many pulls your dolls and weapons cost, and browse Outfit rewards by season.

**[Download for Windows x64](https://github.com/vitafinn/elmo-tracker-gfl2/releases/latest)** · [All releases](https://github.com/vitafinn/elmo-tracker-gfl2/releases) · [简体中文](docs/README.zh-CN.md) · [Report a bug](https://github.com/vitafinn/elmo-tracker-gfl2/issues)

Under **Assets**, choose the Windows ZIP named `ElmoTracker-<version>-windows-x64.zip`.

![Targeted Procurement showing current pity and the five most recent 5★ rewards](docs/images/overview.png)

*All examples use a fictional account and simulated pulls. Expand a section to see the screenshots.*

<details>
<summary>Browse the same five pulls three ways</summary>

Cards show the reward, date and pulls to each 5★ together.

![Cards show the reward, date and pulls to each 5★ together](docs/images/history-cards.png)

List lines up dates, results and pull counts for comparison.

![List lines up dates, results and pull counts for comparison](docs/images/history-list.png)

Grid puts the pull count on each portrait. Resize portraits or hide names from the control beside Grid.

![Grid puts the pull count on each portrait](docs/images/history-grid.png)

Jump to a page or change how many records you see at once.

![Jump to a page or change how many records you see at once](docs/images/history-pages.png)

</details>

<details>
<summary>See why one copy cost 123 pulls</summary>

Qiongjiu arrived after 64 pulls. The next 59 brought Makiatto, so this copy cost 123 pulls.

![Qiongjiu arrived after 64 pulls](docs/images/copy-costs.png)

The first Makiatto took 67 pulls. The second cost 123, bringing the total to 190. The chart shows where that total falls for two copies.

![Compare the cost of a milestone with the reference chart](docs/images/luck-comparison.png)

The distribution counts each 5★ separately. The two pulls above fall into the 61–70 and 51–60 groups.

![The distribution counts each 5★ separately](docs/images/pull-distribution.png)

</details>

<details>
<summary>Check Standard results and compare banners</summary>

In **Detailed**, expand **By selected target**. Here, two wins and two misses give a 50% win rate. The other five results stay out of the calculation.

![In Detailed, expand By selected target to see which choices led to wins, misses or guarantees](docs/images/standard.png)

Choose the target you had selected for that 5★. If you’re unsure, leave it unknown.

![Choose the target you had selected for that 5★](docs/images/review.png)

Tololo arrived on pull 18, using the first guarantee. After a change of target, Qiongjiu arrived 23 pulls later. Both count toward the same 50-pull limit.

![An early 5★ satisfies the first guarantee](docs/images/exclusive.png)

Compare Custom or Reunion periods, then pick one to see its pulls.

![Compare Custom or Reunion periods, then pick one to see its pulls](docs/images/custom-periods.png)

</details>

<details>
<summary>Browse Mystery Box and Outfit rewards</summary>

Check when you got each copy of Peritya and how many pulls separated them.

![Check when you got each copy of Peritya and how many pulls separated them](docs/images/mystery-box.png)

The two gaps between Peritya copies were 151 and 225 pulls. Compare the last 100 or 500 pulls with your full history.

![Mystery Box drop rates, pulls between Peritya copies and monthly history](docs/images/mystery-box-stats.png)

Open a season to see the featured outfit and the rewards you collected along the way.

![Open a season to see the featured outfit and the rewards you collected along the way](docs/images/outfit-history.png)

</details>

<details>
<summary>Adjust the appearance and see where imports start</summary>

Preview the palette, spacing and portrait options before applying them.

![Preview the palette, spacing and portrait options before applying them](docs/images/appearance.png)

Start an import with your in-game UID. The field is empty in this demo.

![Start an import with your in-game UID](docs/images/import-records.png)

</details>

## Quick start

1. Extract the ZIP to a writable folder and run `ElmoTracker.exe`. Microsoft Defender SmartScreen may show a warning because the app is unsigned. To verify the download, compare the ZIP’s SHA-256 with `SHA256SUMS.txt` from the same release.
2. Open the **Windows game client** and sign in. Elmo Tracker requires **Windows x64**. It includes import paths for Darkwinter and Haoplay (Global, Asia, Japan, and Korea). Live testing across regions is still incomplete. The China client is unsupported.

If WebView2 is missing, the app offers to download and run Microsoft’s installer. This requires an internet connection. [Manual WebView2 download](https://developer.microsoft.com/en-us/microsoft-edge/webview2/)

### Import records

1. In Elmo Tracker, select **Update pull history**, choose **My game UID**, and enter the numeric UID from your game profile.
2. Select **Connect to game history**. If setup appears, read it before selecting **Continue to Windows**. Capture temporarily uses a local HTTPS proxy and asks you to trust a local root certificate for your Windows user. Compare the certificate name and fingerprint shown in the app with the name and thumbprint in the Windows prompt, ignoring spaces in the fingerprint. Select **Yes** only if both match and you want to allow capture. Otherwise, select **No**.
3. In the game, open an active banner → **Details** → **Access Record** in the side tab. If it’s already open, close and reopen it. No pull or purchase is needed.
4. Return to Elmo Tracker. **Review account** opens automatically when the connection is ready. Verify the UID and region and tick **I’ve checked the UID and region.** Then select **Confirm and import**. When the import finishes, select **View statistics**.

Darkwinter players can optionally choose **Darkwinter webshop sign-in (Darkwinter only)**. Sign in to the same account in the webshop and the game. Wait for **Webshop UID captured** before opening Access Record. Elmo Tracker receives the UID and history separately, so you’ll need to check that they match.

For later imports, select **Update pull history** again. After a successful import, you can reuse the connection for the same UID and region until five minutes after capture. Reconnect after expiry or an app restart. Your history stays available offline. Elmo ignores legacy connection files and uses game logs only to find local data tables.

- **Account mismatch** means the live connection differs from the selected account. Connect the selected UID again or switch to the other account if it already has saved history. Verify both UID and region before importing.
- **No new records found** means the check completed and there were no records to add. Your saved history is still available.

**Certificate and privacy.** By default, the app removes certificate trust after a successful import. If you cancel or the import fails, use **Remove certificate trust** under **Capture settings**. If account review opens first, select **Reconnect game history** to reach those settings. For proxy recovery and what to keep private when reporting an issue, see the [capture, privacy, and troubleshooting guide](docs/GUIDE.md#capture-privacy-and-troubleshooting).

**Updating.** Close Elmo Tracker, back up `ElmoBeacon.db`, then replace `ElmoTracker.exe` in your existing app folder.

## Explore your history

**Find a pull.** Open a banner or search across pools in the selected account. Filter by date, rarity or outcome. CSV export includes all matching pages. Your current pity stays the same when you filter the list.

**Pick a layout.** Cards is the default. List, Cards and Grid each remember a page size of 25, 50, 100 or 200. Use the controls above or below long histories to jump to a page, or choose **Load more** to keep reading below the current results. Portraits work offline. If an image is missing, the name or item ID stays visible.

**Review a 5★.** On Standard, record the doll or weapon you selected. Elmo uses the surrounding results to distinguish wins, misses and guarantees. Only confirmed chance results count toward the 50/50 rate. On Custom and Reunion, choose the outcome you remember. You can leave any uncertain result unknown. These edits stay in Elmo.

**Choose when to show Review.** Under **Settings → Appearance → Review buttons**, choose **Always show**, **Unresolved pulls only** (the default) or **Hide**. You can still review eligible pulls from their details.

**Check your progress.** Beginner and Exclusive have separate 50-pull limits. Each guarantees a first 5★ by pull 50. Exclusive gives the selected doll whenever you get a 5★. Custom and Reunion counters expire separately at the end of each period. Historical labels such as Tololo β identify the original banner and leave pity unchanged.

**Keep a backup.** In **Settings → Data**, export a private JSON backup before moving computers or restoring history. A single-account restore replaces the matching UID and server or adds it. A full restore replaces all accounts and history after confirmation.

[Detailed guide](docs/GUIDE.md#banner-targets-and-history) · [Backups and transfers](docs/GUIDE.md#backups-and-transfers)

## Maintenance and credits

Elmo Tracker is an independently maintained fork of [ElmoBeacon](https://github.com/MatchaCabin/ElmoBeacon), focused on reliable imports, readable statistics, and game compatibility. The interface supports English, Japanese, Korean, Simplified Chinese and Traditional Chinese.

Original code and copyright notices are retained under [GPL v3](LICENSE). Release downloads include corresponding source. Chart by 一棵平衡树. English translation by DiggusDBickus. Doll portraits and weapon icons are adapted from [Dandegate](https://dandegate.net/) and [MccWiki](https://gf2.mcc.wiki/). Game names and artwork belong to their respective owners and are excluded from the code license.

[Build instructions](docs/GUIDE.md#develop-and-build) · [Security](SECURITY.md)
