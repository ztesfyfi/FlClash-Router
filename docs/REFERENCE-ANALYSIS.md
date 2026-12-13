# 竞品架构调研与 FlClash-Router 技术路线

调研日期：2026-12-13

本文基于公开仓库、README、构建文件、服务脚本、LuCI 页面和防火墙模板。目标是借鉴架构和已验证的设计，不复制第三方代码。

## 1. 结论

FlClash-Router 继续保留 FlClash Go Core，不改成直接调用独立 Mihomo 二进制。项目应演进为四层：

1. **Core Adapter**：管理 FlClash Core 进程及其 Unix-socket IPC；处理配置加载、核心事件和健康状态。
2. **Control Plane**：Go 管理 API、配置/订阅/配置校验/备份、任务队列、权限与审计。
3. **Network Plane**：独立的网络接管模块，负责 TUN 或 TPROXY、策略路由、nftables、DNS 劫持、接口/客户端绕过和回滚。
4. **UI / OpenWrt Integration**：独立 Web UI；LuCI 只提供入口与必要的系统权限/状态集成。procd 管理服务。

不要让订阅管理、核心生命周期和防火墙规则生成混在同一个 HTTP handler 或 init 脚本中。

## 2. 项目逐项分析

### 2.1 SSClash-Go — 产品能力和整体架构参考

仓库：https://github.com/zerolabnet/SSClash-Go

公开 README 描述了单体守护进程、内嵌 Web UI、Mihomo 核心管理、配置预检、热重载、原生 nftables/iptables、防火墙与策略路由、认证/CSRF/TLS、OpenWrt 安装等能力。

**重要限制：该仓库没有公开 Go daemon 源码。其 LICENSE 明确说明源代码在私有仓库，发布的二进制受专有许可限制，并限制修改、衍生和逆向工程。** 因此我们只参考公开文档描述的产品分层和功能，不反编译、不复制二进制、不移植其代码，也不把它称为已完成的源码审计。

可借鉴的产品设计：
- 单一后台服务负责核心生命周期、Web API 和系统网络配置。
- 安全默认值：首次设置管理员密码、会话签名、CSRF 防护；Web UI 可绑定指定 LAN 地址。
- 核心更新与管理程序更新分离。
- 先验证配置，再替换/重载运行配置。
- 防火墙规则采用事务式批量应用，并只管理本程序自己的表/规则。
- 为 OpenWrt、Linux、Keenetic 做平台适配，而不是假设所有 Linux 路由环境相同。

不能直接采用：
- 它管理的是 Mihomo 可执行文件与 Mihomo REST API；FlClash Core 当前由专用 IPC host adapter 管理。
- 其路由规则、端口、mark、table 和目录布局不能直接照搬。
- 其闭源 daemon 的实现细节不可审计。

### 2.2 Nikki — OpenWrt 系统集成和防火墙参考

仓库：https://github.com/nikkinikki-org/OpenWrt-nikki

公开仓库包含 OpenWrt package Makefile、procd init、UCI 配置、LuCI 页面、rpcd ACL、ucode hijack 模板、nftables 数据和脚本，适合做真实的代码级研究。

观察到的设计：
- 将核心包 nikki 与 LuCI 前端包 luci-app-nikki 分离。
- 使用 procd 管理后台服务，并将运行参数、资源限制、环境变量、日志、启动延迟等放在 UCI 配置中。
- 用 fw4 include/hook 让规则跟随防火墙重载，而不是只在启动时执行一次 nft 命令。
- 将代理规则组织在独立的 table inet nikki 中；通过 ucode 模板读取 UCI、接口状态、核心配置，再生成 nftables 规则。
- 明确区分 TCP/UDP 代理模式、IPv4/IPv6、DNS 劫持、LAN 入口接口、路由器自身流量和客户端访问控制。
- LuCI 页面通过 rpcd/ubus 工具层调用服务，而不是让浏览器直接执行 shell 命令。

对 FlClash-Router 的采用建议：
- 采用 flclash-router 核心包 + luci-app-flclash-router 管理入口的包结构。
- 引入 UCI 配置作为 OpenWrt 平台参数的持久化来源。
- 建立 fw4 include 机制，支持 fw4 reload 后重建本程序规则。
- 使用独立 nft table（例如 inet flclash），只清理本程序拥有的规则。
- 用 ucode/rpcd ACL 连接 LuCI 和 Go 服务；所有变更必须由后端校验。
- 把 LAN 客户端访问控制、路由器自身流量、DNS 劫持和 IPv6 作为独立选项设计。

### 2.3 OpenClash — 订阅、配置生命周期和运维参考

仓库：https://github.com/vernesong/OpenClash

公开仓库有 Lua CBI 页面、Shell/Ruby 工具、配置文件和架构文档。它将 UCI 配置、订阅文件、运行配置、覆写模块、自定义规则、核心文件和 Dashboard 资源分开放置。

观察到的设计：
- 订阅源、订阅别名、启用状态、更新周期/时间、模板等信息独立管理。
- 原始订阅配置与生成后的运行配置分离。
- YAML 修改按用途拆分为多个步骤/脚本，减少单个处理器的职责。
- 核心更新、Geo 数据更新、配置更新、日志和诊断分别管理。
- 提供配置编辑、覆写、规则提供者、代理提供者、日志和诊断入口。

对 FlClash-Router 的采用建议：
- 订阅元数据、原始配置、生成配置、运行配置分开保存。
- 更新采用临时文件下载、校验、配置验证、原子替换；失败保留上一个可用配置。
- 支持多个订阅、手动 YAML、备份/恢复、更新计划和更新日志。
- 将订阅解析与核心运行配置生成分离，避免用户编辑被下次更新覆盖。
- 先做只读配置解析和错误定位，再做可视化规则编辑器。

### 2.4 Clashoo — 现代 LuCI 交互与双内核产品设计参考

仓库：https://github.com/kenzok8/openwrt-clashoo

公开 README 和仓库结构显示其采用 Mihomo + sing-box 双内核，提供概览、配置、系统设置等 LuCI 页面，并将内核包与 LuCI 包分开构建。其发布流程同时提供 IPK 与 APK 架构包。

对 FlClash-Router 的采用建议：
- 学习其状态总览、健康检查、组件更新和较新的 LuCI 页面组织方式。
- 不做双内核：本项目明确以 FlClash Core 为核心，避免扩大维护面。
- 参考其对 OpenWrt 24.10 IPK 与较新 APK 包格式的分别构建方式，但包架构必须从目标固件 SDK/feeds 确认，不能仅凭 GOARCH 推断。

## 3. 方案比较

| 能力 | SSClash-Go（公开文档） | Nikki（公开源码） | OpenClash（公开源码） | FlClash-Router 目标 |
|---|---|---|---|---|
| Go 后台 + 内嵌 UI | 是 | 否 | 否 | Go 后台 + 独立 Web |
| LuCI 集成 | 不要求 LuCI | 是 | 是 | LuCI 入口 + Web |
| procd | OpenWrt 安装支持 | 是 | 是 | 是 |
| 订阅管理 | 是 | 是 | 是 | 是 |
| 原始/运行配置分离 | 有配置工作流 | 有 profile/run | 有 | 是 |
| nftables/策略路由 | 文档说明支持 | 可审查源码 | 可审查脚本 | 独立 Network Plane |
| 多内核 | Mihomo 管理 | Mihomo | 多 Core 类型 | 只保留 FlClash Core |
| 内部实现可审计 | 否（闭源分发） | 是 | 是 | 自有实现 |

## 4. FlClash-Router 的关键技术决策

### 4.1 Core 不等于网络接管

当前阶段已实现 FlClash Core 的进程启动、IPC 初始化和基础管理 API，但这不等于路由器透明代理已经工作。

网络接管必须独立实现并经过故障回滚测试。不要在没有确认流量路径前就打开 LAN 劫持。

### 4.2 TUN 与 TPROXY 分阶段

优先研究并验证 FlClash Core 所带 Mihomo 子模块在目标 Linux/ImmortalWrt 上的原生 TUN 能力：如果核心进程可直接创建 TUN 设备并具备所需权限，可能无需桌面/Android 式 FD 交接。不能预设一定需要 TUN FD handoff。

TPROXY 路线则需要：
- 核心配置中有匹配的 TPROXY inbound/listener；
- nftables 将选定流量送入 listener；
- ip rule / ip route 配合 fwmark 和本地路由表；
- DNS、回环、保留地址、路由器自身流量及 IPv6 分流策略；
- fw4 reload、服务 stop/restart 和异常退出时可靠清理/恢复。

先在隔离测试环境完成 TUN 与 TPROXY 可行性验证，再决定默认模式；不要一开始同时实现所有模式。

### 4.3 防火墙安全原则

- 只操作专属 nft table/chain/set，不 flush 整个 fw4 ruleset。
- 生成规则先做语法检查，再通过 nft 批量事务提交。
- 启用代理前保存可回滚状态；应用失败必须恢复旧状态。
- stop、崩溃、升级和卸载路径都要清理 mark、ip rule、ip route、nft table。
- fw4 reload 后由 include hook 幂等重建。
- 管理端口默认仅本机；启用 LAN 管理必须有身份认证、CSRF 防护和 ACL。
- IPv6 不能默默漏代理；默认行为必须明确（代理、直连或阻断）。

### 4.4 配置和订阅安全原则

- 下载到临时文件，限制响应大小和超时。
- 不把订阅 URL、代理密码或 secret 写入普通日志。
- YAML 解析、核心验证通过后才原子替换运行配置。
- 更新失败保留旧配置和旧运行实例。
- 配置编辑与订阅源分离；用户覆写项单独存储。
- 提供备份/恢复和最近一次成功配置回滚。

## 5. 建议实施路线

### Phase 1 — 当前骨架稳定化
- 确认 host adapter 与 pinned FlClash Core 的 IPC 方法、错误处理、退出清理。
- 确认 IPK 包内容、架构命名、procd 服务和实际目标固件 ABI。
- 增加构建并发控制、基础单元测试和安装/卸载检查。
- 继续默认只监听 localhost，不启用透明代理。

### Phase 2 — 控制面和管理安全
- 增加 UCI 配置、Web UI 登录、会话、CSRF、API 权限。
- 完善 Core 状态、日志/事件、流量统计、配置读写/验证/备份。
- 加入 LuCI 菜单入口和 rpcd ACL。
- 增加配置 schema 和 API 版本。

### Phase 3 — 订阅与配置管理
- 多订阅、重命名、启停、手动更新/定时更新。
- 原始配置/生成配置/运行配置分离。
- 订阅更新原子化、失败回滚、节点/代理组只读展示。
- 核心支持范围内的策略组切换和健康状态。

### Phase 4 — 网络接管实验
- 建立网络状态检测和冲突检查。
- 首先完成单一模式的实验性实现（优先评估 TUN 原生能力）。
- 再实现 nftables/fw4 hook、策略路由、DNS、LAN 客户端选择和 IPv6。
- 增加 kill switch 作为可选功能，并确保停止/故障回滚不会断开管理访问。

### Phase 5 — 完整路由器功能
- TPROXY/混合模式（仅在确有需要且验证通过后）。
- 规则集/Geo 数据管理、访问控制、诊断、定时任务。
- 适配 ImmortalWrt 不同版本的 IPK/APK、设备架构和内核能力。
- 做真实设备长时间运行、重启、升级、断网恢复和卸载测试。

## 6. 近期开发顺序

下一轮不应立即写一整套 nftables。推荐顺序：

1. 稳定 Phase 1 构建与服务管理。
2. 建立 UCI 数据模型、认证和 API 权限边界。
3. 完成订阅/配置管理的数据结构和后端。
4. 在目标固件上单独验证 FlClash Core 的 TUN 创建能力。
5. 根据验证结果实现一个最小、可回滚的网络接管模式。

## 7. 上游参考

- SSClash-Go（仅公开文档/安装包，闭源）：https://github.com/zerolabnet/SSClash-Go
- Nikki（OpenWrt 源码）：https://github.com/nikkinikki-org/OpenWrt-nikki
- OpenClash（OpenWrt 源码）：https://github.com/vernesong/OpenClash
- Clashoo（OpenWrt 源码）：https://github.com/kenzok8/openwrt-clashoo
- FlClash 上游：https://github.com/concord-net/FlClash
