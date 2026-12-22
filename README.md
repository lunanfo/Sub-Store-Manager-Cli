# Sub-Store-Manager-Cli

English | [简体中文](./README-CN.md)

A CLI tool for managing [Sub-Store](https://github.com/sub-store-org/Sub-Store) backend and frontend services. Because this tool is based on [docker](https://www.docker.com/), you should install docker first.


# Install

You can install this tool by running the following command:

```bash
curl -sSL https://raw.githubusercontent.com/lunanfo/Sub-Store-Manager-Cli/master/.github/install.sh | bash
```

Or you can download [release binary](https://github.com/lunanfo/Sub-Store-Manager-Cli/releases) and configure your environment variable manually.


# Usage

If you are using a script installation, you can directly execute the following commands. However, if you are doing a manual installation, please make sure to modify the program name in each command to match the executable file name.


### new

Create a new sub-store docker container and run it. If the Image does not exist, it will be build automatically.

```bash
ssm new
```

this command support the following flags:

- `--interface` or `-i` : When you use the `-i` flag, a sub-store front-end container is created instead of a backend container. The default behavior is to create a backend container.

- `--name` or `-n` : A unique name for the container, default name is `ssm-backend`, If you create a frontend container with the `-i` flag, the default name will be `ssm-frontend`. This name will be used to manage persistent data. As long as the persistent data with this name is not manually deleted, or execute `ssm delete` with `-c` flag, it will be accessible whenever the container is rebuilt or when the image is deleted and then launched using this name.

- `--version` or `-v` : A release version string ([Sub-Store](https://github.com/sub-store-org/Sub-Store/releases) for backend, or [Sub-Store-Front-End](https://github.com/sub-store-org/Sub-Store-Front-End/releases) when `-i` is passed), default is latest.

- `--port` or `-p` : To successfully create a new Docker container, you need to specify the port mapping. The default port is `3000`, and it must be available. If you pass `-i` to create a front-end container, the default port will be `80`. If you want to access the container using a domain name, you will need to manually proxy this port with a reverse proxy tool such as Nginx or Caddy.

- `--network` : Specify a docker network, which has the same effect as `--network` in `docker run`. If not specified, uses Docker's default bridge network; if specified, joins the custom bridge network (creating it if it does not exist).

- `--private` : Bind the container to `127.0.0.1` instead of `0.0.0.0`. It is enabled by default for backend
  containers (the backend has no authentication) and disabled by default for frontend containers. Pass
  `--private` or `--private=false` to override. Only affects newly created containers; `ssm update` keeps
  the binding of the existing container unless explicitly overridden.

- `--backend-path` or `-b` : Specify the backend `SUB_STORE_FRONTEND_BACKEND_PATH` environment variable (backend container only; automatically sets `SUB_STORE_BACKEND_PREFIX=true` when not `/`). Auto-generates a 20-character random path (e.g. `/a3f9c281b4e07d6512f8`) if omitted; pass `/` to keep the root path, or pass a custom path. View the configured `Path` anytime with `ssm ls`.

- `--env` or `-e` : Additional container environment variables in `KEY=VALUE` format (repeatable), e.g. `-e SUB_STORE_CORS_ALLOWED_ORIGINS=https://substore.example.com`.

### update

To update a sub-store docker container, ensure that the image already exists and is running.

```bash
ssm update
```

this command support the following flags:

- `--name` or `-n` : A name of running container, default name is `ssm-backend`.

- `--version` or `-v` : A target release version string ([Sub-Store](https://github.com/sub-store-org/Sub-Store/releases) for backend, or [Sub-Store-Front-End](https://github.com/sub-store-org/Sub-Store-Front-End/releases) for frontend), default is latest.

- `--network` : Optionally override the docker network (preserves existing network if omitted; pass `bridge` or `""` to reset to the default bridge network).

- `--private` : Optionally override the HostIP binding (`--private` for `127.0.0.1`, `--private=false` for `0.0.0.0`); preserves existing binding if omitted.

- `--backend-path` or `-b` : Set or override `SUB_STORE_FRONTEND_BACKEND_PATH` for a backend container. Preserves the existing container's path when omitted (or auto-generates one if missing on legacy containers); pass `auto` to generate a new random path, or `/` for root path. Changing configuration recreates the container even if the version is unchanged.

- `--env` or `-e` : Set, override, or unset (`KEY=`) container environment variables (repeatable). Preserves existing custom environment variables when omitted.


### start

Start a non-running sub-store Docker container by name, default name set as `ssm-backend`.

> Equivalent to `docker start <name>`.

```bash
ssm start <name>
```


### stop

Stop a running sub-store Docker container by name, default name set as `ssm-backend`.

> Equivalent to `docker stop <name>`.

```bash
ssm stop <name>
```


### delete

Delete a sub-store Docker container by name, default name set as `ssm-backend`.

> Equivalent to `docker rm -f <name>`.

```bash
ssm delete <name>
```

this command support the following flags:

- `--clear` or `-c` : Delete the persistent data of the container at the same time. If you delete a front-end container, `-c` will be ignored, because the front-end container does not have persistent data.


### list

List all sub-store Docker containers (including the backend `Path` column).

> Equivalent to `docker ps -a`, filter which container started by `ssm` image.

```bash
ssm ls
```

this command support the following flags:

- `--env` or `-e` : Expand and display container custom environment variables (including `SUB_STORE_FRONTEND_BACKEND_PATH` and `SUB_STORE_CORS_ALLOWED_ORIGINS`).


### version

Print the version number of ssm.

```bash
ssm version
```


# Uninstall

If you are using a script installation, you can directly execute the following command. If you are doing a manual installation, please manually remove your executable file.

```bash
rm -rf /usr/local/bin/ssm
```

If you want to delete the persistent data of the container at the same time, you can execute the following command:

```bash
rm -rf ~/.ssm
```


# License
GPL-3.0 License
