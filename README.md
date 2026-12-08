# go-prompt

本仓库基于 [c-bata/go-prompt](https://github.com/c-bata/go-prompt)。上游的补全、快捷键、历史和示例保持不变，见下方链接。这里只说明本仓库要增加的能力。

模块路径是 `github.com/chnsz/go-prompt`。调用方如果仍使用 `github.com/c-bata/go-prompt` 这个导入路径，需要在自己的 `go.mod` 里把该模块替换到本仓库。

## 新增能力

- `SetRaw` 会复制一份终端属性再改成原始模式。`Restore` 写回的是进入前提的模式，退出交互后终端仍然回显。
- `IsControlC`：用户按下 Ctrl+C、当前行被放弃时置为 `true`。补全回调处理完自己的状态后应把它置回 `false`。
- `OptionQuitHintPrinter`：注册退出提示回调。连续第二次 Ctrl+C，以及 Ctrl+L 清屏后，会调用它。未注册时改为把 `IsNeedPrint` 置为 `true`，由补全回调打印后清回 `false`。
- 第一次 Ctrl+C 只放弃当前行并设置 `IsControlC`。中间如果按下其他键，连续计数清零。
- Windows 上 Ctrl+C 由系统报成 `SIGINT`，按同样的规则处理，不退出进程。退出交互仍使用 Ctrl+D。

## 上游文档

- [README](https://github.com/c-bata/go-prompt/blob/master/README.md)
- [自动补全](https://github.com/c-bata/go-prompt/blob/master/README.md#powerful-auto-completion)
- [选项](https://github.com/c-bata/go-prompt/blob/master/README.md#flexible-options)
- [键盘快捷键](https://github.com/c-bata/go-prompt/blob/master/README.md#keyboard-shortcuts)
- [历史](https://github.com/c-bata/go-prompt/blob/master/README.md#history)
- [多平台支持](https://github.com/c-bata/go-prompt/blob/master/README.md#multiple-platform-support)
- [GoDoc](https://pkg.go.dev/github.com/c-bata/go-prompt)
- [示例](https://github.com/c-bata/go-prompt/tree/master/_example)

本仓库的 [License](./LICENSE) 与上游相同，为 MIT。上游作者为 [c-bata](https://github.com/c-bata)。
