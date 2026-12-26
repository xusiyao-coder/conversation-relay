# 对话接力 (Conversation Relay)

macOS 与 Windows 本地对话转接工具。将 Codex、Antigravity、ChatGPT 网页或 Gemini 网页对话整理为可审阅、可修改的文本草稿，在不同模型之间继续任务。适用于科研与代码讨论、长对话迁移、多模型协同。不会自动点击发送，不迁移图片附件、模型记忆或工具状态。

## 功能与使用
左侧选择本人本地对话，也可粘贴文字、导入 UTF-8 TXT/Markdown（≤6MB），选择首尾优先、完整对话或最近三轮，补充下一步要求。点击预览、编辑，确认后选择目标并继续；失败时复制草稿，使用目标客户端手动接力。支持 Markdown 导出；目标服务需用户自行安装或登录。
Chrome 可选：应用左下角连接 Chrome → 准备扩展 → chrome://extensions → 开发者模式 → 加载应用显示的「浏览器扩展」目录 → 检查连接。仅匹配 ChatGPT、Gemini 页面，读取已加载文字或填入草稿。若不支持则手动复制；不再使用可移除扩展（Windows 可点移除本机连接）。

## 构建与测试
macOS 14+，Xcode Command Line Tools、Python3，Apple 芯片/Intel 通用构建：
\`\`\`bash
mkdir -p work output
python3 tools/guide.py
RELAY_STAGE="$PWD/work/DMG" zsh tools/mac.sh
open "work/DMG/对话接力.app"
\`\`\`
完整构建（Apple Silicon Mac，Node20+、网络）：\`zsh tools/rebuild.zsh\` 拉取并校验 Go1.27.5、依赖、编译本地签名未公证 DMG 与 Windows 10/11 x64 ZIP。Windows 需 Edge WebView2 Evergreen Runtime。测试：\`node --test src/Tests/core.test.cjs\`。
项目结构：src/Web 通用界面，src/Chrome 扩展，src/Sources Swift 宿主，src/Windows Go 宿主，tools 构建脚本。Go 依赖与校验见 go.mod/go.sum；安装包应保留脚本生成的 ThirdPartyNotices。公开源码不含可执行文件。

## 隐私及限制
本机 Native Messaging 使用本用户 Unix socket/Windows SID named pipe，不监听公网；manifest 内 key 为稳定扩展 ID 的公钥，不是秘密，不要替换为私钥。记录解析和整理在本机；隐私遮盖仅为启发式，请人工审阅，勿转移私人内容或凭据。目标服务可能保存草稿，剪贴板可能被系统历史保留。客户端格式变化或网页结构变化可能使自动读取失败，默认回退手动复制。非各平台官方合作产品。
