# 竞品架构调研与 FlClash-Router 技术路线

调研结论已根据内核决策更新：**FlClash-Router 选择原生 Mihomo 作为主内核**。FlClash Core 的 IPC 方案保留为历史调研，不再作为主线路线。

## 1. 参考项目与可借鉴方向

- **Nikki**（https://github.com/nikkinikki-org/OpenWrt-nikki）：重点参考 procd、UCI、fw4 include、独立 nft table、ucode、rpcd ACL 和 LuCI 集成。不要直接复制其规则或假设目标设备环境相同。
- **OpenClash**（https://github.com/vernesong/OpenClash）：参考订阅生命周期、原始配置/生成配置/运行配置分离、配置备份和失败回滚。
- **Clashoo**（https://github.com/kenzok8/openwrt-clashoo）：参考现代 LuCI 交互、内核包与 LuCI 包拆分，以及不同固件的 IPK/APK 构建差异。
- **SSClash-Go**（https://github.com/zerolabnet/SSClash-Go）：公开文档可参考产品分层、安全默认值和配置事务理念；其 daemon 源码闭源，不反编译、不复制、不声称完成源码审计。

## 2. 目标架构

1. **Engine**：原生 Mihomo 可执行文件，独立版本固定、独立构建和更新。
2. **Control Plane**：Go `routerd` 管理进程生命周期、配置验证、订阅、备份、任务和 API。
3. **Network Plane**：独立模块负责 TUN/TPROXY、nftables、策略路由、DNS、IPv6、设备绕过与故障回滚。
4. **UI / OpenWrt Integration**：独立 Web UI；LuCI 负责入口和系统状态集成；procd 管理服务。

## 3. 关键安全原则

- 默认管理 API 和 Mihomo Controller 只监听 localhost。
- LAN 管理必须先实现身份认证、CSRF 防护和 ACL。
- 防火墙只操作专属 nft table/chain，不 flush 整个 fw4 ruleset。
- nft 规则先校验，再通过事务批量提交；失败恢复旧状态。
- stop、崩溃、升级、卸载都必须清理本程序拥有的 nft 规则、mark、ip rule 和 ip route。
- fw4 reload 后通过 include hook 幂等重建规则。
- IPv6 行为必须明确，不能静默漏代理。
- 配置更新先写临时文件、调用 Mihomo `-t` 验证、再原子替换；失败保留旧配置和运行实例。
- 订阅源、原始配置、生成配置、运行配置分开存储。

## 4. 实施路线

### Phase 1 — 原生 Mihomo 稳定化
- 完成 Mihomo 固定版本的五架构构建验证。
- 检查 IPK 内容、依赖、架构命名和目标固件 ABI。
- 在真实设备验证安装、启动、停止、重启、配置校验和日志。
- 确认内存占用、启动时间、常驻稳定性。
- 保持透明代理和防火墙接管关闭。

### Phase 2 — 管理安全与 OpenWrt 集成
- UCI 配置、认证、会话、CSRF、API 权限。
- LuCI 菜单入口和 rpcd ACL。
- Mihomo 版本/健康状态、日志和流量 WebSocket 适配。
- 适配 IPK 与 APK 包格式。

### Phase 3 — 订阅与配置管理
- 多订阅、别名、启停、手动/定时更新。
- 原始配置、生成配置和运行配置分离。
- 配置验证、原子替换、备份和回滚。
- 代理、代理组和规则的只读展示及管理。

### Phase 4 — 网络接管实验
- 在目标固件先验证 Mihomo 原生 TUN 的设备创建能力、权限和路由行为。
- 再决定 TUN 或 TPROXY 的默认模式。
- 实现 fw4 hook、专属 nft table、策略路由、DNS、LAN 客户端选择和 IPv6。
- 完成 stop、崩溃、fw4 reload、配置失败时的回滚测试。

### Phase 5 — 完整路由器功能
- 诊断、规则集/Geo 数据管理、访问控制和定时任务。
- 多设备、多固件 ABI、长时间运行、重启、升级和卸载测试。

## 5. 当前明确不支持

当前代码只是 Mihomo 进程管理和配置校验骨架，**不等于透明代理路由器已经可用**。尚未实现 TUN 编排、TPROXY、nftables、策略路由、DNS 劫持、IPv6 接管、认证、LuCI 页面和真实设备验证。
