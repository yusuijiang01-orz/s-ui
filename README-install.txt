S-UI 流量保护版（Linux amd64）
================================

基于官方 S-UI v1.6.10 源码构建，版本标记为 1.6.10-traffic-guard.12。默认统计所选网卡的 RX + TX，按十进制 GB 显示。
默认周期总量 500 GB、400 GB 后代理上下行各限 10 Mbps、490 GB 后停止代理会话。
流量保护默认关闭；启用后从启用时开始累计，第一次启用不会自动补回此前已用流量。
设置页提供独立的 SSL 证书管理标签，可查看证书有效期、申请或立即续签证书，并管理 acme.sh 自动续签。

Debian / Ubuntu / CentOS 原生安装
------------------
在支持 systemd 的 x86_64 Linux VPS 上，以 root 执行一行命令即可全新安装或升级（自动下载并校验版本包）：

   curl -fsSL https://raw.githubusercontent.com/yusuijiang01-orz/s-ui/main/install.sh | bash

全新安装会创建 `/usr/local/s-ui`、安装并启用 `s-ui.service`，启动后生成随机管理员密码并显示面板地址。请保存密码。流量保护默认关闭。证书和首次使用时安装的 acme.sh 文件会存放在 `/usr/local/s-ui` 下的可写目录。

升级已有标准原生安装时，会先备份 `/usr/local/s-ui` 到 `/root/s-ui-backups`，保留数据库、设置和证书；迁移或启动失败会恢复程序目录。

如果 VPS 没有 curl，可先安装 curl，或使用 wget 下载这份 install.sh 后执行。

也可以手动上传本压缩包并安装：

1. 将本压缩包上传到服务器并解压。
2. 以 root 执行：

   cd 解压目录
   bash install-traffic-guard.sh

手动安装包同样支持全新安装或升级。全新安装仅在 `/usr/local/s-ui` 不存在或为空，且系统中不存在 `s-ui.service` 时执行；检测到不完整或未知安装布局会停止，避免覆盖已有数据。

安装后
------
登录 S-UI 面板，在侧边栏打开“流量管理”，启用流量保护并选择网卡（auto 表示默认路由网卡），
调整总量、限速/停止阈值和重置计划，然后保存。自定义 Cron 按面板设置的时区执行。
比较服务商账单时，请记得面板统计的是该网卡收发之和；服务商的计费口径可能不同。

S-UI 常规路由 TCP/UDP 与 TUN 代理流量会被限速/停止；管理面板、订阅服务与 SSH 不受影响。
限速值按每个方向分别计算，因此 10 Mbps 表示下载最多 10 Mbps、上传最多 10 Mbps。

恢复
----
备份位于 /root/s-ui-backups/s-ui-before-traffic-guard-*.tar.gz。
停止 s-ui.service 后，以 root 在服务器执行：

   tar -xzf /root/s-ui-backups/对应备份文件.tar.gz -C /
   systemctl start s-ui.service
