// These functions run on request in the isolated world of one selected tab.
// They must be self-contained because chrome.scripting serializes each function.
function readConversation(origin) {
  if (location.origin!==origin || !['https://chatgpt.com','https://gemini.google.com'].includes(origin))
    return {error:'网页已切换，请刷新后重试。'}
  const gpt=origin==='https://chatgpt.com'
  const root=document.querySelector('main') || document.body
  const query=gpt ? '[data-message-author-role="user"],[data-message-author-role="assistant"]'
    : 'user-query, model-response, [data-message-author-role="user"], [data-message-author-role="assistant"]'
  const messages=[]
  for(const block of root.querySelectorAll(query)) {
    if(block.parentElement.closest(query) || block.closest('[aria-hidden="true"],[hidden],nav,aside')) continue
    const user=block.matches('user-query,[data-message-author-role="user"]')
    let content
    if (gpt) content=block.querySelector(user ? '.whitespace-pre-wrap, [data-testid="user-message"]' : '.markdown, .prose')
    else content=block.querySelector(user ? '.query-text, user-query-content, .user-query-container' :
      'message-content.model-response-text, .response-content message-content, message-content, .markdown')
    const container=content||block
    const clone=container.cloneNode(true)
    clone.querySelectorAll('button,svg,img,video,audio,style,script,noscript,[aria-hidden="true"],[hidden],.sr-only,.cdk-visually-hidden,[role="toolbar"],.thoughts-container,model-thoughts,thinking-panel,[data-testid*="thinking"],.buttons,copy-button,.avatar').forEach(node=>node.remove())
    for(const pre of clone.querySelectorAll('pre')) {
      const code=pre.querySelector('code')||pre
      pre.replaceWith(document.createTextNode('\n```\n'+code.textContent+'\n```\n'))
    }
    for(const br of clone.querySelectorAll('br')) br.replaceWith('\n')
    for(const n of clone.querySelectorAll('p,li,div,h1,h2,h3,h4,blockquote,tr')) n.append('\n')
    for(const td of clone.querySelectorAll('th,td')) td.append('\t')
    const text=clone.textContent.replace(/\u200b/g,'').replace(/\r\n/g,'\n').replace(/\n{3,}/g,'\n\n').trim()
    if(text) messages.push({role:user?'user':'assistant',text})
  }
  if(!messages.length) return {error:'此页没有识别到对话。请打开一条聊天，或在网页复制正文后回到接力按 ⌘V。'}
  if(messages.reduce((n,m)=>n+m.text.length,0)>1800000) return {error:'页面过长，请选择要继续的部分复制后导入。'}
  return {messages}
}

async function placeDraft(origin, text) {
  const gpt=origin==='https://chatgpt.com'
  if (!gpt && origin!=='https://gemini.google.com') return {error:'目标站点不匹配。'}
  const q=gpt ? '#prompt-textarea[contenteditable="true"], textarea#prompt-textarea, textarea[data-testid="prompt-textarea"]'
              : 'rich-textarea [contenteditable="true"], .ql-editor[contenteditable="true"], [data-test-id="input-area"] [contenteditable="true"]'
  const norm=s=>String(s||'').replace(/[\u200b\u00a0\s]+/g,'')
  for(let i=0;i<45;i++) {
    if(location.origin!==origin) return {error:'目标网页已跳转。'}
    const editor=Array.from(document.querySelectorAll(q)).find(n=>n.getClientRects().length && !n.disabled)
    if(editor) {
      const area=editor.tagName==='TEXTAREA'
      const value=()=>area ? editor.value : editor.innerText
      if(norm(value()) || editor.querySelector('img, [contenteditable="false"]')) return {error:'输入框有草稿，已保留原内容。'}
      editor.focus()
      if (document.activeElement!==editor) return {error:'输入框尚未就绪。'}
      if(area) {
        Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype,'value').set.call(editor,text)
        editor.dispatchEvent(new Event('input',{bubbles:true}))
      } else {
        const data=new DataTransfer()
        data.setData('text/plain',text)
        editor.dispatchEvent(new ClipboardEvent('paste',{bubbles:true,cancelable:true,clipboardData:data}))
        await new Promise(r=>setTimeout(r,90))
        if (!norm(value()) && document.activeElement===editor)
          document.execCommand('insertText',false,text)
      }
      await new Promise(r=>setTimeout(r,200))
      // Never send an Enter key or click a submit control.
      return norm(value())===norm(text) ? {filled:true} : {error:'网页没有确认完整草稿。请检查输入框。'}
    }
    await new Promise(r=>setTimeout(r,180))
  }
  return {error:'未找到输入框，请确认已登录。'}
}

