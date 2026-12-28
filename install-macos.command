#!/bin/zsh -f
# 在 Finder 中双击，或从终端运行 ./install-macos.command。
set -eu
cd "${0:A:h}"
export PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:$HOME/go/bin"

fail() {
  print -u2 -- "安装中止，$*"
  exit 1
}

[[ $OSTYPE == darwin* ]] || fail "此脚本仅适用于 macOS。"
for tool in node npm go wails3; do
  command -v "$tool" >/dev/null || fail "找不到 $tool，请按 README 准备构建环境。"
done

# 防止重复双击导致两个构建同时改写 node_modules 和 bin。
zmodload zsh/system
mkdir -p .task
touch .task/install-macos.lock
zsystem flock -t 0 .task/install-macos.lock 2>/dev/null || fail "已有打包任务在运行。"

app=/Applications/md-notes.app
backup="$PWD/bin/md-notes-previous.zip"
[[ -w /Applications ]] || fail "当前用户无法写入 /Applications。"
[[ ! -L $app ]] || fail "$app 是符号链接，请先检查安装位置。"
if [[ -e $app ]]; then
  id=$(plutil -extract CFBundleIdentifier raw "$app/Contents/Info.plist")
  [[ $id == com.mico.mdnotes ]] || fail "$app 不是 MD Notes，已保留原文件。"
fi

# 仅匹配安装目录里的进程，不影响正在调试的副本。
app_running() {
  /bin/ps -axww -o comm= | /usr/bin/grep -Fxq "$app/Contents/MacOS/md-notes"
}

print '1/4  按锁文件同步前端依赖'
npm --prefix frontend ci --prefer-offline --no-audit --no-fund

print '2/4  构建 macOS 应用和 DMG'
wails3 task darwin:package:dmg FRONTEND_DEPS_INSTALLED=true
hdiutil verify -quiet bin/md-notes.dmg

print '3/4  校验新应用，备份已安装的版本'
# 在目标卷上准备新版，最后只需重命名目录。
stage=$(mktemp -d /Applications/.md-notes-install.XXXXXX)
cleanup() {
  local result=$?
  if (( result != 0 )) && [[ -d $stage/old.app ]]; then
    if [[ -e $app ]]; then
      mv "$app" "$stage/failed.app" || return 1
    fi
    mv "$stage/old.app" "$app" || return 1
    print -u2 '已恢复原来的 MD Notes。'
  fi
  rm -rf -- "$stage"
}
trap cleanup EXIT
trap 'exit 1' INT TERM HUP

ditto bin/md-notes.app "$stage/md-notes.app"
codesign --verify --deep --strict "$stage/md-notes.app"
version=$(plutil -extract CFBundleShortVersionString raw "$stage/md-notes.app/Contents/Info.plist")

if [[ -d $app ]]; then
  ditto -c -k --sequesterRsrc --keepParent "$app" "$stage/previous.zip"
  unzip -tq "$stage/previous.zip"
  mv -f "$stage/previous.zip" "$backup"
  print "旧版备份已保存到 $backup"

  # 正常退出，保留应用自身的草稿和保存冲突提示。
  if app_running; then
    print '正在等待 MD Notes 退出。如有未保存的内容，请在应用内处理。'
    osascript -l JavaScript - "$app" <<'JXA'
ObjC.import('AppKit')
function run(argv) {
  const apps = $.NSRunningApplication.runningApplicationsWithBundleIdentifier('com.mico.mdnotes')
  for (let i = 0; i < apps.count; i++) {
    const app = apps.objectAtIndex(i)
    if (ObjC.unwrap(app.bundleURL.path) === argv[0]) app.terminate
  }
}
JXA
    for i in {1..60}; do
      app_running || break
      sleep 1
    done
    if app_running; then
      fail "等待退出超时。请保存笔记、退出 MD Notes 后重试。"
    fi
  fi
  mv "$app" "$stage/old.app"
fi

print '4/4  安装并启动 MD Notes'
mv "$stage/md-notes.app" "$app"
codesign --verify --deep --strict "$app"
open "$app"
sleep 2
app_running || fail "新版未能正常启动。"
print "已安装 MD Notes $version 到 $app"
print "安装包保存在 $PWD/bin/md-notes.dmg"
