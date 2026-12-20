// Offline React entry. The shared store in common.js outlives each role switch.
import React, {useContext, useState} from 'react'
import {createRoot} from 'react-dom/client'
import {
  App, Avatar, Badge, Breadcrumb, Button, Card, Col, ConfigProvider, Descriptions,
  Divider, Drawer, Flex, Form, Grid, Input, InputNumber, Layout, Menu, Modal,
  Radio, Row, Segmented, Select, Space, Statistic, Switch, Table, Tag,
  TimePicker, Typography, theme
} from 'antd'
import zhCN from 'antd/locale/zh_CN'
import {
  AppstoreOutlined, ArrowRightOutlined, CalendarOutlined,
  ClockCircleOutlined, CoffeeOutlined, DollarOutlined, FileTextOutlined,
  MenuFoldOutlined, MenuUnfoldOutlined, PlusOutlined, SearchOutlined,
  ShopOutlined, TeamOutlined, RiseOutlined, SettingOutlined
} from '@ant-design/icons'
import {Area} from '@ant-design/plots'
import dayjs from 'dayjs'
import 'dayjs/locale/zh-cn'
dayjs.locale('zh-cn')

const {Header,Sider,Content} = Layout
const {Text,Title} = Typography
const Context = React.createContext(null)
const useDesk = () => useContext(Context)
const plain = s => String(s ?? '').replaceAll('&lt;','<').replaceAll('&quot;','"').replaceAll('&gt;','>').replaceAll('&amp;','&')
const statusOf = o => statuses[o.mode][o.step]
const shopLabel = id => plain(storeName(id))
const options = labels => labels.map(value=>({value,label:value}))
const statusColors = {'待接单':'orange','待审核':'orange','待取餐':'cyan','营业中':'success','制作中':'processing','配送中':'processing','已停用':'error'}
const Status = ({value}) => <Tag color={statusColors[value] || 'default'}>{value}</Tag>
const thumb = (p,size=44) => <img width={size} height={size} style={{objectFit:'contain',verticalAlign:'middle'}} alt="" src={'assets/'+p.pic+'.png'}/>
const link = (label,onClick) => <Button type="link" size="small" style={{paddingInline:0}} onClick={onClick}>{label}</Button>
const amountText = n => '¥'+n.toLocaleString('zh-CN',{minimumFractionDigits:2,maximumFractionDigits:2})
const col = (title,dataIndex,props={}) => ({title,dataIndex,key:dataIndex,...props})

function Dashboard({platform,merchant,section,board,switchTo}) {
  const {token} = theme.useToken()
  const {message} = App.useApp()
  const wide = Grid.useBreakpoint().lg
  const [collapsed,setCollapsed] = useState(false)
  const [drawer,setDrawer] = useState(false)
  const [dialog,show] = useState(null)
  const [route,routeTo] = useState({key:section,filter:'全部'})
  const [period,setPeriod] = useState(7)
  const [,update] = useState(0)
  const refresh = text => {update(n=>n+1);show(null);message.success(text)}
  const go = (key,filter='全部') => {routeTo({key,filter});setDrawer(false);window.scrollTo(0,0)}
  const store = shops[merchant]
  const scope = orders.filter(o=>platform || o.shop===merchant)
  const waiting = platform ? shops.filter(s=>s.status==='待审核').length : scope.filter(o=>!o.step).length
  const pages = platform ? [
    ['overview','平台概览',<AppstoreOutlined/>],['shops','商家管理',<TeamOutlined/>,waiting],['orders','平台订单',<FileTextOutlined/>]
  ] : [
    ['overview','经营概览',<AppstoreOutlined/>],['orders','订单管理',<FileTextOutlined/>,waiting],
    ['products','商品管理',<CoffeeOutlined/>],['store','店铺设置',<SettingOutlined/>]
  ]
  const [key,heading] = pages.find(([k])=>k===route.key) || pages[0]
  const name = platform?'平台管理中心':'商家工作台'
  const toggle = () => wide ? setCollapsed(!collapsed) : setDrawer(true)
  const menu = <Menu theme="dark" mode="inline" selectedKeys={[key]} onClick={({key})=>go(key)}
    items={pages.map(([key,label,icon,count])=>({key,icon,label:<Flex justify="space-between" align="center">
      {label}{!!count&&<Badge size="small" count={count}/>}</Flex>}))}/>
  const advance = o => {
    if(platform||o.shop!==merchant||o.step>=3)return
    o.step++
    refresh('订单 #'+o.id+' · '+statusOf(o))
  }
  const ctx = {platform,merchant,store,scope,go,show,refresh,advance,period,waiting}
  const switchRoles = !board && <Segmented aria-label="切换原型角色" options={roleNames}
    value={roleNames[platform?2:1]} onChange={value=>switchTo(roleNames.indexOf(value))}/>
  return <Context.Provider value={ctx}>
    <Layout style={{minHeight:'100dvh'}}>
      {wide ? <Sider width={208} collapsed={collapsed} style={{position:'sticky',top:0,height:'100vh',overflowY:'auto'}}>
        <Flex align="center" justify="center" gap={12} style={{height:64,color:token.colorWhite,fontSize:22,fontWeight:600}}>
          <CoffeeOutlined style={{fontSize:27,color:token.blue5}}/>{!collapsed&&'Doppio'}
        </Flex>
        {menu}
      </Sider> : <Drawer title={name} placement="left" open={drawer} onClose={()=>setDrawer(false)} size={260}
        styles={{body:{padding:0,background:token.colorBgInverted}}}>{menu}</Drawer>}
      <Layout style={{minWidth:0}}>
        <Header style={{background:token.colorBgContainer,paddingInline:wide?24:12,lineHeight:'normal',boxShadow:token.boxShadowTertiary,zIndex:1}}>
          <Flex align="center" justify="space-between" style={{height:'100%'}}>
            <Space size="middle">
              <Button aria-label="切换导航" type="text" onClick={toggle} icon={wide&&!collapsed?<MenuFoldOutlined/>:<MenuUnfoldOutlined/>}/>
              {wide&&<><Breadcrumb items={[{title:name},{title:heading}]}/>
                {!platform&&<><Divider orientation="vertical"/><ShopOutlined/> {shopLabel(merchant)} <Status value={store.status}/></>}</>}
            </Space>
            <Space size="middle">
              {switchRoles}
              {wide&&<Space><Avatar style={{background:token.colorPrimary}}>{platform?'管':store.owner[0]}</Avatar>{platform?'总管理员':store.owner}</Space>}
            </Space>
          </Flex>
        </Header>
        <Content style={{padding:wide?24:12}}>
          <Flex align="center" wrap gap={8} justify="space-between" style={{marginBottom:20}}>
            <Title level={3} style={{margin:0}}>{heading}</Title>
            {key==='overview'&&<Space size="middle">
              {wide&&<Text type="secondary"><CalendarOutlined/> {period===7?'12 月 14 日':'11 月 21 日'} 至 12 月 20 日</Text>}
              <Radio.Group optionType="button" buttonStyle="solid" value={period} onChange={e=>setPeriod(e.target.value)}
                options={[{label:'近 7 天',value:7},{label:'近 30 天',value:30}]}/>
            </Space>}
            {key==='products'&&<Button aria-label="新增商品" type="primary" icon={<PlusOutlined/>} onClick={()=>show({type:'product'})}>新增商品</Button>}
          </Flex>
          {key==='overview'?<Overview/>:key==='store'?<ShopForm/>:<Listing key={key} kind={key} initial={route.filter}/>}
        </Content>
      </Layout>
    </Layout>
    {dialog?.type==='order'&&<OrderDialog order={dialog.data}/>}
    {dialog?.type==='product'&&<ProductDialog product={dialog.data}/>}
    {dialog?.type==='shop'&&<ShopDialog shop={dialog.data}/>}
  </Context.Provider>
}

const sales7=[580,1016,779,1138,913,1290,1108]
const sales30=[421,632,526,841,632,845,528,473,528,844,842,951,633,845,738,949,1065,1052,961,844,948,1053,1056,...sales7]
const platformSales=[6824,5930,4812,3914]
const monthlySales=[25820,21900,19140,16100]
function Overview(){
  const {platform,scope,merchant,go,period,waiting} = useDesk()
  const {token} = theme.useToken()
  const month=period===30
  const sales=month?monthlySales:platformSales
  const added=scope.filter(o=>o.id>1024)
  const revenue=(platform?sales.reduce((a,b)=>a+b,0):sales[merchant]||0)+added.reduce((a,o)=>a+total(o.lines)+o.fee,0)
  const stats=[
    [platform?'交易总额':'营业额',revenue,<DollarOutlined/>,platform?'12.8':'16.2'],
    ['订单总数',(platform?month?2936:768:month?920:246)+added.length,<FileTextOutlined/>,platform?'8.6':'9.4'],
    platform?['营业商家',shops.filter(s=>s.status==='营业中').length,<ShopOutlined/>,'查看商家',()=>go('shops')]:
      ['待接单',waiting,<ClockCircleOutlined/>,'处理订单',()=>go('orders','待接单')],
    platform?['待审核商家',waiting,<TeamOutlined/>,'审核入驻',()=>go('shops','待审核')]:
      ['在售商品',active(merchant).length,<CoffeeOutlined/>,'管理商品',()=>go('products')]
  ]
  const series=month?sales30:sales7
  const sum=series.reduce((a,b)=>a+b,0)
  const data=series.map((v,i)=>({date:dayjs('2026-12-20').subtract(period-i-1,'day').format('MM/DD'),value:Math.round(v*revenue/sum)}))
  const ranked=platform?shops.slice(0,4):goods.filter(p=>p.shop===merchant).sort((a,b)=>b.sold-a.sold).slice(0,4)
  return <Row gutter={[16,16]}>
    {stats.map(([title,value,icon,action,open],i)=><Col key={title} xs={12} lg={6}>
      <Card styles={{body:{padding:20}}}>
        <Flex align="center" justify="space-between">
          <Statistic title={title} value={value} prefix={i===0?'¥':null} precision={i===0?2:0}/>
          <Avatar size={40} icon={icon} style={{background:[token.blue1,token.cyan1,token.orange1,token.purple1][i],color:[token.blue6,token.cyan6,token.orange6,token.purple6][i]}}/>
        </Flex>
        <Flex align="center" gap={8} style={{marginTop:12,minHeight:24}}>
          {open?link(<>{action}<ArrowRightOutlined/></>,open):<><Text type="secondary">较上期</Text><Text type="success"><RiseOutlined/> {action}%</Text></>}
        </Flex>
      </Card>
    </Col>)}
    <Col xs={24} lg={15}>
      <Card title={platform?'交易额趋势':'营业额趋势'} extra={<Text type="secondary">单位（元）</Text>} styles={{body:{padding:16}}}>
        <Area data={data} height={228} xField="date" yField="value" shapeField="smooth" animate={false}
          axis={{x:{tick:false,labelAutoRotate:false,labelAutoHide:true,labelTransform:'rotate(0)'},y:{grid:true}}} scale={{y:{zero:true}}} style={{fill:'linear-gradient(-90deg, #ffffff 0%, #91caff 100%)',fillOpacity:0.6}}
          line={{style:{stroke:token.colorPrimary,lineWidth:2.5}}} tooltip={{items:[{field:'value',name:'金额'}]}}/>
      </Card>
    </Col>
    <Col xs={24} lg={9}>
      <Card title={platform?'商家交易排名':'热销饮品'} styles={{body:{padding:'12px 20px'}}} style={{height:'100%'}}>
        <Table size="small" rowKey="id" pagination={false} dataSource={ranked} columns={[
          col('排名','id',{width:60,render:(_,p,i)=><Avatar size={22} style={{background:i===0?token.colorPrimary:token.colorFillSecondary,color:i===0?token.colorWhite:token.colorText}}>{i+1}</Avatar>}),
          col(platform?'商家':'商品','name',{render:(name,p)=><Space>{platform?<ShopOutlined/>:thumb(p,32)}{plain(name)}</Space>}),
          col(platform?'交易额':'销量','sold',{align:'right',render:(sold,p,i)=>platform?amountText(sales[i]):sold*(month?4:1)+' 杯'})
        ]} onRow={()=>({style:{height:49}})}/>
      </Card>
    </Col>
    <Col span={24}>
      <Card title="最新订单" extra={link(<>全部订单<ArrowRightOutlined/></>,()=>go('orders'))} styles={{body:{padding:'12px 24px 20px'}}}>
        <OrdersTable rows={scope.slice(0,3)} short/>
      </Card>
    </Col>
  </Row>
}

function OrdersTable({rows,short=false,pagination=false}){
  const {platform,show,advance} = useDesk()
  return <Table rowKey="id" dataSource={rows} size={short?'middle':'large'} pagination={pagination}
    scroll={{x:short?790:930}} columns={[
      col('订单号','id',{width:108,render:(id,o)=>link('#'+id,()=>show({type:'order',data:o}))}),
      platform?col('商家','shop',{render:id=>plain(shops[id].name)}):col('商品','lines',{render:lines=>
        <Text>{plain(lines[0].name)}{lines.length>1?' 等':''} × {lines.reduce((n,p)=>n+p.qty,0)}</Text>}),
      col('履约方式','mode',{render:m=>m?'预约配送':'到店自取'}),
      ...(!short?[col('取餐 / 送达时间','time',{render:(v,o)=>o.date+' '+v})]:[]),
      col('下单时间','created'),
      col('金额','fee',{align:'right',render:(_,o)=>amountText(total(o.lines)+o.fee)}),
      col('订单状态','step',{align:'center',render:(_,o)=><Status value={statusOf(o)}/>}),
      col('操作','action',{width:platform?80:178,fixed:'end',render:(_,o)=><Space size="middle">
        {link('详情',()=>show({type:'order',data:o}))}
        {!platform&&o.step<3&&<Button size="small" type={o.step?'default':'primary'} onClick={()=>advance(o)}>{nextAction[o.mode][o.step]}</Button>}
      </Space>})
    ]}/>
}

const filters = {
  orders:['全部','待接单','制作中','待取餐','配送中','已完成'],
  products:['全部','在售中','已下架'],
  shops:['全部','待审核','营业中','已停用']
}
function Listing({kind,initial}){
  const {merchant,scope,show,refresh} = useDesk()
  const [status,setStatus]=useState(initial)
  const [term,setTerm]=useState('')
  const [cursor,setCursor]=useState(1)
  const hint={orders:'订单号、商品或商家',shops:'商家名或联系人',products:'商品名称'}[kind]
  const match=(state,text)=>(status==='全部'||status===state)&&plain(text).includes(term.trim())
  const pagination={
    pageSize:7,current:cursor,onChange:setCursor,showSizeChanger:false,hideOnSinglePage:false,showTotal:n=>'共 '+n+' 条'
  }
  const toggle=(p,on)=>{
    p.on=on
    refresh(plain(p.name)+(on?' 已上架':' 已下架'))
  }
  const list=kind==='orders'?scope.filter(o=>match(statusOf(o),'#'+o.id+storeName(o.shop)+o.lines.map(p=>p.name).join(''))):
    kind==='products'?goods.filter(p=>p.shop===merchant&&match(p.on?'在售中':'已下架',p.name)):
      shops.filter(s=>match(s.status,storeName(s.id)+s.owner))
  pagination.current=Math.min(cursor,Math.max(1,Math.ceil(list.length/pagination.pageSize)))
  return <Card>
    <Flex align="center" justify="space-between" gap={16} wrap style={{marginBottom:24}}>
      <Segmented options={filters[kind]} value={status} onChange={value=>{setStatus(value);setCursor(1)}} style={{maxWidth:'100%',overflowX:'auto'}}/>
      <Space wrap>
        <Input allowClear prefix={<SearchOutlined/>} value={term} placeholder={'搜索'+hint}
          onChange={e=>{setTerm(e.target.value);setCursor(1)}} style={{width:240}}/>
        <Button onClick={()=>{setTerm('');setStatus('全部');setCursor(1)}}>重置</Button>
      </Space>
    </Flex>
    {kind==='orders'?<OrdersTable rows={list} pagination={pagination}/>:<Table dataSource={list} pagination={pagination}
      rowKey="id" scroll={{x:840}} columns={kind==='products'?[
        col('商品名称','name',{render:(name,p)=><Space size="middle">{thumb(p)}
          <div><Text strong>{plain(name)}</Text><br/><Text type="secondary">{plain(p.desc)}</Text></div></Space>}),
        col('分类','cat'),col('售价','price',{render:amountText}),
        col('近 7 日销量','sold',{sorter:(a,b)=>a.sold-b.sold,render:v=>v+' 杯'}),
        col('上架状态','on',{render:(on,p)=><Switch aria-label={plain(p.name)+'上架状态'} checked={on}
          checkedChildren="在售" unCheckedChildren="下架" onChange={v=>toggle(p,v)}/>}),
        col('操作','action',{fixed:'end',width:88,render:(_,p)=>link('编辑',()=>show({type:'product',data:p}))})
      ]:[
        col('商家 / 门店','name',{render:(name,s)=><Space size="middle"><Avatar shape="square" size={40} icon={<ShopOutlined/>}/>
          <div><Text strong>{plain(name)}</Text><br/><Text type="secondary">{plain(s.branch)}</Text></div></Space>}),
        col('联系人','owner'),col('店铺地址','addr',{render:plain}),
        col('在售商品','id',{render:id=>active(id).length}),col('商家状态','status',{render:v=><Status value={v}/>}),
        col('操作','action',{fixed:'end',width:110,render:(_,s)=>link(s.status==='待审核'?'审核入驻':'查看详情',()=>show({type:'shop',data:s}))})
      ]}/>}
  </Card>
}
const required=[{required:true,whitespace:true,message:'请填写此项'}]
const numeric=[{required:true,message:'请输入金额'}]
const padTime=t=>dayjs('2026-12-20 '+t)
function ShopForm(){
  const {store:s,refresh}=useDesk()
  const save=({hours,name,branch,addr,fee})=>{
    const [start,end]=hours.map(h=>h.format('HH:mm'))
    Object.assign(s,{start,end,fee,name:esc(name.trim()),branch:esc(branch.trim()),addr:esc(addr.trim())})
    slot=''
    refresh('门店信息已保存')
  }
  return <Row gutter={[16,16]}>
    <Col xs={24} xl={15}>
      <Card title="门店信息">
        <Form layout="vertical" onFinish={save} initialValues={{name:plain(s.name),branch:plain(s.branch),addr:plain(s.addr),
          hours:[padTime(s.start),padTime(s.end)],fee:s.fee}}>
          <Row gutter={16}>
            <Col xs={24} sm={12}><Form.Item name="name" label="商家名称" rules={required}><Input maxLength={10} showCount/></Form.Item></Col>
            <Col xs={24} sm={12}><Form.Item name="branch" label="门店名称" rules={required}><Input maxLength={10} showCount/></Form.Item></Col>
          </Row>
          <Form.Item name="addr" label="店铺地址" rules={required}><Input maxLength={45} showCount/></Form.Item>
          <Divider/>
          <Title level={5}>营业与配送</Title>
          <Form.Item name="hours" label="营业时间" rules={[{required:true,message:'请选择营业时间'},
            {validator:(_,h)=>!h||h[1].diff(h[0],'minute')>=60?Promise.resolve():Promise.reject('营业时段至少为一小时')}]}>
            <TimePicker.RangePicker format="HH:mm" minuteStep={5} allowClear={false} order={false}/>
          </Form.Item>
          <Form.Item name="fee" label="每单配送费" rules={numeric} extra="顾客可在营业时段内预约配送或到店取餐。">
            <InputNumber prefix="¥" min={0} max={99} precision={0} style={{width:190}}/>
          </Form.Item>
          <Button type="primary" htmlType="submit">保存更改</Button>
        </Form>
      </Card>
    </Col>
    <Col xs={24} xl={9}>
      <Card title="当前门店" extra={<Status value={s.status}/>}>
        <Descriptions column={1} items={[
          {key:'shop',label:'商家',children:plain(s.name)},{key:'branch',label:'门店',children:plain(s.branch)},
          {key:'address',label:'店铺地址',children:plain(s.addr)},{key:'time',label:'营业时间',children:s.start+' – '+s.end},
          {key:'fee',label:'配送费',children:amountText(s.fee)},{key:'contact',label:'负责人',children:s.owner}
        ]}/>
      </Card>
    </Col>
  </Row>
}

function ProductDialog({product:p}){
  const {merchant,show,refresh}=useDesk()
  const [form]=Form.useForm()
  function save(values){
    const data={...values,name:esc(values.name.trim()),desc:esc(values.desc.trim())}
    if(p)Object.assign(p,data)
    else goods.push({...data,on:true,sold:0,shop:merchant,id:goods.length})
    refresh(p?'商品已保存':'商品已上架')
  }
  return <Modal title={p?'编辑商品':'新增商品'} open onCancel={()=>show(null)} okText={p?'保存更改':'保存并上架'} onOk={()=>form.submit()}>
    <Form form={form} layout="vertical" initialValues={p?{...p,name:plain(p.name),desc:plain(p.desc)}:{price:26,cat:'拿铁',pic:'latte'}} onFinish={save}>
      <Form.Item name="name" label="商品名称" rules={required}><Input maxLength={10} showCount/></Form.Item>
      <Form.Item name="desc" label="风味描述" rules={required}><Input maxLength={18} showCount/></Form.Item>
      <Row gutter={16}>
        <Col span={12}><Form.Item name="cat" label="分类" rules={required}><Select options={options(['拿铁','美式','特调'])}/></Form.Item></Col>
        <Col span={12}><Form.Item name="price" label="售价" rules={numeric}><InputNumber prefix="¥" min={1} max={999} precision={2} style={{width:'100%'}}/></Form.Item></Col>
      </Row>
      <Form.Item name="pic" label="饮品配图"><Select options={recipes.map(([name,pic])=>({value:pic,label:<Space>{thumb({pic},26)}{name}</Space>}))}/></Form.Item>
    </Form>
  </Modal>
}

function ShopDialog({shop:s}){
  const {show,refresh}=useDesk()
  const pending=s.status==='待审核',enabled=s.status==='营业中'
  function change(status){
    s.status=status
    refresh(plain(s.name)+' · '+status)
  }
  return <Modal open title={shopLabel(s.id)} onCancel={()=>show(null)} footer={<Space>
    <Button onClick={()=>show(null)}>取消</Button>
    {pending&&<Button danger onClick={()=>change('已停用')}>不予通过</Button>}
    <Button type="primary" danger={enabled} onClick={()=>change(enabled?'已停用':'营业中')}>{pending?'通过审核':enabled?'停用商家':'恢复营业'}</Button>
  </Space>}>
    <Descriptions column={1} items={[
      {key:'state',label:'商家状态',children:<Status value={s.status}/>},{key:'owner',label:'负责人',children:s.owner},
      {key:'addr',label:'门店地址',children:plain(s.addr)},{key:'time',label:'营业时间',children:s.start+' – '+s.end},
      {key:'fee',label:'配送费',children:amountText(s.fee)}
    ]}/>
  </Modal>
}

function OrderDialog({order:o}){
  const {platform,show,advance}=useDesk()
  return <Modal open width={620} title={'订单 #'+o.id} onCancel={()=>show(null)} footer={<Space>
    <Button onClick={()=>show(null)}>关闭</Button>
    {!platform&&o.step<3&&<Button type="primary" onClick={()=>advance(o)}>{nextAction[o.mode][o.step]}</Button>}
  </Space>}>
    <Descriptions column={1} size="small" items={[
      {key:'shop',label:'门店',children:shopLabel(o.shop)},{key:'state',label:'订单状态',children:<Status value={statusOf(o)}/>},
      {key:'time',label:o.mode?'预约配送':'到店自取',children:o.date+' '+o.time},
      {key:'customer',label:'顾客',children:plain(o.customer.name)},
      {key:'destination',label:o.mode?'配送地址':'取餐码',children:o.mode?plain(o.customer.addr):code(o)},
      ...(o.memo?[{key:'note',label:'备注',children:plain(o.memo)}]:[])
    ]}/>
    <Divider/>
    {o.lines.map((p,i)=><Flex key={i} justify="space-between" align="center" style={{marginBottom:12}}>
      <Space>{thumb(p)}<div>{plain(p.name)} × {p.qty}<br/><Text type="secondary">{p.spec}</Text></div></Space>
      {amountText(p.price*p.qty)}
    </Flex>)}
    <Flex justify="space-between"><Text>配送费</Text>{amountText(o.fee)}</Flex>
    <Flex justify="space-between"><Text strong>合计</Text><Text strong>{amountText(total(o.lines)+o.fee)}</Text></Flex>
  </Modal>
}

export function mount(node,props){
  const appRoot=createRoot(node)
  appRoot.render(<ConfigProvider locale={zhCN} button={{autoInsertSpace:false}}>
    <App><Dashboard {...props}/></App>
  </ConfigProvider>)
  return ()=>appRoot.unmount()
}
