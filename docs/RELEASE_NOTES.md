# Elmo Tracker 0.3.0

Download **ElmoTracker-0.3.0-windows-x64.zip** under Assets. To update, close the tracker, back up `ElmoBeacon.db`, and replace `ElmoTracker.exe` in the same folder. Open the app to recalculate your saved history. You can keep playing without importing those pulls again.

## What’s new

- **Check how much a copy cost.** Open a 5★ to see how many pulls it took and which earlier loss, if any, contributed to the total. Elmo checks the banner and pull date before it links a loss. If it can’t verify the link, it shows the pulls to that 5★ alone.
- **Review your results.** Record the target you chose on Standard, or mark an individual match as a 50/50 win when you know you won by chance. You can undo a review. Custom and Reunion keep separate counters for each banner and let you review past outcomes.
- **Read your stats.** The overview separates completed runs to a 5★ from total spending, which includes pulls toward your next one. Guaranteed hits and uncertain rolls stay out of chance rates.
- **Find a pull.** Switch between Cards, List and Grid without losing your place. Filter by date, rarity or result and export matches to CSV. The Windows download shows reward names or IDs and includes no game portraits.
- **Move or back up history.** Open **Settings → Data** to export a private JSON backup of one account or all accounts. Keep a separate copy of your previous database if you might go back to an older version.

## Before you use it

The unsigned app requires Windows x64 and the Windows game client. Connecting to game history temporarily uses a local HTTPS proxy and requests certificate trust for your Windows user. Read the [capture and privacy guide](https://github.com/vitafinn/elmo-tracker-gfl2/blob/v0.3.0/docs/GUIDE.md#capture-privacy-and-troubleshooting) before connecting. Live imports haven’t been verified across all Darkwinter and Haoplay regions.

Compare the ZIP with `SHA256SUMS.txt` under Assets. GitHub also provides the corresponding GPL v3 source for this release.
