#!/usr/bin/env bash
set -euo pipefail

# Build, package, checksum, and verify cross-platform release archives for trilium.
# Output matches the asset names and layout documented in README.md / README.zh-CN.md.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

VERSION="${VERSION:-$(tr -d '[:space:]' < VERSION)}"
COMMIT="${COMMIT:-$(git rev-parse --short=7 HEAD)}"
OUT_DIR="${OUT_DIR:-dist}"

if [ -z "${VERSION}" ]; then
  echo "error: VERSION is empty" >&2
  exit 1
fi
if [ -z "${COMMIT}" ]; then
  echo "error: COMMIT is empty" >&2
  exit 1
fi

TARGETS=(
  "darwin/amd64"
  "darwin/arm64"
  "linux/amd64"
  "linux/arm64"
  "windows/amd64"
  "windows/arm64"
)

rm -rf "${OUT_DIR}"
mkdir -p "${OUT_DIR}"
OUT_DIR_ABS="$(cd "${OUT_DIR}" && pwd)"

WORK_DIR="$(mktemp -d)"
trap 'rm -rf "${WORK_DIR}"' EXIT

LDFLAGS="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}"
HOST_OS="$(go env GOOS)"
HOST_ARCH="$(go env GOARCH)"

echo "==> Building trilium ${VERSION} (commit ${COMMIT}) into ${OUT_DIR}/"

for target in "${TARGETS[@]}"; do
  GOOS="${target%/*}"
  GOARCH="${target#*/}"
  BIN_NAME="trilium"
  ARCHIVE_BASE="trilium_${VERSION}_${GOOS}_${GOARCH}"
  if [ "${GOOS}" = "windows" ]; then
    BIN_NAME="trilium.exe"
  fi

  STAGE_DIR="${WORK_DIR}/stage_${GOOS}_${GOARCH}"
  mkdir -p "${STAGE_DIR}"

  echo "  - building ${GOOS}/${GOARCH}"
  CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
    go build -trimpath -ldflags "${LDFLAGS}" -o "${STAGE_DIR}/${BIN_NAME}" ./cmd/trilium

  if [ "${GOOS}" != "windows" ]; then
    chmod 0755 "${STAGE_DIR}/${BIN_NAME}"
  fi

  cp LICENSE README.md README.zh-CN.md "${STAGE_DIR}/"
  cp -R skills "${STAGE_DIR}/skills"

  if [ "${GOOS}" = "windows" ]; then
    ARCHIVE_PATH="${OUT_DIR_ABS}/${ARCHIVE_BASE}.zip"
    (
      cd "${STAGE_DIR}"
      zip -qr "${ARCHIVE_PATH}" LICENSE README.md README.zh-CN.md skills "${BIN_NAME}"
    )
  else
    ARCHIVE_PATH="${OUT_DIR_ABS}/${ARCHIVE_BASE}.tar.gz"
    tar -C "${STAGE_DIR}" -czf "${ARCHIVE_PATH}" \
      LICENSE README.md README.zh-CN.md skills "${BIN_NAME}"
  fi
done

echo "==> Generating checksums.txt"
(
  cd "${OUT_DIR_ABS}"
  export LC_ALL=C
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum trilium_"${VERSION}"_* > checksums.txt
  else
    shasum -a 256 trilium_"${VERSION}"_* > checksums.txt
  fi
)

echo "==> Verifying release archives & checksums"
(
  cd "${OUT_DIR}"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum -c checksums.txt
  else
    shasum -a 256 -c checksums.txt
  fi
)

EXPECTED_SKILL_FILES=()
while IFS= read -r f; do
  EXPECTED_SKILL_FILES+=("${f}")
done < <(find skills -type f | sort)

if [ "${#EXPECTED_SKILL_FILES[@]}" -eq 0 ]; then
  echo "error: no files found under skills/" >&2
  exit 1
fi

for target in "${TARGETS[@]}"; do
  GOOS="${target%/*}"
  GOARCH="${target#*/}"
  BIN_NAME="trilium"
  ARCHIVE_BASE="trilium_${VERSION}_${GOOS}_${GOARCH}"
  if [ "${GOOS}" = "windows" ]; then
    BIN_NAME="trilium.exe"
    ARCHIVE_FILE="${OUT_DIR}/${ARCHIVE_BASE}.zip"
  else
    ARCHIVE_FILE="${OUT_DIR}/${ARCHIVE_BASE}.tar.gz"
  fi

  if [ ! -s "${ARCHIVE_FILE}" ]; then
    echo "error: missing or empty archive ${ARCHIVE_FILE}" >&2
    exit 1
  fi

  VERIFY_DIR="${WORK_DIR}/verify_${GOOS}_${GOARCH}"
  mkdir -p "${VERIFY_DIR}"
  if [ "${GOOS}" = "windows" ]; then
    unzip -q "${ARCHIVE_FILE}" -d "${VERIFY_DIR}"
  else
    tar -xzf "${ARCHIVE_FILE}" -C "${VERIFY_DIR}"
  fi

  if [ ! -s "${VERIFY_DIR}/${BIN_NAME}" ]; then
    echo "error: ${ARCHIVE_FILE} missing ${BIN_NAME}" >&2
    exit 1
  fi
  if [ "${GOOS}" != "windows" ] && [ ! -x "${VERIFY_DIR}/${BIN_NAME}" ]; then
    echo "error: ${ARCHIVE_FILE} binary ${BIN_NAME} is not executable" >&2
    exit 1
  fi

  for doc in LICENSE README.md README.zh-CN.md; do
    if [ ! -s "${VERIFY_DIR}/${doc}" ]; then
      echo "error: ${ARCHIVE_FILE} missing ${doc}" >&2
      exit 1
    fi
  done

  for sf in "${EXPECTED_SKILL_FILES[@]}"; do
    if ! cmp -s "${sf}" "${VERIFY_DIR}/${sf}"; then
      echo "error: ${ARCHIVE_FILE} missing or mismatched skill file ${sf}" >&2
      exit 1
    fi
  done

  while IFS= read -r link; do
    if [ ! -e "${link}" ]; then
      echo "error: ${ARCHIVE_FILE} contains broken symlink ${link#"${VERIFY_DIR}"/}" >&2
      exit 1
    fi
  done < <(find "${VERIFY_DIR}" -type l)

  if [ "${GOOS}" = "${HOST_OS}" ] && [ "${GOARCH}" = "${HOST_ARCH}" ]; then
    EXPECTED_VER="trilium ${VERSION} (commit ${COMMIT})"
    ACTUAL_VER="$("${VERIFY_DIR}/${BIN_NAME}" --version)"
    if [ "${ACTUAL_VER}" != "${EXPECTED_VER}" ]; then
      echo "error: smoke test version mismatch: got '${ACTUAL_VER}', want '${EXPECTED_VER}'" >&2
      exit 1
    fi
    "${VERIFY_DIR}/${BIN_NAME}" help >/dev/null
    echo "  - smoke test passed (${GOOS}/${GOARCH}): ${ACTUAL_VER}"
  fi
done

echo "==> Release artifacts verified:"
ls -lh "${OUT_DIR}/"
