// Only native hosts expose these commands. Browser diagnostics retain the browser frame.
const frame=document.querySelector('#controls')
const gtk=window.webkit?.messageHandlers
const win=typeof window.csFrame==='function'
let zoom=false
window.setZoom=value=>{
 zoom=value
 const btn=frame.querySelector('[data-window=csMax]')
 btn.title=value?'还原':'最大化'
 btn.setAttribute('aria-label',btn.title)
 btn.querySelector('svg').innerHTML=value?'<path d="M6 5V3h9v9h-2"/><rect x="3" y="6" width="9" height="9" rx="1"/>':'<rect x="3" y="3" width="12" height="12" rx="2"/>'
}
function command(name){
 if(win)window.csFrame(name)
 else gtk?.[name]?.postMessage(1)
}
if(win||gtk?.csMin){
 document.body.classList.add('desktop')
 frame.onclick=e=>{
  const button=e.target.closest('button')
  if(button)command(button.dataset.window)
 }
 if(win){
  const readZoom=()=>window.csFrame('status').then(window.setZoom)
  addEventListener('resize',readZoom)
  readZoom()
  const bar=document.querySelector('#drag')
  bar.ondblclick=()=>command('csMax')
  bar.onpointerdown=e=>{
   if(e.button!==0)return
   const x=e.clientX,y=e.clientY
   const drag=event=>{
    if(!(event.buttons&1))return
    if(Math.abs(x-event.clientX)+Math.abs(y-event.clientY)>4){
     removeEventListener('pointermove',drag);command('move')
    }
   }
   addEventListener('pointermove',drag)
   addEventListener('pointerup',()=>removeEventListener('pointermove',drag),{once:true})
  }
 }
 function edge(e){
  if(zoom)return ''
  return (e.clientY<6?'n':e.clientY>innerHeight-6?'s':'')+
    (e.clientX<6?'w':e.clientX>innerWidth-6?'e':'')
 }
 addEventListener('pointermove',e=>{
  const dir=edge(e)
  document.documentElement.style.cursor=dir?dir+'-resize':''
 })
 if(win)addEventListener('pointerdown',e=>{
  const dir=edge(e)
  if(dir&&e.button===0){e.preventDefault();e.stopPropagation();command(dir)}
 },true)
}
