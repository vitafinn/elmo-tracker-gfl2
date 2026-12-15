# Elmo Tracker — 少女前线 2：追放抽卡记录工具

Elmo Tracker 是《少女前线 2：追放》（Girls’ Frontline 2: Exilium，GFL2 / GF2）的 Windows 抽卡记录工具。导入采购历史后，可以查看卡池保底、人形与武器的获取抽数，以及各赛季的外观奖励。

**[下载 Windows x64 版](https://github.com/vitafinn/elmo-tracker-gfl2/releases/latest)** · [所有版本](https://github.com/vitafinn/elmo-tracker-gfl2/releases) · [English](../README.md) · [反馈问题](https://github.com/vitafinn/elmo-tracker-gfl2/issues)

在 **Assets**（发布附件）中选择名为 `ElmoTracker-<version>-windows-x64.zip` 的 Windows 压缩包。

![定向采购总览与头像记录，显示当前保底和最近五次出金](images/overview.png)

*下方演示均使用虚构账号和抽卡记录。点击各项展开截图。*

<details>
<summary>同一组记录，三种浏览方式</summary>

卡片把奖励、日期和出金抽数放在一起。

![卡片把奖励、日期和出金抽数放在一起](images/history-cards.png)

列表按列对齐日期、结果和抽数，方便逐条比较。

![列表按列对齐日期、结果和抽数，方便逐条比较](images/history-list.png)

网格把抽数标在头像上。点击网格旁的尺寸按钮，可以调整头像大小或隐藏名称。

![网格把抽数标在头像上](images/history-grid.png)

可直接跳页，也可以调整每页显示的记录数。

![可直接跳页，也可以调整每页显示的记录数](images/history-pages.png)

</details>

<details>
<summary>这次获得玛绮朵为什么花了 123 抽</summary>

前 64 抽歪出了琼玖，接下来 59 抽获得玛绮朵。这次获得玛绮朵共花了 123 抽。

![前 64 抽歪出了琼玖，接下来 59 抽获得玛绮朵](images/copy-costs.png)

第一次获得玛绮朵用了 67 抽，第二次用了 123 抽，合计 190 抽。图中可以看到这个总数在获得两次玛绮朵所需的抽数分布中处于什么位置。

![对照参考图表查看培养目标的花费](images/luck-comparison.png)

出金分布分别统计每次五星。上面两次出金分别计入 61–70 抽和 51–60 抽。

![出金分布分别统计每次五星](images/pull-distribution.png)

</details>

<details>
<summary>核对常规采购结果，对比各期卡池</summary>

在详细视图中按自选目标展开统计。图中两次命中、两次歪卡，胜率为 50%。其余五次出金不计入胜率。

![在详细视图中展开自选目标统计，分目标查看命中、歪卡和保底次数](images/standard.png)

选择当时定向的人形或武器。记不清时可以保留未知。

![选择当时定向的人形或武器](images/review.png)

第 18 抽获得托洛洛，用掉首次保底。更换目标后又抽了 23 次，获得琼玖。两段记录都计入独家采购的 50 抽上限。

![提前出金会用掉首次保底](images/exclusive.png)

比较自选或重逢采购的各个期次，再点开某一期查看记录。

![比较自选或重逢采购的各个期次，再点开某一期查看记录](images/custom-periods.png)

</details>

<details>
<summary>查看神秘箱与外观奖励</summary>

查看每次获得佩里缇亚的日期及间隔抽数。

![查看每次获得佩里缇亚的日期及间隔抽数](images/mystery-box.png)

这三次获得佩里缇亚，前后分别间隔 151 抽和 225 抽。还可以比较最近 100 抽、500 抽和全部记录的掉落率。

![佩里缇亚的掉落率、间隔抽数和月度记录](images/mystery-box-stats.png)

展开赛季即可查看主外观和沿途获得的奖励。

![展开赛季即可查看主外观和沿途获得的奖励](images/outfit-history.png)

</details>

<details>
<summary>调整外观，了解导入入口</summary>

预览配色、间距和头像设置后再应用。

![预览配色、间距和头像设置后再应用](images/appearance.png)

使用游戏 UID 开始导入。示例中的输入框为空。

![使用游戏 UID 开始导入](images/import-records.png)

</details>

## 快速开始

1. 将 ZIP 解压到可写的文件夹，再运行 `ElmoTracker.exe`。程序未签名，Windows 可能会显示 Microsoft Defender SmartScreen 提示。可对照同一发布版本中的 `SHA256SUMS.txt` 核对 ZIP 的 SHA-256。
2. 打开 **Windows 游戏客户端**并登录。Elmo Tracker 需要 **Windows x64**，已提供 Darkwinter 和 Haoplay（全球、亚洲、日本、韩国）的导入方式。各区服的实机测试尚未全部完成。国服客户端暂不支持。

如果缺少 WebView2，软件会提示下载并运行微软安装程序，此过程需要联网。[手动下载 WebView2](https://developer.microsoft.com/en-us/microsoft-edge/webview2/)

### 导入记录

1. 在 Elmo Tracker 中点击**更新抽卡记录**，选择**我的游戏 UID**，输入游戏个人资料中的数字 UID。
2. 点击**连接游戏历史**。如果出现设置页面，请先阅读说明，再点击**继续，打开 Windows 提示**。抓取会临时使用本地 HTTPS 代理，并请求在当前 Windows 用户下信任本地根证书。对照软件与 Windows 提示中的证书名称和指纹，核对指纹时可忽略空格。只有两项都一致且你愿意允许抓取时，才选择**是**；否则选择**否**。
3. 在游戏中打开进行中的卡池 → **详情** → 侧边的**访问记录**。如已打开，请关闭后重新打开。无需抽卡或购买。
4. 返回 Elmo Tracker。连接就绪后会自动打开**核对账号**。核对 UID 和区服后，勾选**我已核对 UID 和区服。** 然后点击**确认并导入**。导入完成后，点击**查看统计**。

Darkwinter 玩家也可选择 **Darkwinter 网页商店登录（仅 Darkwinter）**。请在网页商店和游戏中登录同一账号，等软件显示**已获取网页商店 UID**后，再打开游戏内的访问记录。软件从两处分别获取 UID 和历史记录，需要你自行核对账号是否一致。

以后导入时，再次选择**更新抽卡记录**。导入成功后，同一 UID 和区服可在抓取后的五分钟内复用连接。连接过期或程序重启后，请重新连接。已保存的历史仍可离线查看。Elmo 会忽略旧版连接文件，仅使用游戏日志定位本地数据表。

- **账号不一致**表示本次连接与当前查看的账号不同。可以重新连接当前 UID，或在另一账号已有历史时切换过去。导入前请核对 UID 和区服。
- **未发现新记录**表示检查已完成，没有可添加的记录。已保存的历史仍可查看。

**证书与隐私。** 导入成功后，软件默认移除证书信任。如果取消操作或导入失败，请在**抓取设置**中选择**移除证书信任**。如果先进入了账号核对页面，可点击**重新连接游戏记录**进入抓取设置。恢复代理设置和反馈问题时需保护的信息，见[抓取、隐私与故障排查指南（英文）](GUIDE.md#capture-privacy-and-troubleshooting)。

**更新版本。** 关闭 Elmo Tracker，备份 `ElmoBeacon.db`，再替换原程序文件夹中的 `ElmoTracker.exe`。

## 查看历史与统计

**查找记录。** 选择某一期卡池，或在当前账号下跨卡池搜索。可以按日期、稀有度和结果筛选。导出 CSV 时包含所有符合条件的记录。筛选不会改变保底计数。

**切换视图。** 默认使用卡片。列表、卡片和网格分别记住每页的记录数，可选 25、50、100 或 200 条。可以在长列表顶部或底部跳页，也可以点击“加载更多”，在当前记录下方继续浏览。人形头像和武器图标支持离线查看，缺少图片时会保留名称或物品编号。

**核对五星结果。** 常规采购中，填写当时定向的人形或武器，Elmo 会结合前后记录判断是否命中、歪卡或触发保底。50/50 胜率只统计可以确认的非保底结果。自选和重逢采购可直接选择记得的结果。记不清时可以保留未知。复核只影响 Elmo 中的记录。

**调整复核按钮。** 在“设置 → 外观 → 复核按钮”中可选“始终显示”“仅在结果未确定时显示”（默认）或“隐藏”。即使隐藏了按钮，仍可在详情中复核符合条件的记录。

**查看采购进度。** 初始采购和独家采购分别累计，均限 50 抽，最迟在第 50 抽获得首个五星人形。独家采购每次出金都会获得当时选定的人形。自选和重逢采购各期的保底在当期结束后失效。“托洛洛 β”等历史标记用于识别当期卡池，不影响保底。

**备份记录。** 更换电脑或恢复数据前，可在“设置 → 数据”中导出 JSON 备份并妥善保管。恢复单个账号时，只会替换同一区服下相同 UID 的记录，找不到对应账号时会新增。恢复完整备份会在确认后替换全部本地账号和历史。

[详细指南（英文）](GUIDE.md#banner-targets-and-history) · [备份和迁移（英文）](GUIDE.md#backups-and-transfers)

## 维护与致谢

Elmo Tracker 是 [ElmoBeacon](https://github.com/MatchaCabin/ElmoBeacon) 的独立维护分支，专注于可靠导入、易读的统计和游戏兼容性。软件提供简体中文、繁体中文、英文、日文和韩文界面。

原始代码及版权声明按 [GPL v3 许可证](../LICENSE)保留，发布版本提供对应源码。图表作者为一棵平衡树，英文翻译为 DiggusDBickus。人形头像和武器图标取自 [Dandegate](https://dandegate.net/) 和 [MccWiki](https://gf2.mcc.wiki/)，并做了裁切和缩放。游戏名称及素材归各自权利人所有，不适用代码的 GPL 许可。

[构建说明（英文）](GUIDE.md#develop-and-build) · [安全说明（英文）](../SECURITY.md)
