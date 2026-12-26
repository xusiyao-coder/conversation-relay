from pathlib import Path
from base64 import b64encode
logo=b64encode(Path('src/Web/logo.png').read_bytes()).decode()
for mac in [True,False]:
 name='Mac' if mac else 'Win'
 os='macOS 14 或更新版本 · Apple 芯片和 Intel' if mac else 'Windows 10 / 11 · x64'
 paste='⌘ V' if mac else 'Ctrl + V'
 start='将 <b>对话接力.app</b> 拖入 <b>Applications（应用程序）</b>，弹出磁盘映像，从「应用程序」启动。' if mac else '先右键 ZIP 选择 <b>全部解压</b>，将解压后的文件夹放在准备长期保留的位置，再双击 <b>对话接力.exe</b>。可以为它创建桌面快捷方式。若提示缺少 WebView2，请从 <a href="https://developer.microsoft.com/en-us/microsoft-edge/webview2/">微软官网</a> 安装 Evergreen Runtime。'
 signing='应用已作本地签名，未经 Apple 公证。若系统提示无法验证开发者，请核实来源并参考 <a href="https://support.apple.com/zh-cn/102445">Apple 使用说明</a>。' if mac else '程序没有商业代码签名。若系统提示未知发布者，请先核实文件来源和完整性，遵守所在组织的安全要求。'
 folder='~/Library/Application Support/ConversationRelay' if mac else r'%LOCALAPPDATA%\\ConversationRelay'
 uninstall='如要停用，请在 Chrome 中移除「对话接力」扩展。' if mac else '移动程序后请重新点「准备扩展」并在 Chrome 重新加载。如要停用，请从 Chrome 移除扩展，在应用的连接面板点「移除本机连接」。'
 html=f"""<!doctype html><html lang="zh-CN"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>对话接力 · 使用说明</title>
<style>
*{{box-sizing:border-box}}body{{margin:0;background:#f2f5fb;color:#1b2741;font:16px/1.8 -apple-system,BlinkMacSystemFont,"Segoe UI","Microsoft YaHei",sans-serif}}
main{{max-width:846px;margin:32px auto 54px;padding:0 20px}}header,footer{{display:flex;align-items:center;gap:12px;font-size:14px;color:#53648a}}header img{{width:48px}}header b{{font-size:21px}}header span{{margin-left:auto}}
article{{margin:26px auto;background:white;border:1px solid #dde4f2;border-radius:22px;overflow:hidden}}section{{padding:25px 36px;border-top:1px solid #e8edf5}}section:first-child{{background:#18243d;color:white;border:0;padding-top:31px}}section:first-child p{{color:#d2def5}}
h1,h2{{line-height:1.45;margin:0}}h1{{font-size:clamp(26px,4vw,34px)}}h2{{font-size:20px}}h2 span{{color:#405fe9;font-size:15px;margin-right:14px}}
p,li{{color:#53627c;margin:8px 0}}li{{padding-left:3px}}ol{{padding-left:21px;margin:10px 0}}b{{color:#1b2741}}a{{color:#3659db}}code{{font:14px/1.65 Menlo,Consolas,monospace;color:#324e9c;background:#eef3ff;border-radius:6px;padding:2px 5px;overflow-wrap:anywhere}}
.small,footer{{font-size:14px}}.tip{{background:#eff4ff;padding:12px 16px;border-radius:10px;margin:18px 0 0}}@media(max-width:550px){{section{{padding:22px}}header span{{max-width:48%;text-align:right}}}}
</style></head><body><main><header><img src="data:image/png;base64,{logo}" alt=""><b>对话接力</b><span>1.1.0 &nbsp; · &nbsp; {os}</span></header>
<article><section><h1>换个应用，接着聊</h1><p>从 Codex、Antigravity、ChatGPT 网页或 Gemini 网页选一段对话，整理成可编辑的文字草稿。最后由你检查并发送。</p></section>
<section><h2><span>01</span>第一次打开</h2><p>{start}</p>
<p>想先试一下，可以复制一段对话，切回应用按 <b>{paste}</b>，选择原平台后点「导入」。也可导入 UTF-8 的 TXT、Markdown 文件，大小上限 6 MB。</p></section>
<section><h2><span>02</span>选记录，预览，再继续</h2>
<ol><li>左侧列出当前用户的本机记录。若旧版本、其他账号或自定义路径的记录没有出现，请从原应用复制后导入。</li>
<li>选「首尾优先」「完整对话」或「最近三轮」，再写一句下一步要求。点 <b>预览与编辑</b> 核对内容，右上角可导出 Markdown。</li>
<li>选择接力目标，点 <b>在目标中继续</b>。目标应用需要单独安装或登录。若未填入、草稿太长或目标没有注册打开链接的功能，点「复制」，到目标的新对话中按 <b>{paste}</b> 粘贴。</li></ol>
<p class="tip">这次只带走草稿中的文字。图片、原始附件、工具状态和账号记忆不会一并转移。网页只能读取已经加载的内容。</p></section>
<section><h2><span>03</span>可选功能 · 连接 Chrome</h2>
<ol><li>在对话接力左下角点 <b>连接 Chrome → 准备扩展</b>。这会为当前用户配置本机连接，并显示「浏览器扩展」文件夹。</li>
<li>在 Chrome 地址栏输入 <code>chrome://extensions</code>，开启「开发者模式」，点 <b>加载已解压的扩展程序</b>，选择刚显示的「浏览器扩展」文件夹。请保留该目录。若单位禁用此功能，可直接使用复制导入。</li>
<li>登录 ChatGPT 或 Gemini，打开一条对话。回到应用点「检查连接」，再选「网页」。也可以点击 Chrome 工具栏里的「对话接力」图标。</li></ol>
<p class="small">扩展仅匹配 chatgpt.com 和 gemini.google.com，列出匹配标签页，读取所选页的已加载文字，或在新页面填入草稿。配置目录为 <code>{folder}</code>。{uninstall}</p></section>
<section><h2>分享前请核对</h2><p>接力程序在本机整理文字，不会替你点发送。疑似敏感字段会尝试遮盖，仍请检查原文和下一步要求。目标服务可能在发送前保存草稿，复制的内容也可能进入系统剪贴板历史。</p>
<p class="small">{signing}</p></section></article><footer>对话接力 &nbsp; · &nbsp; 1.1.0 &nbsp; / &nbsp; 可离线阅读</footer></main></body></html>"""
 Path('work/'+name+'Guide.html').write_text(html)

