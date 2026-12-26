'use strict'
window.waiting=__INITIAL_TAB__
const windowsRelay=(()=>{
 const secret='__RELAY_CAP__'
 let seq=0
 const pending=new Map()
 window.relayResult=(n,data,reason)=>{
   const wait=pending.get(n)
   if(!wait)return
   pending.delete(n)
   if(reason)wait.reject(new Error(reason))
   else wait.resolve(data||{})
 }
 const file=()=>new Promise((resolve,reject)=>{
   const input=document.createElement('input')
   input.type='file'
   input.accept='.txt,.md,.markdown,text/plain,text/markdown'
   input.oncancel=()=>resolve({})
   input.onchange=async()=>{
     const f=input.files[0]
     if(!f)return resolve({})
     if(f.size>6000000)return reject(new Error('请导入小于 6 MB 的文件。'))
     try{
       const text=new TextDecoder('utf-8',{fatal:true}).decode(await f.arrayBuffer())
       resolve({text,name:f.name.replace(/\.[^.]+$/,'')})
     }catch{reject(new Error('请选择 UTF-8 编码的 TXT 或 Markdown 文件。'))}
   }
   input.click()
 })
 window.addEventListener('dragover',e=>e.preventDefault())
 window.addEventListener('drop',e=>e.preventDefault())
 window.addEventListener('focus',()=>window.returned?.())
 document.addEventListener('keydown',e=>{
   if(e.key==='F5'){e.preventDefault();window.menuAction?.('refresh');return}
   if(!e.ctrlKey||e.altKey||e.shiftKey)return
   const name=({n:'import',f:'search',o:'file',p:'preview',r:'refresh',enter:'send'})[e.key.toLowerCase()]
   if(name){e.preventDefault();window.menuAction?.(name)}
 })
 document.getElementById('removeHost').onclick=async()=>{
   try{
    await windowsRelay('remove')
    document.getElementById('connstate').textContent='已移除连接配置。请在 Chrome 移除扩展并重启浏览器。'
   }catch(e){issue(e)}
 }
 return (op,params={})=>{
   if(op==='file')return file()
   const n=++seq
   return new Promise((resolve,reject)=>{
     pending.set(n,{resolve,reject})
     const start=async()=>{
       for(let i=0;i<60&&!window.relayRequest;i++)await new Promise(r=>setTimeout(r,30))
       await window.relayRequest(secret,n,{op,...params})
     }
     start().catch(e=>{pending.delete(n);reject(e)})
   })
 }
})()
