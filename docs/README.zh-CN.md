# Elmo Tracker — 少女前线 2：追放抽卡记录工具

Elmo Tracker 是《少女前线 2：追放》（Girls’ Frontline 2: Exilium，GFL2 / GF2）的 Windows 抽卡记录工具。导入采购历史后，可以查看卡池保底、人形与武器的获取抽数，以及各赛季的外观奖励。

**[下载 Windows x64 版](https://github.com/vitafinn/elmo-tracker-gfl2/releases/latest)** · [所有版本](https://github.com/vitafinn/elmo-tracker-gfl2/releases) · [English](../README.md) · [反馈问题](https://github.com/vitafinn/elmo-tracker-gfl2/issues)

在 **Assets**（发布附件）中选择名为 `ElmoTracker-<version>-windows-x64.zip` 的 Windows 压缩包。

![示例总览，显示总抽数、当前保底、稀有度分布和抽卡历史](images/overview.png)

<details>
<summary>更多截图（示例数据）</summary>

![人形与专武的副本花费明细，显示获取各副本所用的抽数](images/copy-costs.png)

*人形及其专武的获取抽数，含已记录的歪卡花费。*

![培养目标对比图，V6R1 记录为 582 抽，参考中位数为 613 抽](images/luck-comparison.png)

*将人形和专武的培养花费与参考图表对比。*

![外观赛季总览和访问记录，主外观于第 8 次获得](images/outfit-history.png)

*按赛季查看已采购的外观奖励。*

![账号核对界面，显示示例账号标识和确认复选框](images/import-records.png)

*导入前核对账号，图中账号标识为虚构数据。*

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

以后导入时，再次选择**更新抽卡记录**。连接可复用时会直接打开**核对账号**。如果进入设置，请使用相同的 UID 和识别方式重新连接。

- **账号不一致**会同时显示已保存连接对应的账号和当前查看的账号。点击带有当前 UID 的**连接**按钮可重新连接。如果另一个账号已有保存的历史，也可以按其 UID 选择**切换到**。在 UID 菜单选择**忘记已保存的连接**可移除连接并保留抽卡历史。
- **未发现新记录**表示检查已完成，没有可添加的记录。已保存的历史仍可查看。

**证书与隐私。** 导入成功后，软件默认移除证书信任。如果取消操作或导入失败，请在**抓取设置**中选择**移除证书信任**。如果先进入了账号核对页面，可点击**重新连接游戏记录**进入抓取设置。恢复代理设置和反馈问题时需保护的信息，见[抓取、隐私与故障排查指南（英文）](GUIDE.md#capture-privacy-and-troubleshooting)。

**更新版本。** 关闭 Elmo Tracker，备份 `ElmoBeacon.db`，再替换原程序文件夹中的 `ElmoTracker.exe`。

## 查看历史与统计

- **卡池保底与抽卡历史。** 查看当前保底和五星结果，或切换到**全部已记录抽卡**，按奖励名称或物品编号搜索。自选与重逢采购每期独立计算保底，卡池结束后保底作废。
- **人形与专武花费。** 打开**查看副本与抽卡成本**，查看每个副本的抽数和此前歪卡的花费。记录足够时，还可查看 V6R1、V6R6 等组合花费。
- **出金抽数与运气。** 查看五星出得早还是晚，并将 V6R1 等培养目标的记录抽数与近似参考图表对比。
- **神秘箱。** 查看距离上次获得佩里缇亚的已记录抽数，展开副本日期和间隔，或按日期范围查看各奖励的记录和预估资源。
- **外观奖励。** 按赛季浏览已记录的奖励，查看主外观在第几次访问获得。

## 维护与致谢

Elmo Tracker 是 [ElmoBeacon](https://github.com/MatchaCabin/ElmoBeacon) 的独立维护分支，专注于可靠导入、易读的统计和游戏兼容性。软件提供英文和中文界面。

原始代码及版权声明按 [GPL v3 许可证](../LICENSE)保留，发布版本提供对应源码。图表作者为一棵平衡树，英文翻译为 DiggusDBickus。游戏名称及素材归各自权利人所有。

[构建说明（英文）](GUIDE.md#develop-and-build) · [安全说明（英文）](../SECURITY.md)
