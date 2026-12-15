# Elmo Tracker — detailed guide

[Quick start](../README.md) · [中文说明](README.zh-CN.md)

### Updating and existing accounts

Select **Update pull history** in the header after making more pulls. A reusable connection opens **Review account** immediately. If setup opens, reconnect through Access Record in the game and return to the tracker for account review. Use the same UID and identification method to keep history together.

A successful import keeps the connection in memory for the same UID and region until five minutes after capture. If a fresh capture has a different UID or region from the selected account, review shows both accounts and blocks confirmation. Choose **Connect** followed by the displayed UID, or switch accounts if the connected account already has saved history. Use **Add another account** to start a separate capture. The UID menu’s **Delete legacy connection file** action removes `gacha_session_info.json` beside this copy of the app. Pull history and the temporary connection are kept.

An import saves the account and new pulls together after the history pages are fetched. If the connection stalls or the server repeats a page, the import stops and you can retry.

The old generated-local-ID import option is no longer offered to new imports. Existing saved accounts remain readable. Switching a legacy account to a real UID may create another account entry; automatic merging is not implemented.

## Capture, privacy, and troubleshooting

### Before you approve the Windows prompt

Elmo uses a temporary local HTTPS proxy to read the game’s record link. Windows warns you because it can’t verify the root certificate created on your computer. Trusting it for your Windows account allows it to authorize certificates for websites beyond the game. Someone with its private key could misuse that trust.

1. Expand the certificate details in Elmo. Compare the name and the entire thumbprint with the Windows prompt. Ignore spaces. New certificates use **Elmo Tracker Local Capture CA**. Earlier certificates may have a different name.
2. **Choose No if either value differs or you’re unsure.** A match identifies the certificate. It doesn’t verify who published the app. Continue only if you trust the app and want to allow capture.

Elmo limits decryption to the listed game record services and, in webshop mode, the Darkwinter webshop API. It verifies upstream TLS certificates and forwards other HTTPS traffic without decrypting it. These limits come from Elmo. Windows grants broader trust.

`ca.crt` is the public certificate. Keep the private signing key `ca.key` out of uploads and bug reports.

### After an import

Elmo removes certificate trust after a successful import by default. If you cancel or the import fails, open **Update pull history → Capture settings → Remove certificate trust**. If account review opens first, select **Reconnect game history** to reach those settings.

Removal stops capture, restores your previous proxy settings and removes the matching certificate from the current user’s root store. Your records and local certificate files stay on your computer. Other copies or stores may need separate removal through `certmgr.msc`.

A valid temporary connection can still update the same account. A fresh capture needs Windows approval again.

Open **Settings → Data** to check the active database location. New installations keep `ElmoBeacon.db` beside the executable. If only the old working folder has a database, the tracker uses that file in place. If both folders have one, the file beside the executable takes priority and the other stays separate. Connection files can contain session credentials. **Do not upload databases, game logs, capture URLs, tokens, `gacha_session_info.json`, `gacha_auth_details.json`, or `ca.key` in bug reports.** Crop or redact UIDs from screenshots.

If capture is interrupted, the next connection attempt tries to restore the recorded Windows proxy settings before starting a new capture. If restoration fails, check the previous settings in Windows Settings → Network & internet → Proxy.

The import screen shows the latest progress while records are being read. Select **Show detailed import log** to expand earlier stages, page numbers, and record counts. This panel omits tokens and request URLs. Review raw logs and technical errors before sharing.

Open **Settings → About** to check the installed version or open **Releases**. A dot on Settings indicates a newer stable version.

## Banner targets and history

In **Summary** and **Detailed**, a chevron beside a reward means you can open that row. Click the row or focus the reward name and press Enter. **Review** opens the editor directly.

Switch to **Detailed** for rarity shares, item IDs and exact times. Elmo remembers your choice. Open **Filters** for dates, outcomes, account-wide search and CSV export. Closing the panel keeps your filters in place.

### Beginner and Exclusive Procurement

These histories are separate. Each banner ends after 50 pulls and guarantees the first 5★ doll by then. For example, a first 5★ on pull 17 leaves 33 pulls available and uses the guarantee. Getting another 5★ leaves the same 50-pull limit in place. On Exclusive, each 5★ is the doll selected at that moment. The roster shows the copies you pulled. Earlier choices between drops cannot be reconstructed from pull history.

A discounted ten-pull costs eight tickets. The history records rewards, so the app can show your saved pull count but cannot tell exactly how many tickets you used. If the records are inconsistent, the summary flags uncertainty. Missing older pulls can still go undetected.

### Compare Custom and Reunion banners

Custom dolls, Custom weapons, Reunion dolls and Reunion weapons each have their own history. Open **Choose a banner** above the search box to compare periods in the current category. Each row shows total pulls, 5★ count and rate, and the recorded pity for that period. In **Detailed**, the comparison also shows average pulls to a 5★, pulls spent per 5★ and wins on known chance rolls. A dash means the value is unavailable.

Select a period to see its pulls. Use **All banners** on the left to return to the whole category in one click. Switching periods keeps your search, filters, layout and choice of 5★ or all pulls. Results start at page one. **Clear filters** leaves the selected period in place. To search across categories, enable **Search all pools in this account** in **Filters**. This clears the period selection and makes the account-wide banner filter available.

The full banner totals include every saved pull in that period. If you search for a doll, the result count and CSV export cover only matching records. Pity remains separate for each period. Ended banners show expired pity. Missing dates and estimated counters are marked.

### List, Cards and Grid

Use the switch next to **Filters** to change layout. Elmo keeps your search and filters and remembers your layout separately from **Summary** and **Detailed**.

When there are more than 25 matches, choose 25, 50, 100 or 200 under **Per page**. Each layout starts at 50 and remembers your choice. When you change the size, Elmo opens the page containing your first visible record. On a long list, use the page controls at either end or **Load more** at the bottom to keep the previous results in view. A new search or filter starts at the first page. CSV export includes all matching records, even those you haven’t opened.

- **Cards** pair each reward with its date. For a completed 5★ sequence, the bar shows how many pulls it took relative to the cap. On a narrow card the bar moves below the count. Estimates keep the ≈ mark and have no bar. Select a card to open its details when available. Use **Review** beside an eligible result to correct it. **Detailed** adds the exact time, item ID and a button to copy the name.
- **List** aligns results in columns. Select **Compact** in **Settings → Appearance** to put the count and bar side by side. A shared pull cap appears in the column heading where it applies.
- **Grid** shows one tile per reward. On the 5★ timeline, the count shows how many pulls it took to reach that 5★. An approximately equal sign (≈) marks an estimate. The result below tells you whether you got your target. **Detailed** adds the date, exact time and item ID.

Doll portraits and weapon icons are built in. Select the size button beside **Grid** (for example, **96 px**). Drag the slider from 40 to 160 pixels or choose whether to show names. Changes appear immediately and save automatically. Click outside or press Escape to close the panel. The default is 96 pixels with names visible. If a picture is missing, the name or item ID stays visible.

When images are available in **Detailed** Grid, the count stays on the picture. The name and Copy control sit together, with the date, exact time and item ID below. When names are hidden, Copy stays beside the ID. An unfamiliar reward still shows a name or ID.

Use the button below the sidebar pool list to show hidden pools or hide unused pools again. It shares the **Hide unused pools** preference in **Settings → Appearance**. If every pool is hidden, choose **Show all pools** in the main panel.

Open **Settings → Appearance** to try List, Cards or Grid on sample pulls. The preview starts with your saved layout and level of detail. Adjusting portrait settings switches the sample to Grid. **Apply** saves appearance changes. **Cancel** restores the current settings. Switching the sample layout or level of detail leaves the actual history view alone.

Your selected target can appear beneath the reward name. Open **Available targets** to see the choices for that banner.

Elmo loads each picture from the app by item ID. Names can change with the language without changing the picture. An unfamiliar reward or missing image still appears by name or ID. Opening your history sends no requests to an image website. Backups and CSV exports contain no pictures.

### 5★ pull distribution

Expand **5★ pull distribution** above the history to see how often you reached a 5★ in each ten-pull range. The chart covers all saved pulls in that category, even when you filter the list. It leaves out uncertain counts and shows how many it skipped.

If you missed your target at 62 pulls and got it 18 pulls later, the chart counts one 5★ in **61–70** and one in **11–20**. The copy’s acquisition cost can still be 80 pulls.

### Review past pulls

Under **Settings → Appearance → Review buttons**, **Unresolved pulls only** shows a shortcut beside eligible 5★s with unknown outcomes. Choose **Always show** for every eligible pull or **Hide** to clear the shortcuts from history. You can open a reward and review the individual copy in its details with any setting.

In **5★ pulls**, choose **Review** when the shortcut is visible. The game reports what you pulled but leaves out what you selected. You can fill in what you remember after you import. Elmo saves the review on your computer. It never changes your settings in the game, rewrites a pull or resets pity.

**Standard** asks which doll or weapon you selected in the game for that pull. Elmo compares your choice with what you got and uses earlier pulls to check for a guarantee. If you left the target slot empty, choose **No target selected**. If you can’t remember what you chose, leave the target unknown.

Suppose you chose Qiongjiu, got Mosin-Nagant, then got Qiongjiu. If you kept Qiongjiu selected, the first result was a loss and the second used your guarantee. If all you remember is choosing Qiongjiu for the second pull, Elmo can tell you got your target but may have too little evidence to count it as a 50/50 win.

If the saved records start partway through a sequence, the first match may have used a guarantee. Choose **Save as a 50/50 win** only if you know you had no guarantee. **Save review** records the target alone. To remove a confirmation, open that result again and choose **Undo 50/50 confirmation**. The option applies to one matching 5★ at a time. It cannot override a known guarantee.

If you kept the same target for consecutive Standard 5★s, expand **Apply to multiple pulls**. Choose the first and last result and check the preview before saving. Elmo records the same target for those pulls and works out each result separately. The range includes the pull you opened and can include pulls hidden by timeline filters. It stops at the first ineligible 5★ and never includes another banner or pulls you import later. Collapse the section to return to just the pull you opened.

Removing a saved review restores the earlier choice for that pull if there was one. Marking the choice unknown tells Elmo to ignore any previous choice for that pull.

**Custom and Reunion** ask how the pull turned out. Pick the outcome you remember. For example, if you got the selected reward on the guaranteed first 5★, choose the first-pull guarantee. If you’re unsure, leave the result unknown. You don’t need to name the target. An older target note may still appear under the reward.

### Reading your results

Use **Jump to history** to skip the overview. **Back to overview** takes you to the top of the same category. Your banner choice, filters, layout and page stay in place.

If you got a 5★ on pull 60 and pulled 20 more times, **Average pulls to a 5★** is 60 and **Pulls spent per 5★** is 80. The first figure includes completed sequences. The second includes all saved pulls, including unused pity. A dash means there isn’t enough evidence to calculate that particular figure. A measured 0% means you had eligible rolls and none went off-banner.

**Targeted Procurement and Military Upgrade.** Elmo checks the original banner ID and pull date against the game tables and a local archive of international rotations. If a 5★ still has no match, expand the note below the figures to see the affected IDs. Known chance rolls still count. Guaranteed hits and unresolved rolls stay out of the rate.

For example, 240 pulls with two featured copies, one off-banner result and one unresolved 5★ cost between **80 and 120 pulls per featured copy**. The unknown result could make the total two or three featured copies. The range includes the same 240 pulls either way. You can find the affected records under **Filters → Outcome → Unknown**.

Open a doll or weapon to see the selected copy first. A linked preceding loss appears beside the final sequence and their combined cost. Estimates and missing links have their own notes. **Find selected copy** moves to its place in chronological history. Use **Jump to a copy** to compare another date. If a matching signature weapon has saved copies, you can go straight to its history.

For Mystery Box, click the date or anywhere on a linked copy row in either data view. Select a reward row to see its matching pulls within the chosen period. In Outfit history, one search covers the saved seasons. Type a reward, season or doll name and optionally choose a category. The result count reflects the search. The totals for each season still cover that whole season.

In **5★ pulls**, the bar shows how many pulls it took to get that 5★. A 40-pull result fills half the bar on Standard, where the limit is 80 for both dolls and weapons. The other supported doll banners also use 80. Their weapon counterparts use 70. Elmo leaves the bar out when the count is uncertain or the banner has no known limit.

A short bar can still go with a high total cost. If you missed your target after 65 pulls and got it 10 pulls later, the second bar shows 10. When Elmo can verify the link, the copy’s cost in details includes all 75 pulls. A reward can appear in Standard and still be featured elsewhere. If the banner information is missing, Elmo shows the pulls to the copy and leaves the earlier result unresolved.

Expand **Available targets** to see which rewards were on the banner. The check and copy count show what you pulled there. You can still review an eligible past result after the banner ends.

In Standard, switch to **Detailed** for a breakdown of recorded results. Expand **By selected target** to see the outcomes for each doll or weapon you chose. A loss belongs to the target you were pursuing, even when another doll dropped.

Only known wins and losses count toward your win rate. Standard uses 50/50 for both dolls and weapons. On Custom and Reunion, the chance is 50/50 for dolls and 75/25 for weapons outside guarantees. A guaranteed pull, an unknown outcome or a pull without a target stays out of the rate.

On Darkwinter US, Elmo uses February 4, 2025 at 00:00 UTC as the cutoff for Standard target selection. Earlier 5★s still count toward copies, totals and pity. You won’t see a review button for those pulls.

The countdown stays neutral above seven days. It turns blue at seven days, gold at three days, orange at 24 hours, coral at six hours and red at one hour. Green edges identify active banners. Try the palette, accent, density and text size under **Settings → Appearance**.

After an import, **View new pulls** shows 25 new records per page for up to ten minutes. Closing the result or switching accounts clears that view. The saved pulls remain in history. Date shortcuts use local calendar days. A warning appears when the selected range extends beyond your saved dates. The tracker cannot detect every missing pull.

## Backups and transfers

Before updating, close the app and save a separate copy of `ElmoBeacon.db`. Keep it if you might switch back. Earlier versions may reject backups that include historical targets or Standard 50/50 confirmations.

Under **Settings → Data**, you can save a JSON backup of one account or all accounts. Exporting leaves your local history in place. Keep the file private. It contains account IDs, regions, nicknames, pulls, reviews, older target choices and a record of successful updates.

Before you restore, check which accounts are in the file. Restoring a full backup replaces all local accounts and their history. Restoring one account replaces the history for the matching UID and server, or adds the account if it’s missing. On a new computer, you may need to reconnect the game so Elmo can find the reward names and banner lists.

If you saved a target in an earlier preview, Elmo keeps that choice with the pulls you already had. New imports won’t inherit it, even if they include older pulls.

Before a restore, removal or supported schema upgrade, the tracker saves a recovery copy in `elmo-history-safety` beside the database. You can keep 1–100 automatic copies. The default is five. Rotation applies when the next safety copy is created. Keep independent exports elsewhere. CSV files are for spreadsheets and cannot restore the database.

**Hide UID** keeps nicknames visible. **Anonymous** masks both. Both modes also hide database paths because a folder name can identify you. Switch to **Normal** to see or open the folder. Previously hidden accounts start in Anonymous mode. Import review still shows the UID and region for verification. Keep confirmations and exported files private.

## Known limitations

- Live imports still need testing in some Darkwinter and Haoplay regions.
- The game may no longer supply older records. The app cannot recover history absent from the server and your local database.
- On Custom and Reunion, Elmo includes the cost of a known loss in the cost of the next guaranteed copy on that banner. This estimate can include pulls you spent on a different target if you switched between pulls.
- Elmo estimates chart percentiles from published thresholds. They show roughly how your pull costs compare with those benchmarks.
- Interface text is available in English, Japanese, Korean, Simplified Chinese and Traditional Chinese. Item names and target availability depend on installed game data.

## Develop and build

Install Go **1.25 or later**, Node.js **22**, and the Windows requirements for [Wails v2](https://wails.io/docs/gettingstarted/installation/).

```powershell
npm --prefix frontend ci
go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.1
node --test frontend/tests/*.test.mjs
npm --prefix frontend run build
go test ./...
wails dev
# Production build:
wails build -o ElmoTracker.exe
```

The executable is written to `build/bin/`. The Windows release includes the reward images in the source tree. To add images you have permission to use, put square portraits in `frontend/src/assets/rewards/doll/` and wide 2:1 icons in `frontend/src/assets/rewards/weapon/` before building. Name each WebP after the game’s numeric item ID, for example `1021.webp`. A duplicate ID across the folders produces no picture. For responsive artwork, keep a 96 px wide doll thumbnail or a 128 px wide equipment thumbnail and add the larger file beside it. Use its actual width in the filename, such as `1021.320w.webp`. The supported extra widths are 256, 320 and 384 px. The build embeds all matching files in those folders. Check that you have permission to distribute any images you add.

Run `node scripts/release-preflight.mjs` before publishing source. See the [release maintenance guide](https://github.com/vitafinn/elmo-tracker-gfl2/blob/main/docs/LAUNCH.md) for release packaging, repository discovery, and the remaining live checks.


