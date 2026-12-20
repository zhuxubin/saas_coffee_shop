// Doppio 交互原型。三种角色共用内存中的示例数据，通过 ?variant=app|shop|admin 切换。
const icons={
 bag:'M4 7h16l1 13a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1L4 7Zm0 0 2-4h12l2 4M8.5 11a3.5 3.5 0 1 0 7 0',
 pin:'M20 10c0 5-8 12-8 12S4 15 4 10a8 8 0 0 1 16 0ZM15 10a3 3 0 1 1-6 0 3 3 0 1 1 6 0',
 down:'m6 9 6 6 6-6',next:'m9 6 6 6-6 6',up:'M5 19 19 5M5 5h14v14',back:'M20 12H4m8-8-8 8 8 8',arrow:'M4 12h16m-8-8 8 8-8 8',
 home:'M3 10 12 2l9 8v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1zM9 21V11h6v10',
 heart:'M20.5 4.8a5.5 5.5 0 0 0-7.8 0l-.7.8-.7-.8a5.52 5.52 0 0 0-7.8 7.8L12 21l8.5-8.4a5.52 5.52 0 0 0 0-7.8Z',
 order:'M5 2l2.3 1.5L9.7 2 12 3.5 14.3 2l2.4 1.5L19 2v20l-2.3-1.5-2.4 1.5-2.3-1.5L9.7 22l-2.4-1.5L5 22ZM8.5 8h7m-7 4h7m-7 4h4',
 user:'M17 8a5 5 0 1 1-10 0 5 5 0 0 1 10 0ZM3.5 21a8.5 7 0 0 1 17 0',
 plus:'M4 12h16M12 4v16',minus:'M4 12h16',check:'m4 12 5 5L20 6',close:'m5 5 14 14M19 5 5 19',
 time:'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0ZM12 6v6l4 2',
 store:'M4 11v10h16V11M4 3h16l2 6a2.5 2.5 0 0 1-5 0 2.5 2.5 0 0 1-5 0 2.5 2.5 0 0 1-5 0 2.5 2.5 0 0 1-5 0l2-6Zm5 18v-6h6v6',
 send:'M2 11 22 2l-9 20-2-9-9-2Zm9 2L22 2',
 cup:'M3 7h14v6a7 7 0 0 1-14 0zM17 8h1a4 4 0 1 1-1 8M2 22h18M7 2v2m5-2v2',
 search:'M18 10a8 8 0 1 1-16 0 8 8 0 0 1 16 0Zm-2 6 6 6',
 grid:'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
 edit:'M3 21l5-1L21 7l-4-4L4 16zM14 6l4 4',users:'M14 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0ZM2 21a8 7 0 0 1 16 0M17 4a4 4 0 0 1 0 8m2 3q3 1 3 6',
 bike:'M9 17a3.5 3.5 0 1 1-7 0 3.5 3.5 0 1 1 7 0Zm13 0a3.5 3.5 0 1 1-7 0 3.5 3.5 0 1 1 7 0ZM6 17l4-8h6l-4 8H6M14 4h2l3 13M6 6h4',
 money:'M3 5h17v15H3zM3 5l14-3v3m4 6h-6v4h6z',
 calendar:'M3 5h18v16H3zM7 3v4m10-4v4M3 10h18',
 star:'m12 2 3 6 7 1-5 5 1.2 7-6.2-3.3L5.8 21 7 14 2 9l7-1Z'
}
const I=(n,w=21,fill=false)=>`<svg width="${w}" height="${w}" viewBox="0 0 24 24" fill="${fill?'currentColor':'none'}" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${icons[n]}"/></svg>`
const brand='<strong class="brand"><i></i>Doppio</strong>'
const img=(name,c='')=>`<img class="${c}" src="assets/${name}.png" alt="">`
const btn=(fn,label,c='',title='')=>`<button class="${c}" onclick="${fn}" ${title?'aria-label="'+title+'" title="'+title+'"':''}>${label}</button>`
const icon=(fn,n,title,w=22,c='')=>btn(fn,I(n,w),c+' icon',title)
const esc=s=>String(s).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('"','&quot;').replaceAll('>','&gt;')
const money=v=>'¥'+Number(v.toFixed(2))
const shops=[
 ['拾光咖啡','静安寺店','愚园路 168 号 1 层','380 m','4.9','08:00','20:00',4,'营业中','林屿'],
 ['山野制所','愚园路店','愚园路 518 号','760 m','4.8','08:30','19:00',5,'营业中','方晓'],
 ['白昼咖啡','安福路店','安福路 96 号','1.2 km','4.9','09:00','21:00',6,'营业中','陈嘉'],
 ['二楼咖啡','南京西路店','南京西路 980 号','1.8 km','4.7','08:00','19:00',6,'营业中','程南'],
 ['浅焙日记','长乐路店','长乐路 88 号','2.1 km','—','08:00','19:00',8,'待审核','许洋'],
 ['棕榈咖啡','延平路店','延平路 218 号','2.5 km','4.8','08:00','18:00',8,'已停用','沈言']
].map(([name,branch,addr,dist,rate,start,end,fee,status,owner],id)=>({name,branch,addr,dist,rate,start,end,fee,status,owner,id}))
const storeName=i=>shops[i].name+' · '+shops[i].branch
const recipes=[
 ['燕麦拿铁','latte',28,'燕麦奶 · 双份浓缩','拿铁'],
 ['柚香冰美式','orange',24,'西柚 · 中浅烘焙','美式'],
 ['抹茶拿铁','matcha',30,'宇治抹茶 · 鲜奶','拿铁'],
 ['经典冰拿铁','iced',26,'鲜奶 · 双份浓缩','拿铁'],
 ['醇黑美式','black',20,'坚果 · 黑巧克力','美式'],
 ['日晒冷萃','cold',26,'花香 · 柑橘 · 12 小时冷萃','特调']
]
const goods=shops.flatMap((s,i)=>recipes.map((_,j)=>{
 const [name,pic,price,desc,cat]=recipes[(j+i)%6]
 return {name,pic,price:price+i,desc,cat,shop:i,id:i*6+j,on:true,sold:[86,64,48,32,27,15][j]-i}
}))
const statuses=[['待接单','制作中','待取餐','已完成'],['待接单','制作中','配送中','已完成']]
const nextAction=[['接单','制作完成','确认取餐'],['接单','开始配送','确认送达']]
const customer={addr:'静安嘉里中心 2 座 1206 室',phone:'138 0000 2688',name:'周女士'}
const orders=Array.from({length:24},(_,j)=>{
 let shop=[0,1,0,2,0,3,0,1,2,0,0,3][j%12],mode=j%4===2||j%4===1?1:0,step=[0,0,1,1,2,2,0,3,3,3,3,3][j%12]
 let p=goods[shop*6+(j%5)],lines=[{...p,qty:j%3?1:2,spec:'中杯 · '+(['latte','matcha','black'].includes(p.pic)?'热':'冰')}]
 return {shop,mode,step,lines,id:1024-j,time:mode?'10:30–11:00':'10:05',date:'今天',created:'09:'+String(41-j).padStart(2,'0'),fee:mode?shops[shop].fee:0,customer:{...customer,name:['周女士','张先生','许女士','林先生','陈女士'][j%5]},mine:j===4}
})
const total=lines=>lines.reduce((a,p)=>a+p.qty*p.price,0)
const code=o=>(o.mode?'D':'A')+String(o.id%1000).padStart(3,'0')
const amount=o=>money(total(o.lines)+o.fee)
const query=new URLSearchParams(location.search),root=document.querySelector('#root')
const roles=['app','shop','admin'],roleNames=['顾客点单','商家后台','总管理员']
let role=roles.includes(query.get('variant'))?query.get('variant'):'app'
let shopId=0,merchant=0,section='overview',page='menu',modal='',cat='全部',mode=0,cart=[],fav=[2],item=0,opts=[0,0,0],current=orders[4],date=0,slot='',memo='',from='menu'
const active=i=>goods.filter(p=>p.shop===i&&p.on)
function toast(msg){
 document.querySelector('.toast')?.remove()
 let el=document.createElement('div');el.className='toast';el.textContent=msg;document.body.append(el);setTimeout(()=>el.remove(),2000)
}
const row=(a,b,c='')=>`<div class="row ${c}"><span>${a}</span><span>${b}</span></div>`
