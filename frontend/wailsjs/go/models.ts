export namespace db {
	
	export class AccountSummary {
	    localId: number;
	    uid: string;
	    server: string;
	    nickname: string;
	    checkedAt: number;
	    addedCount: number;
	    pullCount: number;
	    firstPull: number;
	    lastPull: number;
	
	    static createFrom(source: any = {}) {
	        return new AccountSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.localId = source["localId"];
	        this.uid = source["uid"];
	        this.server = source["server"];
	        this.nickname = source["nickname"];
	        this.checkedAt = source["checkedAt"];
	        this.addedCount = source["addedCount"];
	        this.pullCount = source["pullCount"];
	        this.firstPull = source["firstPull"];
	        this.lastPull = source["lastPull"];
	    }
	}
	export class DatabaseLocation {
	    path: string;
	    legacyPath: string;
	    legacyMode: string;
	
	    static createFrom(source: any = {}) {
	        return new DatabaseLocation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.legacyPath = source["legacyPath"];
	        this.legacyMode = source["legacyMode"];
	    }
	}

}

export namespace handler {
	
	export class AcquisitionLoss {
	    ID: string;
	    Name: string;
	    Count: number;
	    BannerID: number;
	    BannerName: string;
	
	    static createFrom(source: any = {}) {
	        return new AcquisitionLoss(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.Count = source["Count"];
	        this.BannerID = source["BannerID"];
	        this.BannerName = source["BannerName"];
	    }
	}
	export class PityOverview {
	    cap: number;
	    uncertainty: string;
	    featured: string;
	
	    static createFrom(source: any = {}) {
	        return new PityOverview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cap = source["cap"];
	        this.uncertainty = source["uncertainty"];
	        this.featured = source["featured"];
	    }
	}
	export class BannerPeriod {
	    id: number;
	    name: string;
	    startTime: number;
	    endTime: number;
	    lastTimestamp: number;
	    status: string;
	    totalCount: number;
	    rank5Count: number;
	    completedPulls: number;
	    rank5Avg: number;
	    rank5Spent: number;
	    tailCount: number;
	    pityEstimated: boolean;
	    pity: PityOverview;
	    targetAttempts: number;
	    targetWins: number;
	    unknownOutcomes: number;
	    unknownRankCount: number;
	
	    static createFrom(source: any = {}) {
	        return new BannerPeriod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.startTime = source["startTime"];
	        this.endTime = source["endTime"];
	        this.lastTimestamp = source["lastTimestamp"];
	        this.status = source["status"];
	        this.totalCount = source["totalCount"];
	        this.rank5Count = source["rank5Count"];
	        this.completedPulls = source["completedPulls"];
	        this.rank5Avg = source["rank5Avg"];
	        this.rank5Spent = source["rank5Spent"];
	        this.tailCount = source["tailCount"];
	        this.pityEstimated = source["pityEstimated"];
	        this.pity = this.convertValues(source["pity"], PityOverview);
	        this.targetAttempts = source["targetAttempts"];
	        this.targetWins = source["targetWins"];
	        this.unknownOutcomes = source["unknownOutcomes"];
	        this.unknownRankCount = source["unknownRankCount"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BannerTargetChange {
	    effective: number;
	    targetId: number;
	
	    static createFrom(source: any = {}) {
	        return new BannerTargetChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.effective = source["effective"];
	        this.targetId = source["targetId"];
	    }
	}
	export class BannerTargetOption {
	    id: number;
	    name: string;
	    copies: number;
	    kind: string;
	
	    static createFrom(source: any = {}) {
	        return new BannerTargetOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.copies = source["copies"];
	        this.kind = source["kind"];
	    }
	}
	export class BannerTargetResult {
	    recordId: string;
	    itemId: number;
	    reviewed: boolean;
	    eligible: boolean;
	    timestamp: number;
	    name: string;
	    targetId: number;
	    outcome: string;
	    canConfirmNoGuarantee: boolean;
	    noGuaranteeConfirmed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BannerTargetResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.recordId = source["recordId"];
	        this.itemId = source["itemId"];
	        this.reviewed = source["reviewed"];
	        this.eligible = source["eligible"];
	        this.timestamp = source["timestamp"];
	        this.name = source["name"];
	        this.targetId = source["targetId"];
	        this.outcome = source["outcome"];
	        this.canConfirmNoGuarantee = source["canConfirmNoGuarantee"];
	        this.noGuaranteeConfirmed = source["noGuaranteeConfirmed"];
	    }
	}
	export class BannerTargets {
	    bannerId: number;
	    name: string;
	    status: string;
	    endTime: number;
	    options: BannerTargetOption[];
	    changes: BannerTargetChange[];
	    wins: number;
	    losses: number;
	    guaranteed: number;
	    unknown: number;
	    unselected: number;
	    beforeSelector: number;
	    results: BannerTargetResult[];
	
	    static createFrom(source: any = {}) {
	        return new BannerTargets(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bannerId = source["bannerId"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.endTime = source["endTime"];
	        this.options = this.convertValues(source["options"], BannerTargetOption);
	        this.changes = this.convertValues(source["changes"], BannerTargetChange);
	        this.wins = source["wins"];
	        this.losses = source["losses"];
	        this.guaranteed = source["guaranteed"];
	        this.unknown = source["unknown"];
	        this.unselected = source["unselected"];
	        this.beforeSelector = source["beforeSelector"];
	        this.results = this.convertValues(source["results"], BannerTargetResult);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DataSettings {
	    location: db.DatabaseLocation;
	    accounts: db.AccountSummary[];
	    safetyRetention: number;
	
	    static createFrom(source: any = {}) {
	        return new DataSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.location = this.convertValues(source["location"], db.DatabaseLocation);
	        this.accounts = this.convertValues(source["accounts"], db.AccountSummary);
	        this.safetyRetention = source["safetyRetention"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DisplayRecord {
	    ID: string;
	    ItemID: number;
	    ItemType: number;
	    PoolType: number;
	    BannerID: number;
	    BannerName: string;
	    Outcome: string;
	    Annotation: string;
	    Name: string;
	    SearchNames: string[];
	    Icon: string;
	    Count: number;
	    SequenceEstimated: boolean;
	    Timestamp: number;
	    IsMissing: boolean;
	    TargetKnown: boolean;
	    AcquisitionCount: number;
	    PreviousLoss?: AcquisitionLoss;
	    CostBasis: string;
	
	    static createFrom(source: any = {}) {
	        return new DisplayRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.ItemID = source["ItemID"];
	        this.ItemType = source["ItemType"];
	        this.PoolType = source["PoolType"];
	        this.BannerID = source["BannerID"];
	        this.BannerName = source["BannerName"];
	        this.Outcome = source["Outcome"];
	        this.Annotation = source["Annotation"];
	        this.Name = source["Name"];
	        this.SearchNames = source["SearchNames"];
	        this.Icon = source["Icon"];
	        this.Count = source["Count"];
	        this.SequenceEstimated = source["SequenceEstimated"];
	        this.Timestamp = source["Timestamp"];
	        this.IsMissing = source["IsMissing"];
	        this.TargetKnown = source["TargetKnown"];
	        this.AcquisitionCount = source["AcquisitionCount"];
	        this.PreviousLoss = this.convertValues(source["PreviousLoss"], AcquisitionLoss);
	        this.CostBasis = source["CostBasis"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DollWeaponHistory {
	    ItemID: number;
	    Name: string;
	    Records: DisplayRecord[];
	
	    static createFrom(source: any = {}) {
	        return new DollWeaponHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ItemID = source["ItemID"];
	        this.Name = source["Name"];
	        this.Records = this.convertValues(source["Records"], DisplayRecord);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HistoryBanner {
	    id: number;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryBanner(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class HistoryCoverage {
	    saved: number;
	    undated: number;
	    unknownRank: number;
	    first: number;
	    last: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryCoverage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.saved = source["saved"];
	        this.undated = source["undated"];
	        this.unknownRank = source["unknownRank"];
	        this.first = source["first"];
	        this.last = source["last"];
	    }
	}
	export class HistoryFilter {
	    poolType: number;
	    acrossPools: boolean;
	    banner: string;
	    query: string;
	    startInclusive: number;
	    endExclusive: number;
	    rank: number;
	    outcome: string;
	    itemId: number;
	    boxTier: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.poolType = source["poolType"];
	        this.acrossPools = source["acrossPools"];
	        this.banner = source["banner"];
	        this.query = source["query"];
	        this.startInclusive = source["startInclusive"];
	        this.endExclusive = source["endExclusive"];
	        this.rank = source["rank"];
	        this.outcome = source["outcome"];
	        this.itemId = source["itemId"];
	        this.boxTier = source["boxTier"];
	        this.pageSize = source["pageSize"];
	    }
	}
	export class HistoryPull {
	    id: string;
	    itemId: number;
	    name: string;
	    rank: number;
	    dropTier?: number;
	    bannerId: number;
	    bannerName: string;
	    timestamp: number;
	    poolType: number;
	    outcome: string;
	    targetName: string;
	    targetId: number;
	    outfitCategory?: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryPull(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.itemId = source["itemId"];
	        this.name = source["name"];
	        this.rank = source["rank"];
	        this.dropTier = source["dropTier"];
	        this.bannerId = source["bannerId"];
	        this.bannerName = source["bannerName"];
	        this.timestamp = source["timestamp"];
	        this.poolType = source["poolType"];
	        this.outcome = source["outcome"];
	        this.targetName = source["targetName"];
	        this.targetId = source["targetId"];
	        this.outfitCategory = source["outfitCategory"];
	    }
	}
	export class HistoryPage {
	    records: HistoryPull[];
	    banners: HistoryBanner[];
	    coverage: HistoryCoverage;
	    total: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.records = this.convertValues(source["records"], HistoryPull);
	        this.banners = this.convertValues(source["banners"], HistoryBanner);
	        this.coverage = this.convertValues(source["coverage"], HistoryCoverage);
	        this.total = source["total"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class HistoryReview {
	    ticket: string;
	    currentAccounts: number;
	    currentPulls: number;
	    accounts: number;
	    pulls: number;
	    accountOnly: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HistoryReview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ticket = source["ticket"];
	        this.currentAccounts = source["currentAccounts"];
	        this.currentPulls = source["currentPulls"];
	        this.accounts = source["accounts"];
	        this.pulls = source["pulls"];
	        this.accountOnly = source["accountOnly"];
	    }
	}
	export class ImportAccount {
	    LocalID: string;
	    UID: string;
	    Server: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportAccount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.LocalID = source["LocalID"];
	        this.UID = source["UID"];
	        this.Server = source["Server"];
	    }
	}
	export class ImportPullReward {
	    ItemID: string;
	    Name: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportPullReward(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ItemID = source["ItemID"];
	        this.Name = source["Name"];
	    }
	}
	export class ImportCategorySummary {
	    Category: number;
	    Count: number;
	    FourStarCount: number;
	    FiveStarCount: number;
	    FiveStars: ImportPullReward[];
	
	    static createFrom(source: any = {}) {
	        return new ImportCategorySummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Category = source["Category"];
	        this.Count = source["Count"];
	        this.FourStarCount = source["FourStarCount"];
	        this.FiveStarCount = source["FiveStarCount"];
	        this.FiveStars = this.convertValues(source["FiveStars"], ImportPullReward);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ImportPreview {
	    Ticket: string;
	    Selected?: ImportAccount;
	    Connected?: ImportAccount;
	    IdentitySource: string;
	    ConnectionSource: string;
	    Status: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Ticket = source["Ticket"];
	        this.Selected = this.convertValues(source["Selected"], ImportAccount);
	        this.Connected = this.convertValues(source["Connected"], ImportAccount);
	        this.IdentitySource = source["IdentitySource"];
	        this.ConnectionSource = source["ConnectionSource"];
	        this.Status = source["Status"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ImportPullRow {
	    Timestamp: number;
	    Reward: ImportPullReward;
	    Category: number;
	    Rarity: number;
	
	    static createFrom(source: any = {}) {
	        return new ImportPullRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Timestamp = source["Timestamp"];
	        this.Reward = this.convertValues(source["Reward"], ImportPullReward);
	        this.Category = source["Category"];
	        this.Rarity = source["Rarity"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ImportPullPage {
	    Rows: ImportPullRow[];
	    HasMore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImportPullPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Rows = this.convertValues(source["Rows"], ImportPullRow);
	        this.HasMore = source["HasMore"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class ImportSuccessResult {
	    AddedCount: number;
	    Categories: ImportCategorySummary[];
	    Receipt: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportSuccessResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.AddedCount = source["AddedCount"];
	        this.Categories = this.convertValues(source["Categories"], ImportCategorySummary);
	        this.Receipt = source["Receipt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MysteryBoxDollCopy {
	    id: string;
	    timestamp: number;
	    gap?: number;
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxDollCopy(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.gap = source["gap"];
	    }
	}
	export class MysteryBoxDoll {
	    itemId: number;
	    name: string;
	    count: number;
	    lastPulled: number;
	    copies: MysteryBoxDollCopy[];
	    pullsSinceLast?: number;
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxDoll(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.itemId = source["itemId"];
	        this.name = source["name"];
	        this.count = source["count"];
	        this.lastPulled = source["lastPulled"];
	        this.copies = this.convertValues(source["copies"], MysteryBoxDollCopy);
	        this.pullsSinceLast = source["pullsSinceLast"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class MysteryBoxFiveStarDoll {
	    itemId: number;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxFiveStarDoll(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.itemId = source["itemId"];
	        this.name = source["name"];
	    }
	}
	export class MysteryBoxGaps {
	    count: number;
	    shortest: number;
	    median: number;
	    longest: number;
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxGaps(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.shortest = source["shortest"];
	        this.median = source["median"];
	        this.longest = source["longest"];
	    }
	}
	export class MysteryBoxMonth {
	    month: string;
	    pulls: number;
	    fiveStars: number;
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxMonth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.pulls = source["pulls"];
	        this.fiveStars = source["fiveStars"];
	    }
	}
	export class MysteryBoxRarity {
	    rank: number;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxRarity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rank = source["rank"];
	        this.count = source["count"];
	    }
	}
	export class MysteryBoxReward {
	    itemId: number;
	    name: string;
	    rank: number;
	    count: number;
	    resource: boolean;
	    estimatedEarned?: number;
	    payoutPerDrop?: number;
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxReward(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.itemId = source["itemId"];
	        this.name = source["name"];
	        this.rank = source["rank"];
	        this.count = source["count"];
	        this.resource = source["resource"];
	        this.estimatedEarned = source["estimatedEarned"];
	        this.payoutPerDrop = source["payoutPerDrop"];
	    }
	}
	export class MysteryBoxRewardRange {
	    totalCount: number;
	    latestPull: number;
	    rewards: MysteryBoxReward[];
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxRewardRange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalCount = source["totalCount"];
	        this.latestPull = source["latestPull"];
	        this.rewards = this.convertValues(source["rewards"], MysteryBoxReward);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MysteryBoxSample {
	    pulls: number;
	    fiveStars: number;
	    unknown: number;
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxSample(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pulls = source["pulls"];
	        this.fiveStars = source["fiveStars"];
	        this.unknown = source["unknown"];
	    }
	}
	export class MysteryBoxStats {
	    dolls: MysteryBoxDoll[];
	    rewards: MysteryBoxReward[];
	    rarities: MysteryBoxRarity[];
	    months: MysteryBoxMonth[];
	    gaps?: MysteryBoxGaps;
	    recent100: MysteryBoxSample;
	    recent500: MysteryBoxSample;
	    undatedCount: number;
	    fiveStarDoll?: MysteryBoxFiveStarDoll;
	
	    static createFrom(source: any = {}) {
	        return new MysteryBoxStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dolls = this.convertValues(source["dolls"], MysteryBoxDoll);
	        this.rewards = this.convertValues(source["rewards"], MysteryBoxReward);
	        this.rarities = this.convertValues(source["rarities"], MysteryBoxRarity);
	        this.months = this.convertValues(source["months"], MysteryBoxMonth);
	        this.gaps = this.convertValues(source["gaps"], MysteryBoxGaps);
	        this.recent100 = this.convertValues(source["recent100"], MysteryBoxSample);
	        this.recent500 = this.convertValues(source["recent500"], MysteryBoxSample);
	        this.undatedCount = source["undatedCount"];
	        this.fiveStarDoll = this.convertValues(source["fiveStarDoll"], MysteryBoxFiveStarDoll);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class OutfitRecord {
	    id: string;
	    itemId: number;
	    name: string;
	    searchNames: string[];
	    category: string;
	    accessNumber: number;
	    timestamp: number;
	
	    static createFrom(source: any = {}) {
	        return new OutfitRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.itemId = source["itemId"];
	        this.name = source["name"];
	        this.searchNames = source["searchNames"];
	        this.category = source["category"];
	        this.accessNumber = source["accessNumber"];
	        this.timestamp = source["timestamp"];
	    }
	}
	export class OutfitSeason {
	    id: number;
	    name: string;
	    themeName?: string;
	    startTime: number;
	    endTime: number;
	    status: string;
	    totalCount: number;
	    limitedCount: number;
	    rareCount: number;
	    normalCount: number;
	    unknownCount: number;
	    mainOutfit: string;
	    dollName?: string;
	    mainOutfitAt: number;
	    records: OutfitRecord[];
	
	    static createFrom(source: any = {}) {
	        return new OutfitSeason(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.themeName = source["themeName"];
	        this.startTime = source["startTime"];
	        this.endTime = source["endTime"];
	        this.status = source["status"];
	        this.totalCount = source["totalCount"];
	        this.limitedCount = source["limitedCount"];
	        this.rareCount = source["rareCount"];
	        this.normalCount = source["normalCount"];
	        this.unknownCount = source["unknownCount"];
	        this.mainOutfit = source["mainOutfit"];
	        this.dollName = source["dollName"];
	        this.mainOutfitAt = source["mainOutfitAt"];
	        this.records = this.convertValues(source["records"], OutfitRecord);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class OutfitInfo {
	    totalCount: number;
	    seasons: OutfitSeason[];
	
	    static createFrom(source: any = {}) {
	        return new OutfitInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalCount = source["totalCount"];
	        this.seasons = this.convertValues(source["seasons"], OutfitSeason);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class PoolInfo {
	    bannerPeriods: BannerPeriod[];
	    activeBanners: BannerPeriod[];
	    latestPull: number;
	    pity: PityOverview;
	    rank5Spent: number;
	    expiredPity: number;
	    pendingPity: number;
	    unknownRankCount: number;
	    targetAttempts: number;
	    targetWins: number;
	    unknownOutcomes: number;
	    beforeSelectorCount: number;
	    pityEstimated: boolean;
	    starterUncertain: boolean;
	    storedCount: number;
	    recordList: DisplayRecord[];
	    totalCount: number;
	    rank5Count: number;
	    rank4Count: number;
	    rank3Count: number;
	    rank2Count: number;
	    rank5Rate: number;
	    rank4Rate: number;
	    rank3Rate: number;
	    rank2Rate: number;
	    rank5Avg: number;
	    rank5UpAvg: number;
	    missingCount: number;
	    missingRate: number;
	    mysteryBox?: MysteryBoxStats;
	
	    static createFrom(source: any = {}) {
	        return new PoolInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bannerPeriods = this.convertValues(source["bannerPeriods"], BannerPeriod);
	        this.activeBanners = this.convertValues(source["activeBanners"], BannerPeriod);
	        this.latestPull = source["latestPull"];
	        this.pity = this.convertValues(source["pity"], PityOverview);
	        this.rank5Spent = source["rank5Spent"];
	        this.expiredPity = source["expiredPity"];
	        this.pendingPity = source["pendingPity"];
	        this.unknownRankCount = source["unknownRankCount"];
	        this.targetAttempts = source["targetAttempts"];
	        this.targetWins = source["targetWins"];
	        this.unknownOutcomes = source["unknownOutcomes"];
	        this.beforeSelectorCount = source["beforeSelectorCount"];
	        this.pityEstimated = source["pityEstimated"];
	        this.starterUncertain = source["starterUncertain"];
	        this.storedCount = source["storedCount"];
	        this.recordList = this.convertValues(source["recordList"], DisplayRecord);
	        this.totalCount = source["totalCount"];
	        this.rank5Count = source["rank5Count"];
	        this.rank4Count = source["rank4Count"];
	        this.rank3Count = source["rank3Count"];
	        this.rank2Count = source["rank2Count"];
	        this.rank5Rate = source["rank5Rate"];
	        this.rank4Rate = source["rank4Rate"];
	        this.rank3Rate = source["rank3Rate"];
	        this.rank2Rate = source["rank2Rate"];
	        this.rank5Avg = source["rank5Avg"];
	        this.rank5UpAvg = source["rank5UpAvg"];
	        this.missingCount = source["missingCount"];
	        this.missingRate = source["missingRate"];
	        this.mysteryBox = this.convertValues(source["mysteryBox"], MysteryBoxStats);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PoolNavigationItem {
	    poolType: number;
	    unused: boolean;
	    nextChange?: number;
	
	    static createFrom(source: any = {}) {
	        return new PoolNavigationItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.poolType = source["poolType"];
	        this.unused = source["unused"];
	        this.nextChange = source["nextChange"];
	    }
	}
	export class RecordedPull {
	    id: string;
	    itemId: number;
	    name: string;
	    rank: number;
	    dropTier?: number;
	    bannerId: number;
	    bannerName: string;
	    timestamp: number;
	
	    static createFrom(source: any = {}) {
	        return new RecordedPull(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.itemId = source["itemId"];
	        this.name = source["name"];
	        this.rank = source["rank"];
	        this.dropTier = source["dropTier"];
	        this.bannerId = source["bannerId"];
	        this.bannerName = source["bannerName"];
	        this.timestamp = source["timestamp"];
	    }
	}
	export class RecordedPullPage {
	    records: RecordedPull[];
	    total: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new RecordedPullPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.records = this.convertValues(source["records"], RecordedPull);
	        this.total = source["total"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UserListEntry {
	    id: number;
	    uid: string;
	    server: string;
	    nickname: string;
	
	    static createFrom(source: any = {}) {
	        return new UserListEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.uid = source["uid"];
	        this.server = source["server"];
	        this.nickname = source["nickname"];
	    }
	}

}

export namespace service {
	
	export class CaptureSecurityStatus {
	    Active: boolean;
	    Certificate?: util.CaptureCertificate;
	    Hosts: string[];
	
	    static createFrom(source: any = {}) {
	        return new CaptureSecurityStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Active = source["Active"];
	        this.Certificate = this.convertValues(source["Certificate"], util.CaptureCertificate);
	        this.Hosts = source["Hosts"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HistoryCheck {
	    checkedAt: number;
	    addedCount: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.checkedAt = source["checkedAt"];
	        this.addedCount = source["addedCount"];
	    }
	}

}

export namespace util {
	
	export class CaptureCertificate {
	    Directory: string;
	    Name: string;
	    Thumbprint: string;
	    Trusted: boolean;
	    Legacy: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CaptureCertificate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Directory = source["Directory"];
	        this.Name = source["Name"];
	        this.Thumbprint = source["Thumbprint"];
	        this.Trusted = source["Trusted"];
	        this.Legacy = source["Legacy"];
	    }
	}

}

