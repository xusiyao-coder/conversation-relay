'use strict'
const $=id=>document.getElementById(id)
const native=(op,params={})=>window.webkit.messageHandlers.relay.postMessage({op,...params})
const labels=Relay.names
const platforms=['codex','antigravity','gemini','gpt']
const isPage=k=>['gemini','gpt'].includes(k)
const count=n=>n.toLocaleString('en-US')
const create=(tag,cls,text)=>{
  const node=document.createElement(tag)
  if(cls) node.className=cls
  if(text!==undefined) node.textContent=text
  return node
}
let library=[], pages=[], pasted=[], issues=[], online=false, filter='all'
let current=null, model=null, selection=null, target='codex', selectedFolder=''
let openNumber=0,listNumber=0, busy=false, toastTimer, ready=false, test=false, lastRefresh=0
const memory=new Map()
const itemDraft=()=>memory.get(current?.id)
const textDraft=()=>itemDraft()?.custom || (selection?Relay.packet(selection,$('instruction').value):'')
const issue=message=>{
  const text=String(message?.message||message)
  if($('dialog').open){$('warning').textContent=text;$('warning').hidden=false;return}
  $('toast').textContent=text;$('toast').hidden=false
  clearTimeout(toastTimer)
  toastTimer=setTimeout(()=>$('toast').hidden=true,4600)
}
window.addEventListener('unhandledrejection',e=>issue(e.reason))
const dateLabel=(ms,long=false)=>{
  if(!ms) return ''
  const d=new Date(ms),now=new Date()
  if(long) return d.toLocaleString('zh-CN',{month:'long',day:'numeric',hour:'2-digit',minute:'2-digit',hour12:false})
  if(d.toDateString()===now.toDateString()) return d.toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit',hour12:false})
  return (d.getFullYear()===now.getFullYear()?'':d.getFullYear()+'/')+(d.getMonth()+1)+'/'+d.getDate()
}
const titleFor=t=>Relay.redact((t.title||'').replace(/^# Files mentioned by the user:[\s\S]*$/, '包含文件的对话')).text.replace(/\s+/g,' ').slice(0,125)||labels[t.source]+' 对话'
function updateFilters() {
  $('filters').replaceChildren()
  for (const [key,text] of [['all','全部'],['local','本机'],['web','网页'],['paste','导入']]) {
    const b=create('button','',text)
    b.setAttribute('aria-pressed',filter===key)
    b.onclick=()=>{filter=key;updateFilters();drawList();$('list').scrollTop=0}
    $('filters').append(b)
  }
}
function drawList(){
  const box=$('list')
  const search=$('query').value.trim().toLowerCase()
  const first=new Date();first.setHours(0,0,0,0)
  const data=[
    ...(['all','paste'].includes(filter)?pasted:[]),
    ...(['all','web'].includes(filter)?pages:[]),
    ...(['all','local'].includes(filter)?library:[])
  ]
  const nodes=document.createDocumentFragment()
  let last, n=0
  for(const row of data) {
    if(search && !(titleFor(row)+' '+labels[row.source]+' '+(row.folder||'')).toLowerCase().includes(search)) continue
    const group=row.manual?'导入的对话':row.tab?'已打开的网页':row.time>=first.getTime()?'今天':row.time>=first.getTime()-6*86400000?'过去七天':'更早'
    if(last!==group){last=group;nodes.append(create('h3','',group))}
    const b=create('button','item'+(current?.id===row.id?' chosen':''))
    b.title=titleFor(row);b.innerHTML=badge(row.source)
    const info=create('div','text')
    const small=create('small','',labels[row.source]+(row.cli?' CLI':row.tab?' · 网页':''))
    small.append(create('time','',dateLabel(row.time)))
    info.append(create('b','',titleFor(row)),small);b.append(info)
    b.onclick=()=>show(row);nodes.append(b);n++
  }
  if(!n){
    const placeholder=search?'没有匹配的对话':filter==='web'?(online?'请在 Chrome 打开 ChatGPT\n或 Gemini 的对话后刷新':'连接 Chrome 后即可选择\nChatGPT 和 Gemini 的标签页'):filter==='paste'?'复制网页对话后按 ⌘V':'还没有找到本机对话'
    const empty=create('div','listempty',placeholder)
    const alt=filter==='web'&&!online?'connect':filter==='web'?'refresh':'import'
    const b=create('button','',alt==='connect'?'连接 Chrome':alt==='refresh'?'刷新':'导入对话')
    b.onclick=()=>$(alt).click()
    if(!search) empty.append(b)
    nodes.append(empty)
  }
  box.replaceChildren(nodes)
}
function updateConnection() {
  $('connect').classList.toggle('connected',online)
  $('connection').textContent=online?'Chrome 已连接':'连接 Chrome'
  $('connstate').textContent=online?'已连接 · '+pages.length+' 个网页':'扩展未连接'
  $('install').firstChild.nodeValue=online?'重新配置':'准备扩展'
  $('notice').hidden=!issues.length
  $('notice').textContent=issues.length?'部分本机记录未加载 · 查看原因':''
  $('problems').textContent=issues.join('　')
}
async function refresh(action='quiet',tab=0){
  const ticket=++listNumber
  lastRefresh=Date.now()
  const [local,web]=await Promise.allSettled([native('catalog'),native('tabs')])
  if(ticket!==listNumber) return
  library=local.value?.items||[]
  issues=local.value?.notes||['读取本机索引失败']
  online=web.status==='fulfilled'
  pages=(web.value?.tabs||[]).filter(t=>isPage(t.source)&&Number.isInteger(t.tab)).map(t=>({...t,id:'page/'+t.tab+'/'+(t.pageKey||'')})).sort((a,b)=>b.time-a.time)
  if(test) library=testItems()
  drawList();updateConnection();updateAction()
  if(tab){
    const row=pages.find(p=>p.tab===tab)
    if(row){filter='web';$('query').value='';updateFilters();drawList();await show(row);return}
    issue('请打开 ChatGPT 或 Gemini 网页后重试。')
  }
  if(action==='quiet' && current && !current.tab && !current.manual && !itemDraft()?.custom && !$('dialog').open && !busy){
    const revised=library.find(x=>x.id===current.id)
    if(revised && revised.time>current.time && document.activeElement!==$('instruction')) await show(revised)
  } else if(action==='reload' && current){
    const updated=[...pages,...library,...pasted].find(x=>x.id===current.id)
    if(updated) await show(updated,true)
    else issue('来源已关闭，仍可使用当前载入的记录。')
  } else if(!current && !tab){
    if(library.length) await show(library[0])
    else blank('从一段对话开始','在左侧选择网页，或导入一段聊天记录。')
  }
}
function blank(heading,detail,loading=false){
  $('empty').hidden=false;$('compose').hidden=true;$('context').hidden=true;$('save').disabled=true
  const img=create('img');img.src='logo.png'
  const elements=[img,create('h2','',heading),create('p','',detail)]
  if(!loading){const b=create('button','primary','导入对话');b.onclick=()=>$('import').click();elements.push(b)}
  $('empty').replaceChildren(...elements)
}
async function show(row,reloading=false) {
  const ticket=++openNumber
  current=row;model=null;selection=null
  if(!memory.has(row.id)) memory.set(row.id,{instruction:'',custom:'',scope:'balanced',target:row.source==='codex'?'antigravity':'codex'})
  const note=itemDraft()
  target=note.target;selectedFolder=note.folder||''
  $('source').innerHTML=badge(row.source)
  $('titletext').textContent=titleFor(row)
  $('titletext').title=titleFor(row)
  const meta=[labels[row.source]+(row.manual?' · 导入':row.tab?' · 网页':row.cli?' CLI':'') ,dateLabel(row.time,true),row.folder].filter(Boolean).join('   ·   ')
  $('subtitle').textContent=meta
  $('scope').value=note.scope;$('instruction').value=note.instruction
  blank('正在读取对话','',true)
  drawList()
  try {
    const data=row.messages ? row : await native('read',{id:row.id,source:row.source,tab:row.tab||0,pageKey:row.pageKey||''})
    if(ticket!==openNumber) return
    model=Relay.normalize(data.messages,row.source)
    if(!model.items.length) throw new Error('没有可转移的文字消息。')
    $('empty').hidden=true;$('compose').hidden=false;$('context').hidden=false;$('save').disabled=false
    if(row.tab) $('subtitle').textContent=meta+'   ·   仅已加载的文字'
    drawThread();drawTargets()
    if(reloading) issue(note.custom?'记录已刷新，保留了你的自定义草稿。':'已读取最新记录')
  } catch(e) {
    if(ticket===openNumber) blank('无法加载这段对话',e.message||String(e))
  }
}
function drawThread() {
  const state=itemDraft()
  selection=Relay.select(model.items,state.scope)
  const parent=$('thread')
  const fragment=document.createDocumentFragment()
  const custom=!!state.custom
  $('scope').disabled=custom
  const digest=[model.items.length+' 条消息']
  if(selection.omitted) digest.push('略去 '+selection.omitted+' 条')
  if(selection.cuts) digest.push('截取 '+selection.cuts+' 条')
  if(model.unfolded) digest.push('已展开接力记录')
  if(model.secrets) digest.push('遮盖 '+model.secrets+' 处')
  $('scopeinfo').textContent=custom?'使用已编辑的草稿':digest.join(' · ')
  $('scopeinfo').title=$('scopeinfo').textContent
  $('previewlabel').textContent=custom?'修改或恢复':'预览与编辑'
  $('instruction').disabled=custom
  if(custom) {
    $('instruction').value='';$('instruction').placeholder='已使用自定义草稿，可在「修改或恢复」中更新要求。'
    fragment.append(create('div','bubble',state.custom))
  } else {
    $('instruction').placeholder='接下来想做什么？留空即可从上次停下的地方继续。'
    $('instruction').value=state.instruction
    if(selection.omitted && state.scope==='recent') fragment.append(create('div','skipped','前面略去 '+selection.omitted+' 条消息'))
    for(const m of selection.rows) {
      if(m.who==='note'){fragment.append(create('div','skipped',m.text));continue}
      const mine=m.who==='user'
      const node=create('div','turn'+(mine?' user':''))
      const name=create('div','who')
      if(!mine) name.innerHTML=badge(m.who)
      name.append(document.createTextNode(mine?'我':labels[m.who]))
      node.append(name,create('div','bubble',m.text))
      fragment.append(node)
    }
  }
  parent.replaceChildren(fragment)
  requestAnimationFrame(()=>{parent.scrollTop=custom?0:parent.scrollHeight;jumpState()})
  updateAction()
}
function jumpState() { const t=$('thread');$('jump').hidden=t.scrollHeight-t.scrollTop-t.clientHeight<60 }
$('thread').onscroll=jumpState
$('jump').onclick=()=>$('thread').scrollTo({top:$('thread').scrollHeight,behavior:'smooth'})
function drawTargets() {
  $('targets').replaceChildren()
  for(const key of platforms) {
    const b=create('button','target')
    b.setAttribute('aria-pressed',key===target)
    b.innerHTML=badge(key)
    b.append(document.createTextNode(labels[key]))
    b.title=labels[key]+(isPage(key)?' 网页版':' 桌面版')
    b.onclick=()=>{target=key;itemDraft().target=key;drawTargets();updateAction()}
    $('targets').append(b)
  }
  updateAction()
}
function updateAction(){
  if(!selection) return
  const text=textDraft()
  const browser=isPage(target)
  const fallback=browser?(!online||new TextEncoder().encode(text).length>699000):encodeURIComponent(text.toWellFormed()).length>62000
  $('folder').hidden=target!=='codex'
  $('nofolder').hidden=target!=='codex'||!selectedFolder
  $('foldername').textContent=selectedFolder.split(/[\\/]/).at(-1)||'选择目录'
  $('folder').title=selectedFolder||'选择 Codex 工作目录（可选）'
  $('info').textContent=count(text.length)+' 字符'
  $('buttontext').textContent=busy?'准备中…':fallback?'复制并打开 '+labels[target]:'在 '+labels[target]+' 继续'
  $('send').disabled=busy||!text.trim()
  $('hint').textContent=fallback?((browser&&!online)?'网页扩展未连接，打开后按 ⌘V 粘贴，在网页确认发送':'草稿较长，打开后按 ⌘V 粘贴，请核对长度后发送'):
    '只准备草稿，由你确认发送 · 不含附件和工具状态'
  $('fine').classList.toggle('warn',fallback)
}
async function send() {
  if(busy || !selection || $('dialog').open) return
  busy=true;updateAction()
  try {
    const result=await native('continue',{target,text:textDraft(),folder:target==='codex'?selectedFolder:'',connected:online})
    issue(result.note||'已准备草稿')
  } catch(e) {issue(e)} finally { busy=false;updateAction() }
}
function modal(name,title) {
  const d=$('dialog')
  $('warning').hidden=true
  d.querySelector('h2').textContent=title
  d.classList.toggle('wide',name==='edit')
  d.querySelectorAll('.panel').forEach(p=>p.hidden=p.id!==name+'panel')
  if(!d.open) d.showModal()
}
function preview(){
  if(!selection) return
  modal('edit','接力草稿')
  $('draft').value=textDraft();$('draft').oninput()
  $('draft').focus();$('draft').setSelectionRange(0,0);$('draft').scrollTop=0
}
$('apply').onclick=()=>{
  const {text:value,count:masked}=Relay.redact($('draft').value)
  if(!value) return issue('草稿不能为空')
  const original=Relay.packet(selection,itemDraft().instruction)
  itemDraft().custom=value===original?'':value
  $('dialog').close();drawThread()
  if(masked) issue('已遮盖 '+masked+' 处疑似凭据，请再次核对草稿。')
}
$('reset').onclick=()=>{
  $('draft').value=Relay.packet(selection,itemDraft().instruction)
  $('draft').oninput()
}
$('draft').oninput=()=>$('draftsize').textContent=count($('draft').value.length)+' 字符'
$('send').onclick=send
$('preview').onclick=preview
$('scope').onchange=()=>{itemDraft().scope=$('scope').value;drawThread()}
$('instruction').oninput=()=>{itemDraft().instruction=$('instruction').value;updateAction()}
$('copy').onclick=async()=>{await native('copy',{text:textDraft()});issue('草稿已复制，在目标中按 ⌘V 粘贴')}
$('save').onclick=async()=>{if(selection && (await native('save',{text:textDraft()})).saved)issue('已保存接力草稿')}
$('folder').onclick=async()=>{selectedFolder=(await native('destination')).folder??selectedFolder;itemDraft().folder=selectedFolder;updateAction()}
$('nofolder').onclick=()=>{selectedFolder='';itemDraft().folder='';updateAction()}
$('query').oninput=drawList
$('refresh').onclick=()=>refresh('reload')
$('help').onclick=()=>modal('help','如何使用对话接力')
$('notice').onclick=$('help').onclick
$('connect').onclick=()=>{modal('connect','连接 Chrome');updateConnection()}
$('moreconnect').onclick=$('connect').onclick
$('check').onclick=async()=>{await refresh();if(online){$('dialog').close();issue('Chrome 已连接')}else issue('尚未收到连接。请确认已加载扩展，再点一次浏览器中的扩展图标。')}
$('install').onclick=async()=>{await native('install');$('connstate').textContent='请在 Chrome 加载已解压的扩展程序'}
$('close').onclick=()=>$('dialog').close()
let fileName=''
function importing(text='') {
  fileName=''
  modal('import','导入对话')
  if(text) $('pastearea').value=text
  $('pastearea').focus()
}
$('import').onclick=()=>importing()
$('clipboard').onclick=async()=>{
  const {text}=await native('paste')
  if(!text) return issue('剪贴板里没有文字。')
  $('pastearea').value=text;fileName=''
}
$('pastearea').oninput=()=>fileName=''
$('openfile').onclick=async()=>{
  const data=await native('file')
  if(data.text){$('pastearea').value=data.text;fileName=data.name;$('importsource').value='paste'}
}
$('usepaste').onclick=()=>{
  const text=$('pastearea').value.trim(),source=$('importsource').value
  if(!text) return issue('请先粘贴对话正文')
  const messages=Relay.pasted(text,source)
  const normalized=Relay.normalize(messages,source)
  const title=fileName||normalized.items[0]?.text.split('\n')[0]||'导入对话'
  const row={id:'paste/'+Date.now(),source,time:Date.now(),manual:true,title,messages}
  pasted.unshift(row)
  $('pastearea').value='';fileName=''
  filter='all';$('query').value='';updateFilters()
  $('dialog').close();show(row);$('list').scrollTop=0
}
window.routePaste=()=>{
  if($('dialog').open || document.activeElement?.matches('input,textarea,[contenteditable]')) return false
  native('paste').then(r=>r.text?importing(r.text):issue('剪贴板里没有文字。'))
  return true
}
window.menuAction=action=>{
  if($('dialog').open) return
  if(action==='search') $('query').focus()
  else if(action==='file'){importing();$('openfile').click()}
  else $(action)?.click()
}
window.pickTab=async id=>{
  if($('dialog').open) $('dialog').close()
  if(!ready){window.waiting=id;return}
  await refresh('quiet',id)
}
window.returned=()=>{if(ready && Date.now()-lastRefresh>1200)refresh()}
window.addEventListener('paste',e=>{
  if($('dialog').open||e.target.closest('textarea,input,[contenteditable]'))return
  const text=e.clipboardData?.getData('text/plain')
  if(text){e.preventDefault();importing(text)}
})
new ResizeObserver(jumpState).observe($('thread'))
async function boot(){
  updateFilters()
  test=(await native('ready')).test
  ready=true
  await refresh('quiet',window.waiting||0)
  if(test) window.testReady=true
}
boot()

