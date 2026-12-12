# Elmo Tracker — detailed guide

[Quick start](../README.md) · [中文说明](README.zh-CN.md)

### Updating and existing accounts

Select **Update pull history** in the header after making more pulls. A reusable connection opens **Review account** immediately. If setup opens, reconnect through Access Record in the game and return to the tracker for account review. Use the same UID and identification method to keep history together.

A saved connection is separate from the pull database. If its UID or region differs from the history you’re viewing, the tracker blocks the update and shows both accounts. Choose **Connect** followed by the UID shown in the button to reconnect the account you’re viewing. The switch action is available when the connected account already has saved history. In the UID menu, **Forget saved connection** clears the reusable connection for this app copy and keeps your records. Use **Add another account** for a separate history.

An import saves the account and new pulls together after the history pages are fetched. If the connection stalls or the server repeats a page, the import stops and you can retry.

The old generated-local-ID import option is no longer offered to new imports. Existing saved accounts remain readable, and saved legacy connections remain supported. Switching a legacy account to a real UID may create another account entry; automatic merging is not implemented.

## Capture, privacy, and troubleshooting

Capture temporarily uses a local HTTPS proxy and a certificate trusted for the current Windows user. Before installation, compare the name and thumbprint shown in the app with the Windows confirmation. Windows cannot independently validate this local CA; the warning remains visible. A matching thumbprint identifies the certificate, not the publisher. The app decrypts only explicitly listed game record hosts, plus the Darkwinter webshop API in webshop mode. Other HTTPS traffic is tunneled without decryption. Upstream TLS certificates are verified. These host limits are enforced by the app; Windows root trust itself is broader. The app shows the certificate folder during setup. `ca.crt` is the public certificate; `ca.key` is its private signing key. Keep the key private and do not attach it to bug reports.

**Remove certificate trust after a successful import** is on by default. To remove trust manually, open **Update pull history** and select **Remove certificate trust** under **Capture settings**. If account review opens first, select **Reconnect game history** to reach those settings. Removal stops capture, restores the previous proxy settings, and removes only the matching certificate from the current user’s root store. It keeps your records and local certificate files. A valid saved connection can sync without this certificate; a new capture requires installation again. If import fails or is cancelled, use the manual removal button. Other app copies or certificate stores may require separate removal through certmgr.msc. New certificates use **Elmo Tracker Local Capture CA**; valid certificates from earlier versions retain their identity.

Records are stored in `ElmoBeacon.db` in the app’s working folder. Connection files can contain session credentials. **Do not upload databases, game logs, capture URLs, tokens, `gacha_session_info.json`, `gacha_auth_details.json`, or `ca.key` in bug reports.** Crop or redact UIDs from screenshots.

If a crash leaves Windows using `127.0.0.1:8899` as its proxy, restore your previous proxy settings in Windows Settings → Network & internet → Proxy. Do not change a work or school proxy configuration without knowing its previous settings.

The import screen shows the latest progress while records are being read. **Show detailed import log** is on by default and shows earlier stages, page numbers, and record counts. You can turn it off from the update dialog, including during account setup. This panel omits tokens and request URLs. Review raw logs and technical errors before sharing.

Select **Releases** in the header to open the release page. When a newer version is available, the button reads **Update available**. Close the tracker and back up `ElmoBeacon.db` before replacing the executable.

## Preview limitations

- Live capture still needs testing across Darkwinter and Haoplay regions. Compatibility paths are implemented; this is not a claim that every region has been tested.
- The game may no longer supply older records. The app cannot recover history absent from the server and your local database.
- Custom and Reunion history omits which target you chose at the time. Choose **Review label** on a five-star pull to correct its result, or choose **Outcome unknown** when you’re unsure. A known loss followed by a guaranteed copy counts as one recorded cost, even if you changed targets.
- The chart percentiles use interpolation between published thresholds, not an exact probability simulation or player leaderboard.
- English and Simplified/Traditional Chinese cover the current UI. Older Japanese/Korean translations may fall back to English. Item names depend on installed game data.

## Develop and build

Install Go **1.25 or later**, Node.js **22**, and the Windows requirements for [Wails v2](https://wails.io/docs/gettingstarted/installation/).

```powershell
npm --prefix frontend ci
go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.1
node --test frontend/tests/*.test.mjs
go test ./...
wails dev
# Production build:
wails build -o ElmoTracker.exe
```

The executable is written to `build/bin/`. Run `node scripts/release-preflight.mjs` before publishing source. See the [release maintenance guide](https://github.com/vitafinn/elmo-tracker-gfl2/blob/main/docs/LAUNCH.md) for release packaging, repository discovery, and the remaining live checks.


