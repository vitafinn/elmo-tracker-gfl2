# Elmo Tracker — GFL2: Exilium Pull Tracker

Elmo Tracker is a Windows pull tracker for **Girls’ Frontline 2: Exilium (GFL2 / GF2)**. Import your procurement history to track banner pity, see how many pulls your dolls and weapons cost, and browse Outfit rewards by season.

**[Download for Windows x64](https://github.com/vitafinn/elmo-tracker-gfl2/releases/latest)** · [All releases](https://github.com/vitafinn/elmo-tracker-gfl2/releases) · [简体中文](docs/README.zh-CN.md) · [Report a bug](https://github.com/vitafinn/elmo-tracker-gfl2/issues)

Under **Assets**, choose the Windows ZIP named `ElmoTracker-<version>-windows-x64.zip`.

![Demo dashboard showing total pulls, current pity, rarity breakdown, and pull history](docs/images/overview.png)

<details>
<summary>More screenshots (demo data)</summary>

![Copy cost breakdown showing pulls spent on doll copies and signature weapon copies](docs/images/copy-costs.png)

*Pulls spent on a doll and its signature weapon, including recorded losses.*

![Milestone chart showing a recorded V6R1 cost of 582 pulls against a reference median of 613](docs/images/luck-comparison.png)

*Compare a doll and weapon milestone with the reference chart.*

![Outfit season summary and access records with the main outfit unlocked on access eight](docs/images/outfit-history.png)

*Procured Outfit rewards by season.*

![Review account screen showing example account IDs and a confirmation checkbox](docs/images/import-records.png)

*Account review before import, using synthetic IDs.*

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

- **Review a 5★ after importing.** On Standard, choose the doll or weapon you were aiming for. Elmo uses the surrounding pulls to work out whether you won the 50/50, missed or used a guarantee. If the result is uncertain and you know you won by chance, choose **Save as a 50/50 win** for that pull. On Custom and Reunion, choose the result you remember. If you’re unsure, leave it unknown. Your review only affects Elmo’s history and statistics. It leaves your pity and the game unchanged.
- **Choose how to browse.** Next to **Filters**, choose **Cards** for pull details, **List** to compare results in columns, or **Grid** to scan rewards and pull counts. New installations start in Cards. Changing layout keeps your filters and page.
- **Browse by portrait.** Doll portraits and weapon icons are built in and work offline. In **Grid**, use the size button to resize pictures or hide names. Rewards without a picture still show a name or item ID. Try **Comfortable** or **Compact** spacing in **Settings → Appearance**.
- **Compare your 5★ pulls.** A longer timing bar means it took more pulls to reach that 5★. Expand **5★ pull distribution** to see how often you got a 5★ in each ten-pull range across the category’s saved history. The chart skips unreliable counts.
- **Open a pull.** Select a reward to see the copy you opened, its date and the pulls it took. When a loss is linked, you can see how it contributes to the total. **Review** lets you correct an eligible result. Use **Jump to history** and **Back to overview** to move around without losing your place.
- **Review an import.** Check the new 5★ names and 4★ counts, then use **View new pulls** to browse that import. Closing the result clears the temporary list.
- **Find a pull.** Open a banner or filter your history by date, rarity and outcome. Search across pools in the selected account and export every matching page to CSV. The 5★ timeline shows recorded pull counts for the current pool. Filters leave current pity unchanged.
- **Manage your accounts.** In **Settings → Data**, check the database location, edit nicknames or export a private JSON backup. A single-account restore replaces the matching UID and server or adds it. A full restore replaces all local accounts and history after confirmation. See [backups and transfers](docs/GUIDE.md#backups-and-transfers).
- **Compare Custom and Reunion banners.** In any of the four categories, open **Choose a banner** above the search box to compare periods. Pick a row to see its pulls. **All banners** brings back the whole category and keeps your search. Each period has its own pity counter that expires when the banner ends.
- **Doll and signature weapon costs.** Open **View copies & pull costs** for pulls spent per copy, including preceding losses and combined costs such as V6R1 and V6R6 where the records support them.
- **Pull timing and luck.** See whether a five-star arrived early or late. Compare the recorded cost of a milestone such as V6R1 with an approximate reference chart.
- **Mystery Box.** See recorded pulls since your last Peritya, expand copy dates and gaps, or open **Drops by reward** to see the saved pulls and estimated resources for a date range.
- **Outfit rewards.** Search across seasons by reward, season or doll name. Filter by category or jump to the pull that unlocked the main outfit.

## Maintenance and credits

Elmo Tracker is an independently maintained fork of [ElmoBeacon](https://github.com/MatchaCabin/ElmoBeacon), focused on reliable imports, readable statistics, and game compatibility. The interface supports English, Japanese, Korean, Simplified Chinese and Traditional Chinese.

Original code and copyright notices are retained under [GPL v3](LICENSE). Release downloads include corresponding source. Chart by 一棵平衡树. English translation by DiggusDBickus. Doll portraits and weapon icons are adapted from the MccWiki [doll gallery](https://gf2.mcc.wiki/doll) and [weapon gallery](https://gf2.mcc.wiki/weapon). Game names and artwork belong to their respective owners and are excluded from the code license.

[Build instructions](docs/GUIDE.md#develop-and-build) · [Security](SECURITY.md)
