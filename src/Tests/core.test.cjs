const {test}=require('node:test')
const assert=require('node:assert/strict')
require('../Web/core.js')
const r=globalThis.Relay
const platforms=['gpt','gemini','codex','antigravity']
for(const source of platforms)for(const target of platforms)if(source!==target){
  test(source+' → '+target+' → back, no duplicated wrapper',()=>{
    const raw=[{role:'user',text:'初始目标，保留 & + % 👍'},{role:'assistant',text:'第一轮实现\n\n方案'}]
    const prev=r.normalize(raw,source)
    const first=r.packet(r.select(prev.items),'继续第 2 步')
    const again=r.normalize([{role:'user',text:first},{role:'assistant',text:'第二轮实现'}],target)
    assert.deepEqual(again.items.map(m=>m.who),['user',source,'user',target])
    const second=r.packet(r.select(again.items))
    assert.equal((second.match(/记录开始/g)||[]).length,1)
    assert.equal((second.match(/初始目标/g)||[]).length,1)
    assert.equal((second.match(/继续第 2 步/g)||[]).length,1)
    assert.equal(r.parsePacket(second).length,4)
  })
}
test('long dialog protects first and last and does not split emoji',()=>{
 const items=Array.from({length:82},(_,i)=>({who:i%2?'codex':'user',text:i+' 开始 '+('👋'.repeat(i===81?14821:513))+' 结束 '+i}))
 const sel=r.select(items)
 const s=r.packet(sel)
 assert(s.length<=14400 && s.isWellFormed())
 assert(s.includes('0 开始') && s.includes('结束 81')&&s.includes('80 开始'))
 assert(sel.cuts>0 && sel.omitted>40 && s.includes('略去'))
 assert.equal(r.select(items,'all').rows.length,82)
 assert.equal(r.select(items,'recent').rows.length,6)
})
test('role labels and code fences survive copy/paste',()=>{
 const messages=r.pasted('你说：\n下一步\nChatGPT 说：\n~~~\nUser: code\n~~~\nYou said:\n测试结束')
 assert.equal(messages.length,3)
 assert.equal(messages[1].role,'assistant')
 assert(messages[1].text.includes('User: code'))
 const data=r.normalize(messages,'gpt')
 const draft=r.packet(r.select(data.items))
 assert.deepEqual(r.normalize(r.pasted(draft),'paste').items,data.items)
})
test('mask likely credentials, preserve non-secret text',()=>{
 const d=r.redact('token example\npassword = "longtesting"\nAuthorization: Bearer TEST_TOKEN_FOR_12345\nsk-'+'a'.repeat(24))
 assert.equal(d.count,3)
 assert(!d.text.includes('longtesting'))
 assert(!d.text.includes('TEST_TOKEN'))
 assert(d.text.startsWith('token example'))
})
test('trim control text from very long messages',()=>{
 const sel=r.select([{who:'user',text:'目标'+'测'.repeat(40000)+'结束'}])
 assert(sel.rows[0].text.endsWith('结束'))
 assert(sel.rows[0].text.startsWith('目标'))
})

test('mask short labels, quoted values and URL passwords',()=>{
  const out=r.redact('pw: dummy101\nPWD="test only"\n密码是abc123\nhttps://test:dummy@localhost')
  assert.equal(out.count,4)
  assert(!/dummy|test only|abc123/.test(out.text))
  assert.equal(r.redact(out.text).count,0)
})
test('filter automatic clipboard paths from the handoff',()=>{
  const value=r.normalize([{role:'user',text:'# Files mentioned by the user:\n## codex-clipboard-example.png: /tmp/demo.png\n## notes.md: /tmp/notes.md\n\n## My request:\n请继续整理'}],'codex').items[0].text
  assert(!value.includes('/tmp/') && !value.includes('clipboard'))
  assert(value.includes('notes.md') && value.includes('请继续整理'))
})
