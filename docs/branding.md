# WuMode 品牌与资源

产品名称统一使用 **WuMode**。Logo 采用已确认的双 Z 叠合 W、紫蓝渐变与两颗纯色星芒。

## 资源

- 主资源：[wumode.svg](../apps/web/src/assets/wumode.svg)，纯矢量路径与 SVG 渐变，不依赖字体或内嵌位图。
- 浏览器图标：[favicon.svg](../apps/web/src/assets/favicon.svg)。
- 移动端书签：[apple-touch-icon.png](../apps/web/src/assets/apple-touch-icon.png)。
- 生产构建从 `apps/web/src/assets/` 复制品牌资源，侧栏与页面图标使用同一份定稿轮廓。原型中保留一份相同 SVG。旧文件名 `witchup.svg` 与 `witchup-hub.svg` 仍保留，以免破坏既有引用。

星芒保持纯色：左 `#45158B`，右 `#0055CC`。W 保留定稿中的柔和渐变与弧形叠层边界。勿增加斜向色块或拉伸比例。

## 名称与兼容

- npm 工作区使用 `@wumode/*`，根包名为 `wumode-hub`。
- CLI 主命令为 `wumode`；升级期间仍接受旧命令 `witchup` 与 `acb`。
- 外部 Agent skill 名称改为 `wumode`，使用 `WUMODE_CLI` 和 `WUMODE_PROFILE`；旧 `WITCHUP_*` 在升级期间继续可读。
- 新安装默认使用 WuMode 目录。已有 `%LOCALAPPDATA%/Programs/witchup`、`%LOCALAPPDATA%/witchup/data`、`.witchup` 与生产库名 `witchup` 继续原地使用，不自动搬移。
- 优先接受 `WUMODE_*`；仍接受旧 `WITCHUP_*` 与更早的 `ACB_*`。写入使用新名称。
- 协议写入 `WuMode-Version`、`X-WuMode-*` 和 `wumode-core://`；升级期间仍接受 `Witchup-Version`、`X-Witchup-*` 和 `witchup-core://`。
- 项目 slug 写入 `wumode` / `wumode-hub`；旧 slug `witchup` / `witchup-hub` 在升级期间仍匹配同一项目 UUID。
- 签名、设备绑定、项目 UUID、GitHub 仓库数字 ID、生产数据库名、已有 NAS 备份目录和已安装卷标记属于身份或持久化格式，不因显示名变更而改写。
- 仓库地址、历史证据路径和 `AI-Collaboration-Board-Docs/` 等既有源码目录保留原路径，以免破坏引用及证据可追溯性。归档标签 `witchup-legacy-final` 保持原名。
