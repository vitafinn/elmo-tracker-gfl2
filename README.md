# Elmo Tracker — GFL2: Exilium Pull Tracker

A Windows gacha pull tracker for **Girls’ Frontline 2: Exilium (GFL2 / GF2)**. Import your procurement history, then view banner pity, doll and weapon copy costs, and outfit records.

**[Download for Windows x64](https://github.com/vitafinn/elmo-tracker-gfl2/releases/latest)** · [All releases](https://github.com/vitafinn/elmo-tracker-gfl2/releases) · [中文说明](docs/README.zh-CN.md) · [Report a bug](https://github.com/vitafinn/elmo-tracker-gfl2/issues)

Under **Assets**, choose `ElmoTracker-<version>-windows-x64.zip`.

![Elmo Tracker dashboard showing total pulls, current pity, rarity breakdown, and individual pull results](docs/images/overview.png)

<details>
<summary>See copy costs, luck charts, and the import screen</summary>

![Copy costs, including preceding losses](docs/images/copy-costs.png)

![Estimated luck compared with the reference chart](docs/images/luck-comparison.png)

![Built-in capture and import](docs/images/import-records.png)

</details>

## Install

Requires **Windows x64** and the **Windows game client**. Elmo Tracker includes the capture tool.

1. Extract the Windows ZIP to a folder you can write to.
2. Run `ElmoTracker.exe` and follow [Import records](#import-records) to connect to the game's Access Record.

**Updating:** close it, back up `ElmoBeacon.db`, then put the new EXE in the same app folder. Your records and settings stay in place.

If WebView2 is missing, the app offers to download and run Microsoft's installer. It needs an internet connection. [Manual download](https://developer.microsoft.com/en-us/microsoft-edge/webview2/) is only a fallback.

The executable is unsigned. Darkwinter and Haoplay (Global, Asia, Japan, Korea) import paths are included; regional testing is not complete. China-client imports are not supported.

## Import records

1. Open the game and sign in.
2. In Elmo Tracker, select **Update pull history**, then choose **My game UID**. Enter the UID from your game profile.
3. Select **Connect to game history**. If setup appears, read the short explanation and select **Continue to Windows**. Check that the Windows prompt names the certificate shown in the app, then select **Yes** to allow capture or **No** to cancel.
4. In the game, open a running banner → **Details → Access Record** side tab. If Access Record is already open, close and reopen it. No pull or purchase is needed.
5. Return to Elmo Tracker. **Review account** opens automatically when the connection is ready. Check the UID and region, tick the confirmation box, and select **Confirm and import**. When the import finishes, select **View statistics**.

Darkwinter users can also choose **Darkwinter webshop sign-in**. Follow the app’s steps and wait for **Webshop UID captured** before opening Access Record. Use the same account in the webshop and game; the app cannot verify that they match.

For later updates, select **Update pull history** again. Review the account for the saved connection, or follow setup when you need to reconnect. Keep using the same UID and identification method.

## Certificate and saved data

Capture temporarily uses a local HTTPS proxy and a trusted root certificate. Root trust is a real security permission; read the setup explanation before accepting it. **Remove certificate trust after a successful import** is on by default. You can also remove trust under **Capture settings** in **Update pull history**. If account review opens first, select **Reconnect game history** to reach those settings. A valid saved connection can still sync without reinstalling it.

Keep your app folder. Before updating, close the app and back up `ElmoBeacon.db`. Do not share your database, session files, game logs, or `ca.key` (the certificate’s private signing key). The app shows the certificate folder during setup.

[Certificate details and connection troubleshooting](docs/GUIDE.md#capture-privacy-and-troubleshooting)

## Read your stats

- The sidebar hides unused pools by default. Use **Settings → Hide unused pools** or **Show all pools** in the sidebar to change this.
- Switch from **Five-star** to **All recorded pulls** in a pool’s history to browse every saved result. Search by reward name or item ID. The list shows 50 pulls per page.
- Custom and Reunion banners have separate pity counters that expire. Outfit records are grouped by season.
- Open **View copies & details** to see preceding losses and available doll and weapon costs, including V6R1 and V6R6.
- In Custom or Reunion **Banner history**, choose **Review label** on a five-star pull to check or correct its target result. Labeling is optional. Choose **Outcome unknown** if you’re unsure.
- Stats use imported history, not your live inventory. Luck values are estimates; missing records can affect them.

## Maintenance and credits

Elmo Tracker is a fork of [ElmoBeacon](https://github.com/MatchaCabin/ElmoBeacon) focused on bug fixes and game compatibility. No new features or regular release schedule are planned. English and Chinese interfaces are included.

Original code and copyright notices are retained under [GPL v3](LICENSE). Release downloads include corresponding source. Chart: 一棵平衡树; English translation: DiggusDBickus. Game names and assets belong to their owners.

[Build instructions](docs/GUIDE.md#develop-and-build) · [Security](SECURITY.md)
