# Elmo Tracker — 少女前线 2：追放抽卡记录工具

《少女前线 2：追放》（Girls’ Frontline 2: Exilium，GFL2 / GF2）的 Windows 抽卡记录工具。导入采购（procurement）历史，查看保底、人形与武器副本花费，以及服装访问记录。

**[下载 Windows x64 版](https://github.com/vitafinn/elmo-tracker-gfl2/releases/latest)** · [所有版本](https://github.com/vitafinn/elmo-tracker-gfl2/releases) · [English](../README.md) · [反馈问题](https://github.com/vitafinn/elmo-tracker-gfl2/issues)

在 **Assets**（发布附件）中选择 `ElmoTracker-<版本号>-windows-x64.zip`。

![卡池总览，显示总抽数、当前保底、星级分布和抽卡记录](images/overview.png)

<details>
<summary>查看副本花费、运气图表和导入界面</summary>

![副本花费及关联未命中结果](images/copy-costs.png)

![与参考图表比较的运气估算](images/luck-comparison.png)

![内置抓取与导入](images/import-records.png)

</details>

## 安装

需要 **Windows x64** 和 **Windows 游戏客户端**。Elmo Tracker 内置抓取功能。

1. 将 Windows ZIP 解压到可写文件夹。
2. 运行 `ElmoTracker.exe`，按[导入记录](#导入记录)的步骤连接游戏内的访问记录。

**更新：** 关闭旧程序，备份 `ElmoBeacon.db`，将新 EXE 放进原程序文件夹。记录和设置会保留。

缺少 WebView2 时，软件会提示下载并运行微软安装程序，需要联网。只有自动安装失败时才需要[手动下载](https://developer.microsoft.com/en-us/microsoft-edge/webview2/)。

程序未签名。已实现 Darkwinter 和 Haoplay（全球、亚洲、日本、韩国）的导入路径，但各区服测试尚未完成。不支持国服客户端。

## 导入记录

1. 打开游戏并登录。
2. 在软件中选择“更新抽卡记录”，使用手动 UID 方式，填写游戏个人资料中的 UID。
3. 开始连接。如果出现设置页面，阅读简短说明并选择“继续，打开 Windows 提示”。核对提示中的证书名称与软件显示的一致，然后选择“是”允许抓取，或“否”取消。
4. 在游戏中打开正在进行的卡池 → 详情 → 侧边的“访问记录”。如果已经打开，请关闭后重新打开。无需抽卡或购买。
5. 返回 Elmo Tracker。连接成功后，软件会自动打开“核对账号”。核对 UID 和区服，勾选确认框，再选择“确认并导入”。导入完成后，选择“查看统计”。

Darkwinter 用户也可选择网页商店登录方式。按软件提示操作，等到 UID 抓取完成后再打开游戏访问记录。商店与游戏必须登录同一账号，软件无法自动核实两者是否一致。

以后仍然选择“更新抽卡记录”。可复用连接时，直接核对账号。如提示重新连接，请按设置步骤操作。请保持相同的 UID 和识别方式。

## 证书与本地数据

抓取临时使用本地 HTTPS 代理及受信任根证书。根证书会获得实际的安全权限，请先阅读设置说明再决定是否安装。默认在导入成功后移除信任，也可在“更新抽卡记录”的抓取设置中手动移除。若已进入账号核对，请先选择“重新连接游戏记录”。有效的已保存连接无需重新安装证书即可同步。

请保留软件文件夹。更新前关闭软件并备份 `ElmoBeacon.db`。不要公开数据库、连接配置、游戏日志或 `ca.key`（证书私钥）。软件会在证书设置中显示存放位置。

若异常退出后无法联网，请在 Windows 的网络代理设置中检查是否仍指向 `127.0.0.1:8899`，并恢复原设置。更多信息见[详细说明（英文）](GUIDE.md#capture-privacy-and-troubleshooting)。

## 查看统计

- 侧边栏默认隐藏未使用的卡池。可在“设置”中关闭“隐藏未使用的卡池”，或在侧边栏选择“显示所有卡池”。
- 在卡池记录中，从“五星”切换到“全部已记录抽卡”，可按奖励名称或物品编号查看所有已保存的结果，每页显示 50 条。
- 自选与重逢每期保底独立，到期失效；服装记录按赛季分组。
- 选择“查看副本与明细”可查看关联歪卡的花费，以及记录完整时的 V6R1、V6R6 等组合花费。
- 在自选或重逢卡池历史中，可对五星抽卡选择“核对标签”，查看或修正目标结果。此操作可选，不确定时选择“结果未知”。
- 统计来自导入记录，并非实时背包。运气数值为估算，缺失记录会影响统计。

## 维护与致谢

Elmo Tracker 是 [ElmoBeacon](https://github.com/MatchaCabin/ElmoBeacon) 的分支，以修复错误和游戏兼容问题为主，不计划增加新功能或定期更新。提供英文与中文界面。

保留原项目版权声明及 [GPL v3 许可证](../LICENSE)，发布包附带对应源码。图表作者：一棵平衡树；英文翻译：DiggusDBickus。游戏名称及素材归各自权利人所有。

[构建说明（英文）](GUIDE.md#develop-and-build)
