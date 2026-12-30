'use strict'
const $=(s,r=document)=>r.querySelector(s), all=(s,r=document)=>[...r.querySelectorAll(s)]
const esc=s=>String(s??'').replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;')
const bj=ms=>new Date(ms+28800000).toISOString()
const today=(n=0)=>bj(Date.now()+n*86400000).slice(0,10)
const dateText=d=>Number(d.slice(5,7))+' 月 '+Number(d.slice(-2))+' 日'
const rail=$('.fixtureList'), view=$('#view')
let prefs={}
try{prefs=JSON.parse(localStorage.getItem('courtside')||'{}')}catch{}
const save=()=>localStorage.setItem('courtside',JSON.stringify(prefs))
const boards=new Map(), pending=new Map()
let day=today(),lastDay=day,focusID='',tracked=[],mine=false,metric='Points',search='',hoverTimer,timer,serial=0
const route=()=>location.hash.slice(1)||'home'
const club=id=>teams[id-37]
const crest=id=>'<img class="crest" src="teams/'+id+'.svg" alt="">'
const team=id=>'<a class="teamlink" href="#team/'+id+'">'+crest(id)+club(id).name+'</a>'
function portrait(t,leader=false){
 const id=leader?t.TeamLeader?.PersonID:t.MarqueePlayer||t.TeamLeader?.PersonID
 const n=t.TeamID-1610612700
 if(!/^[0-9]{4,9}$/.test(id))return crest(n)
 return '<img class="face" data-player="'+id+'" data-team="'+n+'" src="players/'+id+'.png" alt="">'
}
document.addEventListener('error',e=>{
 const img=e.target
 if(!img.dataset?.player)return
 if(!img.dataset.remote){
  img.dataset.remote='1'
  img.src='https://cdn.nba.com/headshots/nba/latest/1040x760/'+img.dataset.player+'.png'
 }else img.outerHTML=crest(+img.dataset.team)
},true)
function normalize(g,date){
 const start=Date.parse(g.GameTimeUTC)
 return {...g,date,start,id:g.GameID,a:g.AwayTeam.TeamID-1610612700,b:g.HomeTeam.TeamID-1610612700,
  time:bj(start).slice(11,16),done:g.GameStatus===3,live:g.GameStatus===2}
}
const games=()=>boards.get(day)?.games||[]
const byID=id=>[...boards.values()].flatMap(b=>b.games).find(g=>g.id===id)
const favorite=g=>prefs['fav'+g.a]||prefs['fav'+g.b]
const visible=()=>games().filter(g=>!mine||favorite(g))
const stale=g=>boards.get(g.date)?.stale
const score=g=>g.GameStatus===1?g.time:prefs.privacy?'—':g.AwayTeam.Score+' – '+g.HomeTeam.Score
function state(g){
 if(g.done)return '已结束'
 if(stale(g))return '缓存'
 if(!g.live)return /postpon|delay|cancel/i.test(g.GameStatusText)?'赛程调整':'未开赛'
 const m=g.GameClock.match(/PT(\d+)M(\d+)/)
 return (g.Period>4?'加时'+(g.Period-4):'第'+g.Period+'节')+(m?' '+m[1].padStart(2,'0')+':'+m[2].padStart(2,'0'):'')
}
function book(g){
 if(g.GameStatus!==1||g.start<=Date.now())return ''
 return '<button class="book pill" data-book="'+g.id+'">'+(prefs['alarm'+g.id]?'已预约':'预约')+'</button>'
}
function follow(id){return '<button class="toggle" aria-pressed="'+!!prefs['fav'+id]+'" data-fav="'+id+'">'+(prefs['fav'+id]?'已关注':'＋ 关注')+'</button>'}
function side(id,n,g){return '<div class="side">'+crest(id)+club(id).name+'<b class="result">'+(g.GameStatus>1&&!prefs.privacy?n:'')+'</b></div>'}
function ticket(g){
 return '<article class="ticket '+(g.live&&!stale(g)?'live':'')+'" data-id="'+g.id+'"><a class="gameLink" href="#game/'+g.id+'"><time>'+(g.done?"已结束":g.live?state(g):g.time)+'</time><span class="state">'+(g.done?'图文 / 数据':g.live&&!stale(g)?'比赛中':book(g)?'':state(g))+'</span></a>'+book(g)+side(g.a,g.AwayTeam.Score,g)+side(g.b,g.HomeTeam.Score,g)+'</article>'
}
function hero(g){
 const root=$('#feature')
 focusID=g?.id||''
 all('.ticket').forEach(t=>t.classList.toggle('selected',t.dataset.id===focusID))
 $('#dots').innerHTML=visible().map(v=>'<i class="'+(v.id===focusID?'active':'')+'"></i>').join('')
 if(!g){delete root.dataset.id;root.innerHTML='<div class="empty">'+(mine?'暂无关注球队的比赛':!boards.has(day)?'同步赛程中…':boards.get(day).stale?'赛程暂时不可用':'当天没有比赛')+'</div>';return}
 const a=club(g.a),b=club(g.b)
 const html='<div class="bill" style="--away:#'+a.color+';--host:#'+b.color+'"><div class="stars" data-left="'+a.abbr+'" data-right="'+b.abbr+'">'+portrait(g.AwayTeam)+portrait(g.HomeTeam)+'</div><a class="feature" href="#game/'+g.id+'"><div class="teams"><span>'+crest(g.a)+a.name+'</span><em>VS</em><span>'+crest(g.b)+b.name+'</span></div><div class="tipoff">'+score(g)+'</div><small>'+state(g)+'</small><div class="open">进入比赛　›</div></a></div>'
 if(root.dataset.id===g.id&&$('.tipoff',root)){
  $('.tipoff',root).textContent=score(g);$('small',root).textContent=state(g)
 }else{root.dataset.id=g.id;root.innerHTML=html}
}
function home(){
 const rows=visible(),x=rail.scrollLeft,initial=!rows.some(g=>g.id===focusID)
 $('#dateLink').textContent=dateText(day)+'　⌄'
 $('.trackBtn').hidden=games().length<2
 $('.carousel').hidden=rows.length<2
 $('.rail').hidden=!rows.length
 const list=rows.map(ticket).join('')
 if(list!==rail.dataset.content){rail.innerHTML=list;rail.dataset.content=list;rail.scrollLeft=x}
 const rank=g=>(g.live?100:0)+(favorite(g)?20:0)-Math.abs(g.start-Date.now())/3600000
 hero(rows.find(g=>g.id===focusID)||rows.sort((a,b)=>rank(b)-rank(a))[0])
 sizeRail(initial)
}
function sizeRail(reveal=true){
 if(!rail.clientWidth)return
 const gap=parseFloat(getComputedStyle(rail).columnGap)
 const desired=Math.max(198,Math.min(410,innerWidth*.087+86))
 const columns=Math.max(1, Math.min(rail.childElementCount,Math.floor((rail.clientWidth+gap)/(desired+gap))))
 rail.style.setProperty('--count',columns)
 rail.parentElement.classList.toggle('fits',rail.childElementCount<=columns)
 const card=$('.ticket.selected')
 if(reveal&&card){
  const c=card.getBoundingClientRect(),r=rail.getBoundingClientRect()
  if(c.right>r.right+1)rail.scrollLeft+=c.right-r.right
  if(c.left<r.left-1)rail.scrollLeft+=c.left-r.left
 }
 updateRail()
}
function updateRail(){
 $('#railPrev').disabled=rail.scrollLeft<=1
 $('#railNext').disabled=rail.scrollLeft>=rail.scrollWidth-rail.clientWidth-1
}
function step(n){
 const rows=visible()
 if(!rows.length)return
 hero(rows[(rows.findIndex(g=>g.id===focusID)+rows.length+n)%rows.length])
 $('.ticket.selected')?.scrollIntoView({inline:'nearest',block:'nearest',behavior:motion()})
}
const motion=()=>prefs.calm||matchMedia('(prefers-reduced-motion:reduce)').matches?'instant':'smooth'
rail.onpointerover=e=>{
 const card=e.target.closest('.ticket')
 if(!card||card.contains(e.relatedTarget)||$('#home').classList.contains('resizing'))return
 clearTimeout(hoverTimer)
 hoverTimer=setTimeout(()=>{if(card.matches(':hover'))hero(byID(card.dataset.id))},120)
}
rail.onfocusin=e=>{const card=e.target.closest('.ticket');if(card)hero(byID(card.dataset.id))}
rail.onscroll=updateRail
for(const [suffix,n] of [['Prev',-1],['Next',1]]){
 $('#rail'+suffix).onclick=()=>rail.scrollBy({left:n*(rail.clientWidth+parseFloat(getComputedStyle(rail).columnGap)),behavior:motion()})
 $('#'+suffix.toLowerCase()+'Game').onclick=()=>step(n)
}
$('.filters').onchange=()=>{mine=$('#favFilter').checked;rail.scrollLeft=0;home()}
function calendar(){
 $('#days').innerHTML='<h2>比赛日 · 北京时间</h2><div class="dates">'+Array.from({length:7},(_,k)=>{
  const d=today(k-3)
  return '<button data-day="'+d+'" class="'+(d===day?'on':'')+'">'+(d===today()?'今天':'日一二三四五六'[new Date(d).getUTCDay()])+'<b>'+Number(d.slice(-2))+'</b></button>'
 }).join('')+'</div>'
 $('#days').showModal()
}
$('#dateLink').onclick=calendar
function back(title){return '<div class="upper"><button data-back aria-label="返回">‹</button><h2>'+title+'</h2></div>'}
function fixture(g){
 return '<a class="fixture" href="#game/'+g.id+'"><span class="pair"><span class="club">'+crest(g.a)+club(g.a).name+'</span><span class="club">'+crest(g.b)+club(g.b).name+'</span></span><span class="clock">'+(g.live?state(g):'')+'<b>'+score(g)+'</b></span></a>'
}
function recent(id,except){
 const list=[...boards.values()].flatMap(b=>b.games).filter(g=>g.id!==except&&(g.a===id||g.b===id)).sort((a,b)=>a.start-b.start)
 return '<div class="box"><div class="statrow">'+team(id)+follow(id)+'</div>'+list.map(g=>'<h3>'+dateText(g.date)+'</h3>'+fixture(g)).join('')+'</div>'
}
function report(g){
 if(prefs.privacy||g.GameStatus===1)return ''
 const a=g.AwayTeam.Periods||[],b=g.HomeTeam.Periods||[],count=Math.min(g.Period,a.length,b.length)
 if(!count)return '<div class="box">分节数据暂未更新</div>'
 let l=0,r=0,story='',bars='',gap=[0]
 const peak=Math.max(1,...a.concat(b).map(q=>q.Score))
 for(let i=0;i<count;i++){
  const x=a[i].Score,y=b[i].Score,label=i<4?'第'+(i+1)+'节':'加时'+(i-3)
  l+=x;r+=y
  const action=l===r?'双方战平':club(l>r?g.a:g.b).name+((l-r)*gap.at(-1)<0?'反超 ':'领先 ')+Math.abs(l-r)+' 分'
  gap.push(l-r)
  story+='<div class="period"><span>'+label+'</span><strong>'+action+'</strong><b>'+l+' – '+r+'</b></div>'
  bars+='<div class="splitPoints"><b>'+x+'</b><i style="--w:'+100*x/peak+'%"></i><span>'+label+'</span><i style="--w:'+100*y/peak+'%"></i><b>'+y+'</b></div>'
 }
 const max=Math.max(1,...gap.map(Math.abs)),points=gap.map((v,i)=>[25+350*i/count,82-50*v/max])
 const chart='<svg viewBox="0 0 400 195"><path d="M20 82H380" stroke="#62768c" stroke-dasharray="5 6"/><polyline points="'+points.join(' ')+'" stroke="#91d9fa" stroke-width="3" fill="none"/>'+points.map(([x,y],i)=>'<circle cx="'+x+'" cy="'+y+'" r="5" fill="#a2deff"/><text x="'+x+'" y="'+(y-12)+'">'+(gap[i]>0?'+':'')+gap[i]+'</text><text x="'+x+'" y="183">'+(!i?'开场':i>4?'OT'+(i-4):'Q'+i)+'</text>').join('')+'</svg>'
 return '<div class="twocol recapBox"><div class="box"><h2>逐节回顾</h2>'+story+'</div><div class="box"><div class="row"><h2>分节得分</h2><div class="matchKey"><span>'+crest(g.a)+'</span><span>'+crest(g.b)+'</span></div></div>'+bars+'</div><div class="box trend"><h2>'+club(g.a).name+'分差走势</h2>'+chart+'</div></div>'
}
function detail(g){
 if(!g)return back('比赛')+'正在查询比赛…'
 return back('比赛详情')+'<div class="summary"><div>'+dateText(g.date)+' · '+state(g)+'</div><div class="duel">'+team(g.a)+'<strong>'+score(g)+'</strong>'+team(g.b)+'</div><div class="row">'+book(g)+(g.GameStatus>1&&!prefs.privacy?'<button class="pill reportBtn" data-report>图文 / 数据</button>':'')+'<button class="pill" data-channels>观赛渠道</button></div></div><section class="report" hidden>'+report(g)+'</section><div class="twocol">'+recent(g.a,g.id)+recent(g.b,g.id)+'</div>'
}
function dual(){
 const list=games()
 tracked=tracked.filter(id=>list.some(g=>g.id===id))
 tracked=[...new Set([...tracked,focusID,...list.map(g=>g.id)].filter(Boolean))].slice(0,2)
 return back('双场追踪')+'<div class="watchgrid">'+tracked.map(id=>{
  const g=byID(id)
  return '<section class="watch"><a class="watchtop" href="#game/'+id+'">'+state(g)+'<div class="duel"><span>'+crest(g.a)+club(g.a).name+'</span><strong>'+score(g)+'</strong><span>'+crest(g.b)+club(g.b).name+'</span></div></a><div class="watchbody">'+recent(g.a,id)+recent(g.b,id)+'</div></section>'
 }).join('')+'</div><div class="swap">'+list.map(g=>'<button class="'+(tracked.includes(g.id)?'on':'')+'" data-swap="'+g.id+'" title="'+club(g.a).name+' vs '+club(g.b).name+'">'+crest(g.a)+crest(g.b)+'</button>').join('')+'</div>'
}
function directory(){
 return '<h1>球队</h1><input type="search" class="search" placeholder="搜索球队或缩写" value="'+esc(search)+'"><div class="twocol">'+[true,false].map(w=>'<div class="box"><h2>'+(w?'西部':'东部')+'</h2>'+teams.filter(t=>t.west===w).map(t=>'<div class="statrow" data-search="'+t.name+t.abbr+'">'+team(t.id)+follow(t.id)+'</div>').join('')+'</div>').join('')+'</div>'
}
const metrics={Points:'得分',Rebounds:'篮板',Assists:'助攻',Steals:'抢断',Blocks:'盖帽'}
function representatives(){
 return games().filter(g=>g.GameStatus>1).flatMap(g=>[g.AwayTeam,g.HomeTeam]).filter(t=>t.TeamLeader?.PersonID&&t.TeamLeader.Name)
}
function leaders(id){
 const rows=representatives().filter(t=>!id||String(t.TeamLeader.PersonID)===id).sort((a,b)=>Number(b.TeamLeader[metric])-Number(a.TeamLeader[metric]))
 if(id&&rows.length){
  const t=rows[0],p=t.TeamLeader
  return back('本场球员数据')+'<div class="profile">'+portrait(t,true)+'<h1>'+esc(p.Name)+'</h1>'+team(t.TeamID-1610612700)+'<button class="pill" data-star="'+id+'">'+(prefs['star'+id]?'已收藏':'收藏')+'</button></div><div class="box">'+Object.entries(metrics).map(([k,n])=>'<div class="statrow">'+n+'<b>'+esc(p[k]||'—')+'</b></div>').join('')+'</div>'
 }
 return '<div class="row"><h1>各队本场代表球员</h1><button class="pill" data-calendar>'+dateText(day)+'　⌄</button></div><div class="chips">'+Object.entries(metrics).map(([k,n])=>'<button data-metric="'+k+'" class="'+(metric===k?'on':'')+'">'+n+'</button>').join('')+'</div><div class="box">'+(rows.map((t,i)=>'<a class="statrow" href="#player/'+t.TeamLeader.PersonID+'"><span>'+(i+1)+portrait(t,true)+esc(t.TeamLeader.Name)+crest(t.TeamID-1610612700)+'</span><b>'+esc(t.TeamLeader[metric]||'—')+'</b></a>').join('')||'本日暂无球员数据')+'</div>'
}
function me(){
 return '<h1>我的</h1><div class="twocol"><div class="box"><div class="row"><h2>我的球队</h2><a href="#teams">管理 ›</a></div>'+teams.filter(t=>prefs['fav'+t.id]).map(t=>'<div class="statrow">'+team(t.id)+follow(t.id)+'</div>').join('')+'<h3>收藏球员</h3>'+Object.keys(prefs).filter(k=>k.startsWith('star')&&prefs[k]).map(k=>'<div class="statrow">'+esc(prefs[k])+'<button data-star="'+k.slice(4)+'">取消收藏</button></div>').join('')+'</div><div class="box"><h2>观赛设置</h2>'+[['privacy','防剧透'],['calm','减少动效']].map(([k,n])=>'<div class="statrow">'+n+'<button data-pref="'+k+'" class="toggle">'+(prefs[k]?'已开启':'已关闭')+'</button></div>').join('')+'<h3>应用内开赛提醒</h3><select id="lead">'+[5,15,30].map(n=>'<option value="'+n+'" '+(n===(prefs.lead||15)?'selected':'')+'>提前 '+n+' 分钟</option>').join('')+'</select>'+Object.entries(prefs).filter(([k,v])=>k.startsWith('alarm')&&v?.start>Date.now()).map(([k,v])=>'<div class="statrow">'+esc(v.name)+' '+esc(v.time)+'<button data-book="'+k.slice(5)+'">取消</button></div>').join('')+'</div></div>'
}
function applySearch(){all('[data-search]').forEach(row=>row.hidden=!row.dataset.search.includes(search.trim().toUpperCase()))}
function updatePage(){
 const max=document.documentElement.scrollHeight-innerHeight
 $('.paging').hidden=max<3
 $('.paging button').disabled=scrollY<=1
 $('.paging button:last-child').disabled=scrollY>=max-1
}
function render(){
 const [tab,id]=route().split('/'),isHome=tab==='home'
 $('#home').hidden=!isHome;view.hidden=isHome
 document.body.classList.toggle('calm',!!prefs.calm)
 const current=({team:'teams',player:'leaders',game:'home',dual:'home'})[tab]||tab
 all('.dock a').forEach(a=>a.hash==='#'+current?a.setAttribute('aria-current','page'):a.removeAttribute('aria-current'))
 const board=boards.get(day)
 $('#sync').classList.toggle('warn',!!board?.stale)
 $('#sync').textContent=!board?'同步中':board.stale?(board.games.length?'离线缓存':'重试'):'已同步'
 $('#sync').title=board?.at?'上次获取 '+new Date(board.at).toLocaleString()+' · 点击刷新':'重新获取赛况'
 if(isHome)home()
 else{
  const expanded=$('.report:not([hidden])',view)&&view.dataset.route===route()
  const body=tab==='teams'?directory():tab==='team'&&club(+id)?back('近期比赛')+recent(+id):tab==='me'?me():tab==='dual'?dual():tab==='game'?detail(byID(id)):leaders(id)
  const html='<section class="pad">'+(board?.stale?'<button class="warn" data-refresh>连接中断 · 重新同步</button>':'')+body+'</section>'
  if(view._html!==html){
   view.innerHTML=html;view._html=html;view.dataset.route=route()
   if(expanded&&$('.reportBtn'))toggleReport()
   applySearch()
  }
 }
 updatePage()
}
function toggleReport(){
 const p=$('.report');p.hidden=!p.hidden
 $('.reportBtn').textContent=p.hidden?'图文 / 数据':'收起图文'
}
function navigate(){
 clearTimeout(hoverTimer)
 render();scrollTo(0,0)
 if(/^game|^team|^dual/.test(route()))loadWeek()
}
function loadWeek(){
 for(let i=-3;i<=3;i++){
  const d=today(i)
  if(d!==day&&!boards.has(d))load(d).then(()=>{if(route()!=='home')render()})
 }
}
async function load(d){
 if(pending.has(d))return pending.get(d)
 const job=(async()=>{
  try{
   const res=await fetch('/api/board?date='+d,{signal:AbortSignal.timeout(14000)})
   if(!res.ok)throw Error('board')
   const data=await res.json()
   if(data.Date!==d)throw Error('date')
   boards.set(d,{games:data.Games.map(g=>normalize(g,d)),at:data.At,stale:data.Stale})
  }catch{boards.set(d,{...(boards.get(d)||{games:[]}),stale:true})}
  finally{pending.delete(d)}
 })()
 pending.set(d,job)
 return job
}
async function sync(){
 const version=++serial
 clearTimeout(timer)
 if(lastDay!==today()){
  if(day===lastDay)day=today()
  lastDay=today()
  tracked=[];focusID=''
 }
 const d=day,activeGame=route().startsWith('game/')&&byID(route().split('/')[1])
 const targets=new Set([d,today()])
 if(activeGame)targets.add(activeGame.date)
 await Promise.all([...targets].map(load))
 if(version!==serial)return
 render()
 if(route().startsWith('game/')&&!activeGame)loadWeek()
 timer=setTimeout(sync,10000)
}
function checkAlerts(){
 for(const [k,v] of Object.entries(prefs)){
  if(!k.startsWith('alarm')||!v)continue
  const current=byID(k.slice(5))
  if(current){v.start=current.start;v.time=dateText(current.date)+" "+current.time}
  if(v.start<=Date.now()){delete prefs[k];save()}
  else if(!v.sent&&v.start-Date.now()<=(prefs.lead||15)*60000){
   $('#alert').hidden=false;$('#alert').textContent=v.name+' 即将开赛'
   setTimeout(()=>$('#alert').hidden=true,12000)
   v.sent=true;save()
  }
 }
}
document.addEventListener('click',e=>{
 const t=e.target.closest('button,a')
 if(!t)return
 const d=t.dataset
 if(t.matches('.gameLink'))hero(byID(t.closest('.ticket').dataset.id))
 if(t.id==='sync'||'refresh' in d)return sync()
 if(t.id==='dateLink'||'calendar'in d)return calendar()
 if('day'in d){
  day=d.day;focusID='';tracked=[];rail.scrollLeft=0;$('#days').close();render();sync();return
 }
 if('back'in d){if(history.length>1)history.back();else location.hash='home';return}
 if('channels'in d)return $('#channels').showModal()
 if('close'in d)return $('#channels').close()
 if(d.open)return fetch('/open/'+d.open,{method:'POST',headers:{'X-Courtside':'1'}})
 if('report'in d)return toggleReport()
 if(d.swap){
  const k=tracked.indexOf(d.swap)
  if(k===-1)tracked[1]=d.swap
  else if(games().length>2)tracked[k]=games().find(g=>!tracked.includes(g.id)).id
 }else if(d.metric)metric=d.metric
 else if(d.book){
  const key='alarm'+d.book,g=byID(d.book)
  if(prefs[key])delete prefs[key]
  else if(g)prefs[key]={name:club(g.a).name+' vs '+club(g.b).name,start:g.start,time:dateText(g.date)+' '+g.time}
 }else if(d.star){
  const key='star'+d.star
  if(prefs[key])delete prefs[key]
  else prefs[key]=representatives().find(t=>String(t.TeamLeader.PersonID)===d.star)?.TeamLeader.Name
 }else if(d.fav||d.pref){
  const k=d.pref||'fav'+d.fav;prefs[k]=!prefs[k]
 }else return
 save();render()
})
document.oninput=e=>{if(e.target.matches('.search')){search=e.target.value;applySearch()}}
document.onchange=e=>{if(e.target.id==='lead'){prefs.lead=Number(e.target.value);save()}}
addEventListener('keydown',e=>{
 if(e.target.matches('input,select')||$('dialog[open]')||e.metaKey||e.ctrlKey||e.altKey)return
 if(/^[1-4]$/.test(e.key))all('.dock a')[Number(e.key)-1].click()
 if(e.key==='Escape')$('[data-back]')?.click()
 if(e.key.toLowerCase()==='d'&&games().length>=2)location.hash='dual'
 if(route()==='home'&&['ArrowRight','ArrowLeft'].includes(e.key))step(e.key==='ArrowRight'?1:-1)
})
all('.paging button').forEach((el,i)=>el.onclick=()=>scrollBy({top:(i?1:-1)*innerHeight*.8,behavior:motion()}))
addEventListener('scroll',updatePage,{passive:true})
let resizeTimer,resizeFrame
addEventListener('resize',()=>{
 clearTimeout(hoverTimer)
 $('#home').classList.add('resizing')
 clearTimeout(resizeTimer)
 cancelAnimationFrame(resizeFrame)
 resizeFrame=requestAnimationFrame(()=>{sizeRail();updatePage()})
 resizeTimer=setTimeout(()=>$('#home').classList.remove('resizing'),180)
})
addEventListener('hashchange',navigate)
addEventListener('online',sync)
addEventListener('focus',sync)
setInterval(checkAlerts,10000)
navigate();sync()
