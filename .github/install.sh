#!/usr/bin/env bash
set -euo pipefail

# 检测是否已安装 Docker
if ! command -v docker &> /dev/null; then
    echo "系统未安装 Docker Engine，由于 ssm 依赖于 Docker Engine，请先安装 Docker。" >&2
    exit 1
fi

# 检测是否已安装 curl
if ! command -v curl &> /dev/null; then
    echo "未安装 curl，请先安装 curl。" >&2
    exit 1
fi

# 请将以下变量替换为你要安装的 GitHub Release 信息
GITHUB_REPO_OWNER="lunanfo"
GITHUB_REPO_NAME="Sub-Store-Manager-Cli"
BINARY_NAME="ssm"  # 二进制文件名，不包含后缀
BIN_DIRECTORY="/usr/local/bin"  # 安装到的目标目录

if ! RELEASE_JSON=$(curl -fsSL "https://api.github.com/repos/${GITHUB_REPO_OWNER}/${GITHUB_REPO_NAME}/releases/latest"); then
    echo "获取最新版本信息失败，请检查网络连接或 GitHub API 速率限制。" >&2
    exit 1
fi
RELEASE_TAG=$(printf '%s\n' "${RELEASE_JSON}" | grep -o '"tag_name": "[^"]*' | head -n 1 | cut -d'"' -f4 || true)
if [ -z "${RELEASE_TAG}" ]; then
    echo "解析最新版本号失败，请检查 GitHub API 返回内容或速率限制。" >&2
    exit 1
fi

# 根据操作系统类型和架构确定文件后缀
SYS_OS=$(uname -s | tr '[:upper:]' '[:lower:]')
OS=""
case "$SYS_OS" in
    linux*)  OS="linux" ;;
    darwin*) OS="mac" ;;
    msys*|mingw*|cygwin*) OS="windows" ;;
    *)       echo "不支持的操作系统: ${SYS_OS}" >&2 && exit 1 ;;
esac

SYS_ARCH=$(uname -m)
case "$SYS_ARCH" in
    x86_64|amd64)  ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *)             echo "不支持的架构: ${SYS_ARCH}" >&2 && exit 1 ;;
esac

BINARY_FILENAME="${BINARY_NAME}_${OS}_${ARCH}"
TARGET_NAME="${BINARY_NAME}"
if [ "$OS" == "windows" ]; then
    BINARY_FILENAME="${BINARY_FILENAME}.exe"
    TARGET_NAME="${BINARY_NAME}.exe"
fi

echo "准备安装 ${BINARY_NAME} ${RELEASE_TAG}..."
echo "检测系统环境为 ${OS} ${ARCH}..."
echo "下载 ${BINARY_FILENAME}..."

# 下载 GitHub Release 文件
DOWNLOAD_URL="https://github.com/${GITHUB_REPO_OWNER}/${GITHUB_REPO_NAME}/releases/download/${RELEASE_TAG}/${BINARY_FILENAME}"
TMP_DIR=$(mktemp -d)
trap 'rm -rf "${TMP_DIR}"' EXIT

if ! curl -fsSL -o "${TMP_DIR}/${BINARY_FILENAME}" "${DOWNLOAD_URL}"; then
    echo "下载 ${DOWNLOAD_URL} 失败，请检查版本和网络后重试。" >&2
    exit 1
fi

# 确保目标目录存在且可写
if [ ! -d "${BIN_DIRECTORY}" ]; then
    if ! mkdir -p "${BIN_DIRECTORY}" 2>/dev/null; then
        echo "无法创建目标目录 ${BIN_DIRECTORY}，请使用 sudo 重新运行安装脚本。" >&2
        exit 1
    fi
fi
if [ ! -w "${BIN_DIRECTORY}" ]; then
    echo "没有 ${BIN_DIRECTORY} 的写入权限，请使用 sudo 重新运行安装脚本。" >&2
    exit 1
fi

# 将下载的文件移动到 bin 目录
chmod +x "${TMP_DIR}/${BINARY_FILENAME}"
mv "${TMP_DIR}/${BINARY_FILENAME}" "${BIN_DIRECTORY}/${TARGET_NAME}"

# 验证安装是否成功
if command -v "${TARGET_NAME}" &> /dev/null || command -v "${BINARY_NAME}" &> /dev/null; then
    echo "${BINARY_NAME} 安装成功！可以使用 ssm -h 查看帮助"
else
    echo "安装完成，但 ${BIN_DIRECTORY} 不在 PATH 中，请将其加入 PATH 后使用。" >&2
    exit 1
fi