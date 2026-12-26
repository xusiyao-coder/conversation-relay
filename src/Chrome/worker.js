importScripts('page.js')
const sites={gpt:'https://chatgpt.com',gemini:'https://gemini.google.com'}
const match=Object.values(sites).map(x=>x+'/*')
function sourceOf(tab) {
  if(!tab || tab.incognito || !tab.url) return null
  try { return Object.keys(sites).find(k=>new URL(tab.url).origin===sites[k]) } catch { return null }
}
// Detect navigation between listing a tab and selecting it. No page URL is
// included in a local handoff or returned to the desktop app.
function pageKey(tab) {
  let hash=2166136261
  for (const ch of new URL(tab.url).pathname) hash=Math.imul(hash^ch.codePointAt(0),16777619)
  return (hash>>>0).toString(36)
}
async function execute(tab,func,...args) {
  const [result]=await chrome.scripting.executeScript({target:{tabId:tab.id},func,args})
  if(!result?.result) throw new Error('网页没有响应')
  return result.result
}
async function perform(cmd) {
  if(cmd.op==='tabs') {
    const tabs=await chrome.tabs.query({url:match})
    return {tabs:tabs.filter(sourceOf).map(t=>({tab:t.id,pageKey:pageKey(t),title:(t.title||'').slice(0,140),source:sourceOf(t),time:t.lastAccessed||0}))}
  }
  if(!Object.hasOwn(sites,cmd.source)) return {error:'来源不匹配'}
  const origin=sites[cmd.source]
  if(cmd.op==='read') {
    const tab=await chrome.tabs.get(cmd.tab)
    if(sourceOf(tab)!==cmd.source || (cmd.pageKey && pageKey(tab)!==cmd.pageKey)) return {error:'网页已关闭或切换，请刷新后重新选择。'}
    return execute(tab,readConversation,origin)
  }
  if(cmd.op==='draft' && typeof cmd.text==='string' && cmd.text.trim()) {
    const tab=await chrome.tabs.create({url:origin+(cmd.source==='gemini'?'/app':'/'),active:true})
    try {
      await chrome.windows.update(tab.windowId,{focused:true})
      for(let i=0;i<36;i++) {
        await new Promise(r=>setTimeout(r,130))
        const current=await chrome.tabs.get(tab.id)
        if(current.url && sourceOf(current)!==cmd.source && !current.url.startsWith('about:')) break
        if(sourceOf(current)===cmd.source && (current.status==='complete'||i>20))
          return {opened:true,...await execute(current,placeDraft,origin,cmd.text)}
      }
    } catch {}
    return {opened:true,error:'网页正在加载或需要登录。'}
  }
  return {error:'无效的操作'}
}
let connection, retry
function connect() {
  if(connection) return connection
  clearTimeout(retry)
  const p=chrome.runtime.connectNative('local.relay.conversations')
  connection=p
  p.onMessage.addListener(async cmd=>{
    let reply
    try { reply=await perform(cmd) }
    catch { reply={error:'无法访问该标签页。请刷新或复制正文导入。'} }
    if(connection===p) p.postMessage({...reply,token:cmd.token})
  })
  p.onDisconnect.addListener(()=>{
    void chrome.runtime.lastError
    if(connection!==p) return
    connection=null
    chrome.action.setBadgeText({text:'!'})
    chrome.action.setTitle({title:'请在「对话接力」点网页连接，重新配置扩展。'})
    retry=setTimeout(connect,10000)
  })
  chrome.action.setBadgeText({text:''})
  chrome.action.setTitle({title:'把此页交给「对话接力」'})
  return p
}
chrome.runtime.onStartup.addListener(connect)
chrome.runtime.onInstalled.addListener(connect)
chrome.action.onClicked.addListener(tab=>{
  connect().postMessage({op:'show',tab:sourceOf(tab)?tab.id:0})
})
connect()

