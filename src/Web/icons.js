'use strict'
const paths = {
 search:'M17 17l4 4 M18 10.5a7.5 7.5 0 1 1-15 0 7.5 7.5 0 1 1 15 0',
 sync:'M20 10a8.3 8.3 0 0 0-14-4L3.5 9 M3.5 4v5h5 M4 14a8.3 8.3 0 0 0 14 4l2.5-3 M20.5 20v-5h-5',
 arrow:'M4 12h16m-6-6 6 6-6 6',arrowdown:'M12 4v16m-6-6 6 6 6-6',
 external:'M6 18 18 6M7 6h11v11', down:'M6 9l6 6 6-6',
 copy:'M10 8h9a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-9a2 2 0 0 1-2-2v-9a2 2 0 0 1 2-2ZM4 16a1.5 1.5 0 0 1-1-1.5v-10A1.5 1.5 0 0 1 4.5 3H15a1.5 1.5 0 0 1 1.5 1.5',
 paste:'M8 5H5a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1V6a1 1 0 0 0-1-1h-3 M8 5a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2H8z M12 11v6m-3-3h6',
 plug:'M14 4l-2 2 6 6 2-2M13 7l4-4m0 8 4-4M7 10l7 7-2 2a5 5 0 0 1-7-7l2-2ZM6 18l-3 3m8-12-2 2m6 2-2 2',
 download:'M12 3v12m-5-5 5 5 5-5M4 16v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3',
 help:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M9.5 9a2.6 2.6 0 1 1 4.5 2c-1.5 1.5-2 1.5-2 3M12 17h.01',
 layers:'m12 3 10 5-10 5-10-5zM2 12l10 5 10-5M2 16l10 5 10-5',
 edit:'M12 5H6a2 2 0 0 0-2 2v11a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2v-6m-3-7 3 3M10 14l.5-3L18 3.5a2.1 2.1 0 0 1 3 3L13.5 14 10 15z',
 shield:'M12 2.7 20 6v5c0 5-3.2 8.5-8 10.5C7 19.5 4 16 4 11V6ZM8.5 12l2.3 2.3 5-5',
 folder:'M3 6q0-2 2-2h5l2 3h7q2 0 2 2v9q0 2-2 2H5q-2 0-2-2zM3 10h18',
 x:'M6 6l12 12M18 6 6 18',
 check:'m5 12 5 5L20 7',
 chat:'M20 12c0 5-4 8-9 8a9 9 0 0 1-4-.9L3 21l1.1-4.3A8.2 8.2 0 0 1 3 12a8.7 8.7 0 0 1 8.5-8.5C16.8 3.5 20 7.2 20 12Z',
 user:'M16 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0ZM4 21a8 7 0 0 1 16 0'
}
function svg(key) {
 return '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="'+paths[key]+'"/></svg>'
}
const logos={
 codex:'<path d="M4.9 17.5a5.7 5.7 0 0 1 .2-10.2A7.1 7.1 0 0 1 18.7 8a5.2 5.2 0 0 1 .5 10.3M7.3 10.6l2.9 2.7-2.9 2.6m5.3 0h4.1" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round"/>',
 gemini:'<path fill="currentColor" d="M12 0C13.3 7.2 16.8 10.7 24 12c-7.2 1.3-10.7 4.8-12 12C10.7 16.8 7.2 13.3 0 12 7.2 10.7 10.7 7.2 12 0Z"/>',
 antigravity:'<path d="M2 19.5C8.6 17.7 6.7 4.7 12 4.7s3.4 13 10 14.8" stroke="currentColor" stroke-width="3.8" stroke-linecap="round" fill="none"/>',
 gpt:Array.from({length:6},(_,i)=>'<path transform="rotate('+i*60+' 12 12)" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linejoin="round" d="M8.6 10V6.5a5 5 0 0 1 9.42-2.36L12 7.62V12"/>').join('')
}
function badge(k) {
 const inside=Object.hasOwn(logos,k)?'<svg viewBox="0 0 24 24" aria-hidden="true">'+logos[k]+'</svg>':svg('chat')
 return '<span class="mark '+(Object.hasOwn(logos,k)?k:'paste')+'">'+inside+'</span>'
}
document.querySelectorAll('[data-icon]').forEach(el=>el.innerHTML=svg(el.dataset.icon))

