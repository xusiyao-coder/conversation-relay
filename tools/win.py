from pathlib import Path
from shutil import copyfile
import base64,hashlib,json,re
src=Path('src')
win=src/'Windows'
out=win/'assets'
chrome=out/'Chrome'
chrome.mkdir(exist_ok=True,parents=True)
for name in ['manifest.json','page.js','worker.js','16.png','48.png','128.png']:
    copyfile(src/'Chrome'/name,chrome/name)
p=chrome/'page.js'
p.write_text(p.read_text().replace('⌘V','Ctrl+V'))
web=src/'Web'
html=(web/'index.html').read_text()
html=html.replace("script-src 'self'; style-src 'self'; img-src 'self'", "script-src 'nonce-__RELAY_CAP__'; style-src 'unsafe-inline'; img-src data:")
html=html.replace('访达会选中','文件资源管理器会打开').replace('⌘ 回车','Ctrl+回车').replace('⌘','Ctrl+')
html=html.replace('<button id="check">','<button id="removeHost" title="取消当前用户的 Chrome 本机连接配置">移除本机连接</button><button id="check">')
logo='data:image/png;base64,'+base64.b64encode((web/'logo.png').read_bytes()).decode()
html=html.replace('src="logo.png"','src="'+logo+'"')
css=(web/'style.css').read_text().replace('BlinkMacSystemFont,','BlinkMacSystemFont,"Segoe UI","Microsoft YaHei UI",').replace('padding:36px 14px 0','padding:15px 14px 0')
css+="""
#removeHost{color:#52617a;font-size:12px}#connectpanel .actions{flex-wrap:wrap}
#title{padding-top:16px;min-height:72px}#connectpanel #connstate{flex-basis:100%}
@media(max-width:900px){:root{--nav:218px;--gutter:14px}.destline{gap:5px}.target{gap:4px;font-size:11px}#info{display:none}#targets{gap:3px}aside{padding:12px 9px 0}.asidefoot kbd{display:none}}
@media(max-width:790px){.destline strong{display:none}.target .mark{display:none}#scopeinfo{display:none}.target{height:33px}#foldername{max-width:65px}}
"""
html=html.replace('<link rel="stylesheet" href="style.css">','<style>'+css+'</style>')
def script(s):
    assert '</script>' not in s
    return '<script nonce="__RELAY_CAP__">'+s+'</script>'
for f in ('icons.js','core.js','app.js'):
    js=(web/f).read_text()
    if f=='app.js':
        js=re.sub(r'const native=.*\n','const native=windowsRelay\n',js)
        js=js.replace("img.src='logo.png'","img.src='"+logo+"'").replace('⌘V','Ctrl+V').replace('>62000','>29000')
        js=script((win/'bridge.js').read_text())+script(js)
    else:js=script(js)
    html=html.replace('<script src="'+f+'"></script>',js)
assert 'webkit.messageHandlers' not in html and '⌘' not in html
(out/'desktop.html').write_text(html)
res=win/'winres'
res.mkdir(exist_ok=True)
for n in ['16','48','128']:copyfile(src/'Chrome'/(n+'.png'),res/(n+'.png'))
manifest={'identity':{'name':'Local.ConversationRelay','version':'1.1.0.0'},'description':'Conversation Relay','minimum-os':'win10','execution-level':'as invoker','dpi-awareness':'system','long-path-aware':True,'use-common-controls-v6':True}
version={'fixed':{'file_version':'1.1.0.0','product_version':'1.1.0.0'},'info':{'0804':{'FileDescription':'对话接力','FileVersion':'1.1.0','ProductName':'对话接力','ProductVersion':'1.1.0','OriginalFilename':'对话接力.exe'}}}
config={'RT_GROUP_ICON':{'#1':{'0000':['128.png','48.png','16.png']}},'RT_MANIFEST':{'#1':{'0409':manifest}},'RT_VERSION':{'#1':{'0000':version}}}
(res/'winres.json').write_text(json.dumps(config,ensure_ascii=False,indent=2))

