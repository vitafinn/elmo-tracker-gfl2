# Procurement categories and statistics

Custom Procurement and Reunion Procurement are separate banners sharing API history
types 6 (dolls) and 7 (weapons). The tracker keeps raw records unchanged and separates
views by banner identity. Reunion banners 252001/253001 and client name IDs
559138/559139 identify Reunion. Display-only categories -6/-7 are never sent to the
history API. New banners reusing those name IDs are discovered automatically.

Each Custom/Reunion banner period has an independent pull counter, even when targets
change within it. Completed five-star sequences determine the average pulls to a
five-star. All pulls, including unfinished sequences and banners with no five-stars,
contribute to pulls spent per five-star. Overall averages weight individual pulls and
drops, not banner averages. With zero five-stars the UI shows a dash, not a zero cost.
For 80 pulls with a five-star at 60, the completed average is 60 and spending is 80.
The remaining 20 are active pity until the server-specific end timestamp passes,
then become expired pity. Missing dates remain unknown, never guessed from inactivity.
Expiry leaves recorded pulls intact. Countdowns update locally. The next banner start or the second after an inclusive end triggers a lineup update, including for hidden categories. Sync near closing to confirm the final unused pity.

Target outcomes are distinct from pity. The first recorded five-star defaults to an
initial guarantee, assuming complete history. Further results stay unknown, regardless
of whether the item is a standard doll, until explicitly annotated. A known loss
makes the next automatic outcome guaranteed. Only annotated unguaranteed wins and
losses enter target win rates; no eligible attempts displays N/A. Users can override
outcomes, including the first record when history is incomplete, and restore Automatic.
Annotations are stored in the settings table by user and original record ID. They
never mutate raw records or pity. Historical selection changes cannot be reconstructed
from the fields currently imported. Weapon and doll outcomes are not assumed to share
the same base odds (75% weapons versus 50% dolls after the initial guarantee).

The sidebar reads client categories and the selected user's saved history.
**Hide unused pools** is enabled by default in Settings. It hides categories that
have no saved records and no potentially available banner. Categories with saved
pulls remain visible. Undated Beginner and Exclusive banners without pulls stay hidden by default, as does the legacy Standard Weapon placeholder (type 2, banner 1101). Use **Show 1 hidden pool** or **Show {count} hidden pools** below the sidebar list to reveal them, then **Hide unused pools** to restore the filter. If every pool is hidden, choose **Show all pools** in the main panel. If the client banner table is unavailable, the sidebar keeps ordinary categories visible and uses saved banner IDs for starter and Reunion histories.
Unknown positive API categories receive numeric labels and neutral record colours. Table parsing
supports current and legacy layouts and reads server-specific schedule fields 7/8
for expiry. Item metadata also reads both layouts so current dolls and weapons
keep their rarity, copy statistics, and signature weapon links.

**All recorded pulls** lists every saved result for the selected pool, newest first,
with a default of 50 results per page. List, Cards and Grid remember 25, 50, 100 or 200 separately. A manual **Load more** appends another page. Search uses the available item names or the item ID.
The five-star view is the default for regular procurement pools. Saved pulls with
unknown rarity still count toward the total. If one could have reset pity, the app
marks the affected sequence, pity, or acquisition cost as estimated.

Validation: go test ./... and npm run build in frontend. ELMOBEACON_TEST_GAME_DATA enables
read-only installed-client tests; ELMOBEACON_TEST_DB enables a read-only history check.
Generate Wails bindings with wails generate module before building the frontend when
Go response types change, then use wails build -s to embed the frontend production build.

## Beginner and Exclusive Procurement

The history API returns both as type 5. Banner 4001 is Beginner. Banner 4101 maps to display category −5 for Exclusive. Imports and backups preserve the raw type and banner ID. Each category tracks 50 pulls in total with one first-5★ guarantee. An early drop uses that guarantee. Exclusive always awards the selected doll on a 5★. The eight choices come from the banner roster, and each copy belongs to the banner where it dropped. No 50/50 or rotating-banner pity applies.

A discounted ten-pull costs eight tickets. The return data cannot establish purchase method, all previous target changes or whether the start of an otherwise plausible history is missing. Treat progress as a summary of saved records. Invalid metadata, an unidentified starter banner or impossible totals make progress uncertain.

## Targeted Procurement and Military Upgrade

The active banners show their featured doll or weapon when the game tables have its name. Targeted Procurement shares one recorded 80-pull counter across its ordinary limited doll banners. Military Upgrade has a separate shared 70-pull counter for its ordinary limited weapon banners. A recorded 5★ resets its category's counter. The targeted doll guarantee after an off-rate 5★ also carries across ordinary Targeted Procurement banners. A countdown uses the server's listed end time. [GFL2 pity rules](https://gametora.com/gfl2/faq#does-the-pity-carry-over-to-the-next-limited-banner)

### Historical international rotations

Use the full saved ID, category, server and pull date. Prefer an applicable installed banner. `handler/limited_banners.go` retains 12 launch rotations from December 2024 through February 6, 2025. The [original ID list](https://github.com/MatchaCabin/gf2gacha#卡池信息) helped identify the prefix pattern. The [international catalog](https://github.com/Alb11747/GFL2PullTracker/blob/HEAD/backend/banner_rules.json) transcribes [EXILIUM Tracker metadata](https://exilium.xyz/_next/static/chunks/6324-910555260e1a45e7.js). The published data file had SHA-256 `66dbaabc637bd03daf5d1cf5c78e40935bfeadfc2abc5f54ec5ae59c5a6821d8`. All 12 pool, type and featured-item triples were checked against it. Calendar-day windows are matching guards only. The catalog documents US coverage. Using the launch IDs on other supported international servers assumes the same regional ID convention as the current tables. No automatic prefix stripping or China fallback.

The original Targeted Procurement rotations show **Tololo β** (103001), **Daiyan α** (106001) and **Mosin-Nagant β** (1019001). The English titles and original banner list supply the Targeted suffixes. The paired Military Upgrade rotations append **β** to the localized featured weapon name for Tololo (102001, item 11038) and Mosin-Nagant (1020001, item 10333), and **α** for Daiyan (105001, item 11053). The full banner ID, category, featured item, supported region and original date must match. Every pull in a matching rotation uses that banner label, including off-banner rewards. Later uses of the same IDs keep their ordinary names. The suffix affects display only.

`handler/limited_archive.go` preserves 184 later rotations for offline history. The six installed regional GachaData tables agreed on IDs, categories and featured items. Start and end times use the observed offsets from the intl table. Neither archive adds banners to the active lineup or changes a stored pull. Recheck the dates and region if updating these facts.

For ordinary limited pools, count chance wins and losses separately. Exclude guaranteed hits and unresolved outcomes. A featured result immediately after an unknown reset restores the next known chance state. Doll guarantees carry across rotations. Weapon results use the banner and period. The ordinary calculation starts at chance, as in earlier builds. The Standard selector has separate rules. Featured spending includes every saved pull and uses a range when some 5★ results could be featured. Only report a numeric cost when at least one featured copy is confirmed.

## Mystery Box

Mystery Box starts with a collapsed summary of recorded doll copies. It uses the
doll’s name when the game tables identify only one, such as Peritya. Expand the
summary for dates and recorded pull gaps. When the game tables identify Peritya
as the sole 5★ drop, the overview shows recorded pulls since her last copy and
**Peritya only** filters **All pulls**. The counter reports saved history.

**Details** contains item rarity, completed gaps, monthly activity in UTC, and
five-star shares for recent and lifetime history. Select a reward count in
**Drops by reward** to open the matching records. Resource totals are estimates
that apply the currently installed payout table to the saved drops. The date
range above **Drops by reward** applies to those totals and carries into the
matching pull history. Date filters follow local calendar days. The monthly
activity chart uses UTC.

## Outfit Procurement

Outfit history types 9/10 have dedicated access-record views, each grouped by banner
(season) ID. Type 10 remains separate because it is a distinct API history category.
All accesses are displayed, including currency, normal rewards, and unknown item IDs.
Reward categories and the main outfit come from the region-specific GachaClothesData
fields 7/9/11. Season names and dates come from GachaData and the language table;
no fixed 365-day interval is imposed on server schedules. Concurrent seasons keep
independent access numbering. Main-outfit acquisition is shown by recorded access
number, without applying doll/weapon pity rules. Counts represent access/reward
occurrences, not quantities of items within a reward. Original records are unchanged.
**Update pull history** fetches these categories from the client type list.
Sync matching checks banner ID to avoid confusing same-time rewards
from different seasons. The UI shows all currently active seasons plus recorded
historical seasons and paginates the full access list in groups of 50.

## Five-star timing indicators

The 5★ history bar shows the recorded sequence length divided by the pull limit.
A 40-pull sequence on Standard fills half the bar, regardless of whether the reward
was a doll or a weapon. The bar excludes the cost of an earlier loss. Uncertain
sequences, invalid counts and unsupported categories get no bar.

The timing label uses an approximate linear soft-pity model.

| Pool types | Base chance per pull | Last pull at base chance | Guaranteed 5★ by pull |
| --- | --- | --- | --- |
| Standard (1), doll banners (3, 6, −6) | 0.6% | 58 | 80 |
| Military Upgrade (4), Custom and Reunion weapons (7, −7) | 0.7% | 50 | 70 |

The model increases the chance linearly after the last base-rate pull. For a
sequence of n pulls, CDF(n) = 1 − product(1 − p(k)) for k from 1 to n. The
exact server rates are unverified. Imported sequences may be incomplete.

Early is CDF <= 25%; typical <= 75%; late <= 90%; very late > 90%. Labels accompany
colors. Target wins, losses, and guarantees remain separate. A cumulative target
fortification chart (including lost target rolls) cannot be applied to the sum of
sequences ending in a particular character, especially with first-target guarantees
and unknown target switches. The UI explains this instead of assigning a misleading
combined target-luck score.

Mechanics reference: https://iopwiki.com/wiki/GFL2 (soft/hard pity thresholds).
The precise linear increase is an approximation, not a claimed official curve.
Run `node --test frontend/tests/luck.test.mjs` for model boundary checks.

Banner titles use the installed client language table when available. Read-only
inspection on this client resolved banner 2000011 to type 6, name ID 82050,
"Custom Procurement - Dolls". Reunion 252001 is also type 6 but name ID 559138,
"Reunion Procurement - Doll". Classification is not derived from the numeric banner
ID's appearance. Existing historical fallbacks remain in service/PoolCategory.go.

## Acquisition costs including preceding losses

Character details now retain both the five-star sequence count and an acquisition
cost that can include the immediately preceding loss. Normal limited categories
link a verified preceding loss to a verified featured reward. Doll guarantees can carry across rotations. Weapon links require the same banner period, including when an ID is reused. If either banner outcome is unresolved, show the pulls to the copy without adding a loss.
Custom/Reunion require an identified loss followed by a guaranteed result in the
same banner. Attribution to the same target is explicitly estimated because target
switches are unavailable. Unknown results are never silently counted as losses.
A preceding copy of the same character is not counted twice in that character's
total. Unfinished pity is excluded; incomplete history can understate costs.

The overview shows total and average recorded acquisition cost, direct versus loss
contributions, lowest/highest copy costs, and cumulative vertebra milestones. The
individual five-star timing indicator still uses only the final sequence count.
Tests: `go test ./handler` and `node --test frontend/tests/itemHistory.test.mjs`.

## Signature weapon costs and appearance

Character details read GunData field 24 for the corresponding weapon, validate both item types and membership in GunWeaponData, and resolve the localized weapon name. General recommended-weapon lists are not treated as signature links. Missing links, failed lookups, and absent imported weapon copies are distinct from zero cost.

The one-weapon total adds the earliest imported weapon acquisition (including its linked preceding loss) to the doll acquisition total. The V0–V6 selector can include this first weapon once. V6R6 appears only with at least seven doll and six weapon records, sums exactly the first seven and first six acquisition costs, and excludes excess copies. These are recorded costs, not live inventory or upgrade levels; existing attribution caveats apply. No raw pull records are changed.

Elmo is the default palette. A saved Slate preference upgrades to Midnight. Other choices are Jade, Amethyst, Rosewood, Graphite, Porcelain and High Contrast. Active edges stay green. Timers progress from neutral to blue, gold, orange, coral and red at seven days, three days, one day, six hours and one hour. The final second is inclusive.

Cost labels now distinguish loss-inclusive acquisition totals from individual five-star sequence lengths. The highest acquisition cost exposes the two sequences and its attribution caveat. VxR1 uses the first x+1 doll copies (capped at seven) plus the first weapon copy, not all excess copies. Both Simplified and Traditional Chinese include the new application messages; a key/parameter coverage test checks them against English.

## Import review and diagnostics

The UI prepares an import before syncing, displaying the exact UID as a decimal string, publisher/region, and identification source. A checkbox and explicit confirmation are required. The backend holds the reviewed connection snapshot for five minutes, consumes its ticket once, rejects a different UID or stale/replayed ticket, and prevents overlapping confirmed imports. Preparing never fetches/saves pull records. A Darkwinter webshop identity cannot be used with a Haoplay history connection. Webshop UID and captured game-history ownership cannot be cross-verified automatically; the review states this clearly. UID numeric decoding preserves large integers. Raw webshop response logging was removed.

The detailed import log is on by default and keeps the latest 300 entries for the session. It includes stage names, category numbers, pages, and counts. The tracker remembers the log setting and still shows current progress when the log is off. Copy detail dialogs open at the summary. The footer button locates the clicked record on request. A selected badge identifies that record.

## UI language and capture guidance

Use ASD-STE100 principles where useful: short action labels, direct commands, and consistent game terms. Use longer, natural sentences when explanations need context; clarity takes priority over strict controlled-language wording. Keep product names, UID, pity, V/R notation, and procurement names as domain terms. This is a writing policy, not a claim of full dictionary or standard conformance. Reference: https://www.asd-ste100.org/about_STE.html . Chinese translations preserve the same actions and meanings.

The webshop capture stage has an always-visible success state independent of verbose logging. It tells the user to open the game after the UID event. Capture start clears both stage flags. The copy locator is in the dialog footer so it remains available while the details scroll.

