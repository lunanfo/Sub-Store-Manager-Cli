# Sub-Store-Manager-Cli

[English](./README.md) | 简体中文

用于管理 [Sub-Store](https://github.com/sub-store-org/Sub-Store) 前后端服务的命令行工具。由于该工具基于 [Docker](https://www.docker.com/)，您需要先安装 Docker。


# 安装

您可以通过运行以下命令来安装这个工具：

```bash
curl -sSL https://raw.githubusercontent.com/lunanfo/Sub-Store-Manager-Cli/master/.github/install.sh | bash
```

或者您可以下载 [Release 文件](https://github.com/lunanfo/Sub-Store-Manager-Cli/releases)，并手动配置环境变量和程序名称。


# 使用方法

如果您正在使用脚本安装则可以直接执行以下命令。如果您正在进行手动安装，请确保每个命令中的程序名称匹配你的可执行文件名。

### new

创建一个新的 Sub-Store Docker 容器并运行，如果镜像不存在将自动构建。

```bash
ssm new
```

该命令支持以下 `flag`：

- `--interface` 或 `-i` ：当您传递 `-i` 标志时，将创建前端容器而不是后端容器。默认行为是创建一个后端容器。
 
- `--name` 或 `-n` ：容器的唯一名称，默认名称为 `ssm-backend`，如果您传递了 `-i` 标志来创建一个前端容器，则默认名称为 `ssm-frontend`。此名称将用于管理持久化数据，只要不手动删除该名称的持久化数据，或者使用 `ssm delete -c` 标志执行删除操作，无论是如何删除/重建容器，只要使用此名称都可以访问该数据。

- `--version` 或 `-v` ：指定版本字符串（后端对应 [Sub-Store Release](https://github.com/sub-store-org/Sub-Store/releases)，传递 `-i` 创建前端时对应 [Sub-Store-Front-End Release](https://github.com/sub-store-org/Sub-Store-Front-End/releases)），默认获取最新版本。

- `--port` 或 `-p` ：指定端口映射，默认为 `3000`，且必须可用，如果您传递了 `-i` 标志来创建一个前端容器，则默认端口为 `80`。如果你想使用域名访问服务，则需要使用反向代理工具（如 Nginx 或 Caddy）手动代理该端口。

- `--network` ：指定一个 docker network，作用等同于 `docker run` 中的 `--network`。不指定时使用 Docker 默认 bridge 网络；指定时若网络存在则加入该自定义 bridge 网络，若不存在则创建并加入。

- `--private` ：将容器绑定到 `127.0.0.1` 而不是 `0.0.0.0`。后端容器默认开启（后端没有鉴权），前端容器默认关闭；
  可用 `--private` 或 `--private=false` 显式覆盖。只影响新建容器，`ssm update` 默认保持原容器的绑定不变。

- `--backend-path` 或 `-b` ：指定后端环境变量 `SUB_STORE_FRONTEND_BACKEND_PATH`（仅后端容器生效，非 `/` 时同时自动开启 `SUB_STORE_BACKEND_PREFIX=true`）。不指定时会自动生成一个 20 位随机安全路径（如 `/a3f9c281b4e07d6512f8`）；若不想改变原有路径，可传入 `/`；也可传入自定义路径。可通过 `ssm ls` 随时查看当前容器的 `Path`。

- `--env` 或 `-e` ：设置额外的容器环境变量（格式 `KEY=VALUE`，可多次传入），例如 `-e SUB_STORE_CORS_ALLOWED_ORIGINS=https://substore.example.com`。


### update

更新一个 Sub-Store Docker 容器，确保镜像已经存在且正在运行。

```bash
ssm update
```

该命令支持以下 `flag`：

- `--name` 或 `-n` ：一个正在运行的容器名称，默认名称为 `ssm-backend`。

- `--version` 或 `-v` ：目标版本字符串（后端对应 [Sub-Store Release](https://github.com/sub-store-org/Sub-Store/releases)，前端对应 [Sub-Store-Front-End Release](https://github.com/sub-store-org/Sub-Store-Front-End/releases)），默认获取最新版本。

- `--network` ：可选，更新时显式修改容器连接的 Docker 网络（不指定时自动保留原容器网络；传入 `bridge` 或 `""` 可恢复默认桥接网络）。

- `--private` ：可选，更新时通过 `--private`（`127.0.0.1`）或 `--private=false`（`0.0.0.0`）显式修改绑定地址；不指定时保持原容器绑定不变。

- `--backend-path` 或 `-b` ：设置或覆盖后端环境变量 `SUB_STORE_FRONTEND_BACKEND_PATH`。不指定时自动继承旧容器已有的路径（若旧容器未设置，则自动生成随机路径）；传入 `auto` 可重新生成随机路径；传入 `/` 可设为根路径。即使当前已是目标版本，修改配置也会直接重建容器生效。

- `--env` 或 `-e` ：新增、覆盖或删除容器环境变量（格式 `KEY=VALUE`，传 `KEY=` 可删除该变量，可多次传入）。不指定时自动继承旧容器已有的自定义环境变量。


### start

启动一个未在运行的 Sub-Store Docker 容器，默认名称为 `ssm-backend`。

> 基本等价于 `docker start <name>`.

```bash
ssm start <name>
```


### stop

停止一个正在运行的 Sub-Store Docker 容器，默认名称为 `ssm-backend`。

> 基本等价于 `docker stop <name>`.

```bash
ssm stop <name>
```


### delete

删除一个 Sub-Store Docker 容器，默认名称为 `ssm-backend`。

> 基本等价于 `docker rm -f <name>`.

```bash
ssm delete <name>
```

该命令支持以下 `flag`：
 
- `--clear` 或 `-c` : 同时删除容器的持久化数据。如果删除的为前端镜像，则 `-c` 标志将被忽略，因为前端镜像没有持久化数据。


### list

列出所有 Sub-Store Docker 容器（包含后端 `Path` 列）。

> 基本等价于 `docker ps -a` 并过滤以 `ssm` 镜像启动的容器。

```bash
ssm ls
```

该命令支持以下 `flag`：

- `--env` 或 `-e` ：展开显示各容器的自定义环境变量（包含 `SUB_STORE_FRONTEND_BACKEND_PATH`、`SUB_STORE_CORS_ALLOWED_ORIGINS` 白名单列表等）。


### version

查看当前 Sub-Store-Manager-Cli 的版本。

```bash
ssm version
```


# 卸载

如果您使用脚本安装则可以直接执行以下命令。如果您使用手动安装，请手动移除您的可执行文件。

```bash
rm -rf /usr/local/bin/ssm
```

如果您想同时删除持久化数据，可以执行以下命令：

```bash
rm -rf ~/.ssm
```


# License
GPL-3.0 License
