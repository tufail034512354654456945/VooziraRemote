package main

const uiHTML = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">
<title>Voozira Remote</title><meta name="viewport" content="width=device-width,initial-scale=1">
<style>
*{box-sizing:border-box}body{font-family:Segoe UI,Arial,sans-serif;background:#111827;color:#f9fafb;margin:0}
header{background:#1f2937;padding:14px 22px;display:flex;align-items:center;gap:12px;border-bottom:3px solid #2563eb}
.logo{width:38px;height:38px;border-radius:9px;background:#2563eb;display:flex;align-items:center;justify-content:center;font-size:22px;font-weight:800}
header h1{font-size:21px;margin:0}header span{color:#9ca3af;font-size:13px}
main{display:grid;grid-template-columns:1fr 1fr;gap:18px;max-width:980px;margin:26px auto;padding:0 18px}
@media(max-width:720px){main{grid-template-columns:1fr}}
.card{background:#1f2937;border:1px solid #374151;border-radius:14px;padding:24px}
.card h2{margin:0 0 6px;font-size:17px}.sub{color:#9ca3af;font-size:13px;line-height:1.5}
#code{font-size:44px;letter-spacing:5px;font-weight:800;color:#38bdf8;margin:20px 0 8px;min-height:54px}
button{background:#2563eb;color:#fff;border:0;border-radius:9px;padding:12px 22px;font-size:16px;cursor:pointer;margin:6px 4px}
button.red{background:#dc2626}button.green{background:#16a34a}button.grey{background:#4b5563}
input{font-size:24px;padding:12px;border-radius:9px;border:2px solid #4b5563;background:#111827;color:#fff;text-align:center;letter-spacing:4px;width:100%;margin:16px 0 8px}
.status{color:#d1d5db;font-size:14px;min-height:20px;margin-top:10px}.warn{color:#fbbf24}
#acceptBox{display:none;background:#78350f;border-radius:10px;padding:14px;margin-top:14px}
#stage{display:none;position:fixed;inset:0;background:#000;z-index:50;flex-direction:column}
#stage.on{display:flex}
#toolbar{background:#1f2937;padding:8px 14px;display:flex;align-items:center;gap:10px}
#toolbar .grow{flex:1;color:#d1d5db;font-size:14px}
#toolbar button{padding:8px 16px;font-size:14px;margin:0}
#screenWrap{flex:1;display:flex;align-items:center;justify-content:center;overflow:hidden;background:#000}
#screen{width:100%;height:100%;object-fit:contain;cursor:default;background:#000;outline:none}
</style></head><body>
<header><div class="logo">V</div><div><h1>Voozira Remote</h1><span>Remote computer access with permission</span></div></header>
<main>
<section class="card"><h2>Your Address</h2>
<div class="sub">This is this computer's ID. It is created automatically. Give it to the person who will connect. Connection happens only after you press <b>Accept</b>.</div>
<div id="code">...</div><div class="status" id="hostStatus">ID ban raha hai...</div>
<div id="acceptBox"><p class="warn"><b>Koi is computer se connect hona chahta hai.</b> Accept karein?</p>
<button class="green" onclick="accept()">Accept</button><button class="red" onclick="reject()">Reject</button></div>
</section>
<section class="card"><h2>Remote Computer</h2>
<div class="sub">Enter the other computer's 9-digit ID, then press Connect. The other person must press Accept.</div>
<input id="joinCode" placeholder="123 456 789" maxlength="11" inputmode="numeric">
<button onclick="join()">Connect</button>
<div class="status" id="viewerStatus"></div>
</section>
</main>
<div id="stage">
<div id="toolbar"><b>Voozira Remote</b><span class="grow" id="stageInfo">Connecting...</span>
<button class="grey" onclick="goFull()">Full Screen</button>
<button class="red" onclick="disconnectViewer()">Disconnect</button></div>
<div id="screenWrap"><img id="screen" tabindex="0" alt="Remote screen"></div>
</div>
<script>
let pollTimer=null,frameTimer=null,viewing=false;
async function api(p,b){const r=await fetch(p,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(b||{})});return r.json()}
function fmt(c){return c?c.replace(/(\d{3})(\d{3})(\d{3})/,'$1 $2 $3'):'...'}
async function pollHost(){clearTimeout(pollTimer);try{const s=await api('/api/state');
 document.getElementById('code').textContent=fmt(s.code);
 const names={waiting_viewer:'Ready. Dusra banda is ID se connect kar sakta hai.',pending_accept:'Connection request aayi hai.',connected:'Connected hai. Screen share ho rahi hai.',registering:'ID ban raha hai...',disconnected:'ID ban raha hai...'};
 document.getElementById('hostStatus').textContent=(names[s.status]||('Status: '+s.status))+(s.error?' ('+s.error+')':'');
 document.getElementById('acceptBox').style.display=s.status==='pending_accept'?'block':'none';
 }catch(e){document.getElementById('hostStatus').textContent='Reconnecting...'}
 pollTimer=setTimeout(pollHost,1000)}
async function accept(){await api('/api/accept');pollHost()}
async function reject(){await api('/api/reject');pollHost()}
async function join(){const code=document.getElementById('joinCode').value.replace(/\D/g,'');
 if(code.length!==9){alert('9-digit ID likhein');return}
 const m=await api('/api/viewer_join',{code});if(!m.ok){alert(m.error||'ID ghalat hai');return}
 viewing=true;const st=document.getElementById('stage');st.classList.add('on');
 document.getElementById('stageInfo').textContent='ID '+fmt(code)+' - dusre computer par Accept dabayein';
 goFull();pollViewer()}
function goFull(){const st=document.getElementById('stage');if(st.requestFullscreen&&!document.fullscreenElement){st.requestFullscreen().catch(()=>{})}}
async function pollViewer(){if(!viewing)return;try{const s=await api('/api/viewer_status');
 if(s.status==='connected'){document.getElementById('stageInfo').textContent='Connected - full screen. Disconnect sirf aapke dabane par hoga.';
  document.getElementById('screen').focus();frameLoop();return}
 document.getElementById('stageInfo').textContent=s.status==='pending_accept'?'Connecting... dusre computer par Accept dabayein':'Reconnecting...';
 }catch(e){document.getElementById('stageInfo').textContent='Reconnecting...'}
 setTimeout(pollViewer,1000)}
function frameLoop(){if(!viewing)return;const img=document.getElementById('screen');
 const next=()=>{frameTimer=setTimeout(frameLoop,150)};
 img.onload=next;img.onerror=()=>{document.getElementById('stageInfo').textContent='Connected, screen ka intezar...';next()};
 img.src='/api/frame?t='+Date.now()}
async function disconnectViewer(){viewing=false;clearTimeout(frameTimer);
 if(document.fullscreenElement)document.exitFullscreen().catch(()=>{});
 document.getElementById('stage').classList.remove('on');
 await api('/api/disconnect',{target:'viewer'});
 document.getElementById('viewerStatus').textContent='Disconnect ho gaya.'}
const img=document.getElementById('screen');
function pos(e){const r=img.getBoundingClientRect();
 const ir=img.naturalWidth&&img.naturalHeight?img.naturalWidth/img.naturalHeight:16/9;
 const br=r.width/r.height;let w=r.width,h=r.height,ox=0,oy=0;
 if(br>ir){w=r.height*ir;ox=(r.width-w)/2}else{h=r.width/ir;oy=(r.height-h)/2}
 return{x:Math.min(1,Math.max(0,(e.clientX-r.left-ox)/w)),y:Math.min(1,Math.max(0,(e.clientY-r.top-oy)/h))}}
let lastMove=0;img.addEventListener('mousemove',e=>{const n=Date.now();if(viewing&&n-lastMove>60){lastMove=n;api('/api/input',{type:'move',...pos(e)})}});
img.addEventListener('mousedown',e=>{img.focus();api('/api/input',{type:'down',button:e.button,...pos(e)})});
img.addEventListener('mouseup',e=>api('/api/input',{type:'up',button:e.button,...pos(e)}));
img.addEventListener('wheel',e=>{e.preventDefault();api('/api/input',{type:'wheel',delta:e.deltaY})},{passive:false});
img.addEventListener('keydown',e=>{e.preventDefault();api('/api/input',{type:'key',key:e.key,code:e.code,down:true})});
img.addEventListener('keyup',e=>{e.preventDefault();api('/api/input',{type:'key',key:e.key,code:e.code,down:false})});
img.addEventListener('contextmenu',e=>e.preventDefault());
document.getElementById('joinCode').addEventListener('keydown',e=>{if(e.key==='Enter')join()});
pollHost();
</script></body></html>`
