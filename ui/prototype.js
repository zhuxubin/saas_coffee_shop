const board=query.get('board')
const switcher=()=>`<div class="switcher">${icon("cycle(-1)",'back','上一个角色',17)}${roleNames.map((n,i)=>btn('switchTo('+i+')',n,role===roles[i]?'on':'')).join('')}${icon('cycle(1)','arrow','下一个角色',17)}</div>`
let unmountAdmin
function draw(keep=false){
 const y=keep?document.querySelector('.scroll')?.scrollTop:0
 if(unmountAdmin){unmountAdmin();unmountAdmin=null}
 root.className=role
 document.getElementById('customerStyles').disabled=role!=='app'
 if(role!=='app'){
  root.replaceChildren()
  unmountAdmin=DoppioAdmin.mount(root, {platform:role==='admin',merchant,section,board,switchTo})
  return
 }
 root.innerHTML=mobile()+(board?'':switcher())
 const el=document.querySelector('.scroll')
 if(el) el.scrollTop=y||0
 fit()
}
function fit(){
 if(board)return
 let m=root.querySelector('.phone')
 if(m)m.style.zoom=innerWidth<=490?'':Math.min((innerHeight-116)/844,1.06)
}
function switchTo(i){
 if(roles[i]===role)return
 role=roles[i];modal='';section='overview';merchant=shopId;window.scrollTo(0,0)
 try{history.replaceState({},'','?variant='+role)}catch{}
 draw()
}
function cycle(n){switchTo((roles.indexOf(role)+n+3)%3)}
addEventListener('keydown',e=>{
 if(board||document.querySelector('.ant-modal-wrap,.ant-drawer-open')||
    e.target.closest('input,select,textarea,[contenteditable],.ant-menu,.ant-segmented,.ant-picker,.ant-select,.ant-tabs'))return
 if(e.key==='ArrowLeft'||e.key==='ArrowRight')cycle(e.key==='ArrowLeft'?-1:1)
 if(e.key==='Escape'&&modal)popup('')
})
addEventListener('resize',fit)
function mobileBoard(){
 const delivery=board==='delivery'
 const frames=delivery?['stores','checkout','checkout','progress']:['menu','detail','cart','progress']
 const names=delivery?['选择商家','预约配送','选择送达时段','配送进度']:['咖啡菜单','定制饮品','购物袋','取餐进度']
 root.className='board'
 mode=+delivery
 root.innerHTML=frames.map((p,i)=>{
 page=p;modal=delivery&&i===2?'time':''
 cart=i===0?[]:[0,1].map(k=>({...goods[k],qty:1,spec:k?'中杯 · 少冰':'中杯 · 热'}))
 slot=delivery?'10:30–11:00':''
 current={...orders[0],lines:cart,mode,step:delivery?2:1,time:slot||'09:56'}
 return `<article><header><b>0${i+1+(delivery?4:0)}</b>${names[i]}</header>${mobile()}</article>`
 }).join('')
}
function orderBoard(){
 root.className='board'
 current=orders[0]
 Object.assign(current,{mine:true,mode:1,fee:shops[0].fee,time:'10:30–11:00',step:2,
   lines:[0,1].map(id=>({...goods[id],qty:1,spec:id?'中杯 · 少冰':'中杯 · 热'}))})
 root.innerHTML=['history','progress','order'].map((p,i)=>{
  page=p
  return `<article><header><b>${String(9+i).padStart(2,'0')}</b>${['我的订单','查看进度','订单详情'][i]}</header>${mobile()}</article>`
 }).join('')
}
if(board==='history')orderBoard()
else if(['mobile','delivery'].includes(board))mobileBoard()
else{if(board)section=board;draw()}
