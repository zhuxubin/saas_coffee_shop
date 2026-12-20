const go=(p)=>{page=p;modal='';draw()}
const popup=m=>{modal=m;draw(true)}
const cta=(fn,t)=>`<footer>${btn(fn,t+I('arrow',23),'primary')}</footer>`
const bar=(to='menu',right='')=>row(icon("go('"+to+"')",'back','返回',24),right,'top')
const title=t=>`<h1>${t}</h1>`
const count=()=>cart.reduce((a,p)=>a+p.qty,0)
const bag=()=>btn("go('cart')",I('bag',25)+(count()?'<b class="bubble">'+count()+'</b>':''),'icon','购物袋')
const beans=()=>img('bean0','bean one')+img('bean1','bean two')+img('bean0','bean three')
const nav=()=>'<footer><nav>'+['menu','fav','history','user'].map((p,i)=>icon("go('"+p+"')",['home','heart','order','user'][i],['菜单','收藏','订单','我的'][i],23,page===p?'selected':'')).join('')+'</nav></footer>'
const seg=(values,key,index)=>'<div class="segment">'+values.map((v,i)=>btn(key+'('+i+')',v,index===i?'on':'')).join('')+'</div>'
function modeSet(i){if(mode!==i){mode=i;date=0;slot='';draw(true)}}
const modes=()=>seg(['到店自取','预约配送'],'modeSet',mode)
function product(p){
 return `<div class="product">${btn('detail('+p.id+')',img(p.pic)+`<div><h3>${p.name}</h3><small>${p.desc}</small><b>${money(p.price)}</b></div>`,'prodInfo')}${icon('detail('+p.id+')','plus','选择规格',21,'glass add')}</div>`
}
function menu(){
 const list=active(shopId),p=list[0],s=shops[shopId]
 return row(brand,bag(),'top')+btn("go('stores')",I('pin',18)+`<b>${storeName(shopId)}</b>`+I('down',15),'location')+
 row(title('咖啡菜单'),btn('modeSet('+(1-mode)+')',I(mode?'bike':'store',16)+(mode?'预约配送':'到店自取')+I('down',14),'smallMode glass'),'headline')+
 (p&&s.status==='营业中'?`<button class="hero glass" onclick="detail(${p.id})"><h2>${p.name}</h2><strong>${money(p.price)}</strong><span class="round">${I('up',19)}</span>${img(p.pic,'mainPic')}${beans()}</button>
 <div class="categories">${['全部','拿铁','美式','特调'].map(n=>btn("cat='"+n+"';draw()",n,n===cat?'active':'')).join('')}</div>
 ${list.filter(v=>cat==='全部'||v.cat===cat).map(product).join('')||'<p>该分类暂无饮品</p>'}`:
 empty("go('stores')",'暂无可售饮品','切换门店'))+nav()
}
let targetShop
function choose(i,confirmed=false){
 if(shopId!==i&&cart.length&&!confirmed){targetShop=i;return popup('confirm')}
 if(shopId!==i){cart=[];slot='';date=0}
 shopId=i;cat='全部';go('menu')
}
function stores(){
 return bar()+title('附近门店')+modes()+`<p class="subline">${I('pin',17)}${mode?btn("popup('addr')",customer.addr+I('down',15)):'上海市 · 静安嘉里中心'}</p>`+
 shops.filter(s=>s.status==='营业中').map((s,j)=>btn('choose('+s.id+')',`<span class="avatar a${s.id}">${img(active(s.id)[0]?.pic||'pack')}</span><div><h3>${s.name} · ${s.branch}</h3><small>${I('star',13,true)} ${s.rate}　${s.dist}　${mode?'配送费 ¥'+s.fee:s.start+'–'+s.end}</small><small>${s.addr}</small></div>`+I(s.id===shopId?'check':'next',18),'glass storeItem '+(shopId===s.id?'picked':''))).join('')
}
const isCold=p=>['iced','orange','cold'].includes(p.pic)
function detail(id){
 from=page;item=id;opts=[0,0,0];go('detail')
}
function choices(p){
 return [['选择杯型',['中杯','大杯','超大杯']],['温度',isCold(p)?['正常冰','少冰','去冰']:['热','温热','冰']],['加料',['加一份浓缩','加燕麦奶']]]
}
const price=()=>goods[item].price+opts[0]*3+(opts[2]&1?4:0)+(opts[2]&2?3:0)
function toggleFav(){if(fav.includes(item))fav=fav.filter(i=>i!==item);else fav.push(item);draw(true)}
function detailPage(){
 let p=goods[item],like=fav.includes(item),a=choices(p)
 return bar(from,btn('toggleFav()',I('heart',24,like),'icon','收藏'))+
 `<div class="still">${img(p.pic,'mainPic')}${beans()}</div>`+row(title(p.name),'<strong>'+money(p.price)+'</strong>','productTitle')+
 `<p class="notes">${p.desc}</p><h2>选择杯型</h2><div class="sizes">${a[0][1].map((v,i)=>btn('opts[0]='+i+';draw(true)',`<span class="glass">${img(p.pic)}${opts[0]===i?'<em>'+I('check',14)+'</em>':''}</span><b>${v}</b> <small>${[360,480,600][i]} ml</small>`,'size s'+i)).join('')}</div>
 <h2>温度</h2>${seg(a[1][1],'tempSet',opts[1])}<h2>加料</h2>${a[2][1].map((v,i)=>btn('opts[2]^='+(1<<i)+';draw(true)',`<span class="tick ${opts[2]&(1<<i)?'yes':''}">${I('check',15)}</span>${v}<b>+¥${4-i}</b>`,'extra')).join('')}`+cta('add()','加入购物袋 · '+money(price()))
}
function tempSet(i){opts[1]=i;draw(true)}
function add(){
 let p=goods[item],a=choices(p),spec=[a[0][1][opts[0]],a[1][1][opts[1]],...a[2][1].filter((_,i)=>opts[2]&(1<<i))].join(' · ')
 let line=cart.find(v=>v.id===item&&v.spec===spec)
 if(line)line.qty++;else cart.push({...p,base:p.price,spec,price:price(),qty:1})
 go('cart')
}
function adjust(i,n){cart[i].qty+=n;if(!cart[i].qty)cart.splice(i,1);draw(true)}
const empty=(fn,t,l)=>'<center class="empty">'+I('cup',47)+'<h2>'+t+'</h2>'+btn(fn,l,'primary')+'</center>'
function cartPage(){
 let s=shops[shopId],fee=mode?s.fee:0,p=active(shopId).find(v=>!cart.some(c=>c.id===v.id))
 return bar('menu',btn("go('menu')",'继续选购','text'))+title('购物袋')+(!cart.length?empty("go('menu')",'购物袋还是空的','去点咖啡'):
 cart.map((v,i)=>`<div class="line">${img(v.pic)}<div>${row('<h3>'+v.name+'</h3>','<b>'+money(v.qty*v.price)+'</b>')}<small>${v.spec}</small><div class="counter glass">${icon('adjust('+i+',-1)','minus','减少',16)}<b>${v.qty}</b>${icon('adjust('+i+',1)','plus','增加',16)}</div></div></div>`).join('')+
 (p?btn('detail('+p.id+')',img(p.pic)+'<div><h3>再来一杯</h3><small>'+p.name+' · '+money(p.price)+'</small></div><span class="round">'+I('up',19)+'</span>','glass cross'):'')+
 row('商品小计',money(total(cart)),'bill')+row(btn('modeSet('+(1-mode)+')',(mode?'预约配送':'到店自取')+I('down',15)),fee?money(fee):'免费','bill')+
 row('合计',money(total(cart)+fee),'total')+cta("go('checkout')",'去结算'))
}
function lineSummary(o){return o.lines.map(p=>`<div class="compact">${img(p.pic)}<div><h3>${p.name}</h3><small>${p.spec} × ${p.qty}</small></div><b>${money(p.price*p.qty)}</b></div>`).join('')}
const when=()=>slot?(date?'明天 ':'今天 ')+slot:mode?'请选择配送时段':'尽快取餐 · 约 15 分钟'
function checkout(){
 let s=shops[shopId],fee=mode?s.fee:0
 return bar('cart')+title('确认订单')+modes()+
 `<div class="glass destination">${btn(mode?"popup('addr')":"popup('store')",I(mode?'pin':'store',22)+'<div><h3>'+(mode?customer.addr:storeName(shopId))+'</h3><small>'+(mode?customer.name+'　'+customer.phone:s.addr+' · '+s.dist)+'</small></div>'+I('next',18))}
 ${btn("popup('time')",I('time')+'<b>'+(mode?'送达时间':'取餐时间')+'</b><span>'+when()+'</span>'+I('next',17))}</div>
 <h2>${storeName(shopId)}</h2>${lineSummary({lines:cart})}
 ${row('商品小计',money(total(cart)),'bill')}${row(mode?'配送费':'门店自取',fee?money(fee):'免费','bill')}
 <label class="row note">订单备注<input maxlength="36" placeholder="口味偏好、配送说明" value="${esc(memo)}" oninput="memo=this.value"></label>
 ${row('合计',money(total(cart)+fee),'total')}`+cta('place()','提交订单 · '+money(total(cart)+fee))
}
function place(){
 let s=shops[shopId]
 if(s.status!=='营业中'||cart.some(v=>!goods[v.id].on||goods[v.id].name!==v.name||goods[v.id].price!==v.base)){cart=[];go('menu');return toast('门店或商品已更新，请重新选购')}
 if(mode&&!slot)return popup('time')
 current={shop:shopId,mode,step:0,lines:cart,id:orders[0].id+1,created:'09:41',time:slot||'09:56',date:date?'明天':'今天',fee:mode?s.fee:0,memo:esc(memo),customer:{...customer},mine:true}
 orders.unshift(current);cart=[];memo='';slot='';date=0;go('progress')
}
function progress(){
 let o=current,m=o.mode,t=o.step,s=shops[o.shop],labels=m?['已下单','制作中','配送中','已送达']:['已下单','制作中','可取餐','已取餐']
 let state=t===0?'等待接单':t===1?'正在制作':t===2?m?'正在配送':'可以取餐了':'订单已完成'
 return bar('history')+title(m?'配送进度':'取餐进度')+
 `<div class="pack">${img('pack')}</div><div class="glass receipt"><h1>${state}</h1><p>${t===3?'感谢光临，期待下次见面':(m?'预约送达 ':'预计取餐 ')+o.date+' '+o.time}</p>
 <div class="steps">${labels.map((v,i)=>`<div class="${i<t?'done':i===t?'now':''}"><i>${i<t?I('check',14):''}</i>${v}</div>`).join('')}</div>
 ${m?`<div class="delivery"><h2>${I('pin')}${o.customer.addr}</h2><small>${o.customer.name}　${o.customer.phone}</small></div>`:`<strong>${code(o)}</strong><div class="barcode">${Array.from({length:68},(_,i)=>'<i style="width:'+(1+(i*13%7)%4)+'px"></i>').join('')}</div>`}
 ${btn("popup('store')",I('pin',18)+s.branch+I('send',20),'shoplink')}</div>`+cta("go('order')",'查看订单详情')
}
function orderPage(){
 let o=current
 return bar('progress')+title('订单详情')+`<div class="glass info"><h2>${storeName(o.shop)}</h2>${lineSummary(o)}${row('配送费',money(o.fee),'bill')}${row('合计',amount(o),'total')}</div>
 ${row('订单编号','#'+o.id,'bill')}${row('订单状态',statuses[o.mode][o.step],'bill')}${row(o.mode?'预约配送':'到店自取',o.date+' '+o.time,'bill')}${row(o.mode?'配送地址':'取餐地址',o.mode?o.customer.addr:shops[o.shop].addr,'bill')}${o.memo?row('备注',o.memo,'bill'):''}`+cta("go('menu')",'返回菜单')
}
function other(){
 if(page==='fav')return bar()+title('我的收藏')+'<h2>'+storeName(shopId)+'</h2>'+(active(shopId).filter(p=>fav.includes(p.id)).map(product).join('')||empty("go('menu')",'本店暂无收藏','去逛逛'))+nav()
 if(page==='history')return bar()+title('我的订单')+orders.filter(o=>o.mine).map(o=>btn('current=orders.find(o=>o.id==='+o.id+');go(\'progress\')',row(storeName(o.shop),statuses[o.mode][o.step],'bill')+lineSummary(o)+row((o.mode?'配送':'自取')+' · '+o.date+' '+o.time,amount(o),'bill'),'glass orderCard')).join('')+nav()
 return bar()+title('我的')+'<div class="glass info"><h2>'+customer.name+'</h2>'+customer.phone+'</div>'+[['order','我的订单',"go('history')"],['heart','本店收藏',"go('fav')"],['pin','收货地址',"popup('addr')"],['store','切换门店',"go('stores')"]].map(([n,l,fn])=>btn(fn,I(n)+l+I('next',18),'shoplink')).join('')+nav()
}
const fmt=t=>String(Math.floor(t/60)).padStart(2,'0')+':'+String(t%60).padStart(2,'0')
const minutes=t=>Number(t.slice(0,2))*60+Number(t.slice(3))
function daySet(i){date=i;slot='';draw(true)}
function saveAddr(f){
 let a=Object.fromEntries(new FormData(f))
 if(!a.name.trim()||!a.addr.trim())return toast('请填写姓名和详细地址')
 Object.assign(customer,...Object.entries(a).map(([k,v])=>({[k]:esc(v.trim())})));popup('')
}
function sheet(){
 let s=shops[page==='progress'?current.shop:shopId],content=''
 if(modal==='time'){
  let start=Math.max(date?0:mode?630:600,Math.ceil(minutes(s.start)/30)*30+30)
  let times=[]
  for(let t=start;t<=minutes(s.end)-(mode?30:0);t+=30)times.push(fmt(t)+(mode?'–'+fmt(t+30):''))
  content='<h2>选择'+(mode?'送达时段':'取餐时间')+'</h2>'+seg(['今天','明天'],'daySet',date)+'<div class="times">'+times.map(v=>btn("slot='"+v+"';popup('')",v+I(v===slot?'check':'next',18),v===slot?'on':'')).join('')+'</div>'
 }else if(modal==='addr'){
  content=`<h2>收货地址</h2><form onsubmit="event.preventDefault();saveAddr(this)"><label>联系人<input name="name" value="${customer.name}" required maxlength="10"></label><label>手机号码<input name="phone" value="${customer.phone}" required pattern="[0-9 ]{11,13}"></label><label>详细地址<input name="addr" value="${customer.addr}" required maxlength="42"></label><button class="primary">保存地址</button></form>`
 }else if(modal==='confirm')content='<h2>切换到'+shops[targetShop].name+'？</h2><p>切换商家将清空当前购物袋。</p>'+btn('choose('+targetShop+',true)','确认切换','primary')
 else content='<h2>'+storeName(s.id)+'</h2><p>'+s.addr+'</p><p>营业时间　'+s.start+' – '+s.end+'</p>'+btn("popup('')",'知道了','primary')
 return '<div class="veil" onclick="if(event.target===this)popup(\'\')"><section class="sheet">'+icon("popup('')",'close','关闭')+content+'</section></div>'
}
const status='<div class="status">9:41<i></i><svg width="72" height="16" viewBox="0 0 72 16"><path d="M0 14v-4h3v4zm5 0V7h3v7zm5 0V4h3v10zm5 0V1h3v13zM23 5q9-8 18 0l-1.8 2q-7-6-14.4 0zM26 8q6-5 12 0l-2 2q-4-3-8 0zM29 11q3-3 6 0l-3 3z"/><rect x="47" y="2" width="22" height="12" rx="3" fill="none" stroke="#888"/><rect x="49" y="4" width="18" height="8" rx="1.5"/><path d="M71 6v4q2-2 0-4"/></svg></div>'
function mobile(){
 let body=({menu,stores,detail:detailPage,cart:cartPage,checkout,progress,order:orderPage}[page]||other)()
 return `<div class="phone ${page} ${page==='progress'?'mint':''}">${status}<div class="scroll">${body}</div>${modal?sheet():''}<i class="homebar"></i></div>`
}
