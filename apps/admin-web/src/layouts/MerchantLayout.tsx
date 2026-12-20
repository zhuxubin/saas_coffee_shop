import { useEffect, useState } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import {
  Avatar,
  Badge,
  Breadcrumb,
  Button,
  Divider,
  Drawer,
  Flex,
  Grid,
  Layout,
  Menu,
  Space,
  Tag,
  Typography,
  theme,
} from 'antd'
import {
  AppstoreOutlined,
  CoffeeOutlined,
  FileTextOutlined,
  LogoutOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  SettingOutlined,
  ShopOutlined,
} from '@ant-design/icons'
import { fetchMerchantOrders, fetchMerchantStore } from '../api'
import { clearSession, getStoredAdmin } from '../auth'
import type { MerchantStatus, MerchantStoreInfo } from '../types'

const { Header, Sider, Content } = Layout
const { Text } = Typography

const pages = [
  { key: '/merchant/overview', label: '经营概览', icon: <AppstoreOutlined /> },
  { key: '/merchant/orders', label: '订单管理', icon: <FileTextOutlined /> },
  { key: '/merchant/products', label: '商品管理', icon: <CoffeeOutlined /> },
  { key: '/merchant/store', label: '店铺设置', icon: <SettingOutlined /> },
]

const STATUS_META: Record<MerchantStatus, { label: string; color: string }> = {
  pending: { label: '待审核', color: 'orange' },
  active: { label: '营业中', color: 'success' },
  disabled: { label: '已停用', color: 'error' },
}

export default function MerchantLayout() {
  const { token } = theme.useToken()
  const navigate = useNavigate()
  const location = useLocation()
  const wide = Grid.useBreakpoint().lg
  const admin = getStoredAdmin()

  const [collapsed, setCollapsed] = useState(false)
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [storeInfo, setStoreInfo] = useState<MerchantStoreInfo | null>(null)
  const [pendingCount, setPendingCount] = useState(0)

  const current = pages.find((page) => location.pathname.startsWith(page.key)) ?? pages[3]

  useEffect(() => {
    let active = true
    const load = () => {
      fetchMerchantStore()
        .then((data) => {
          if (active) setStoreInfo(data)
        })
        .catch(() => undefined)
    }
    load()
    window.addEventListener('doppio:store-updated', load)
    return () => {
      active = false
      window.removeEventListener('doppio:store-updated', load)
    }
  }, [])

  useEffect(() => {
    let active = true
    const loadPending = () => {
      fetchMerchantOrders({ page: 1, page_size: 1 })
        .then((data) => {
          if (active) setPendingCount(data.pending_count)
        })
        .catch(() => undefined)
    }
    const onOrdersUpdated = (event: Event) => {
      const detail = (event as CustomEvent<{ pending_count?: number }>).detail
      if (typeof detail?.pending_count === 'number') {
        setPendingCount(detail.pending_count)
      } else {
        loadPending()
      }
    }
    loadPending()
    window.addEventListener('doppio:orders-updated', onOrdersUpdated)
    return () => {
      active = false
      window.removeEventListener('doppio:orders-updated', onOrdersUpdated)
    }
  }, [])

  const menu = (
    <Menu
      theme="dark"
      mode="inline"
      selectedKeys={[current.key]}
      onClick={({ key }) => {
        navigate(key)
        setDrawerOpen(false)
      }}
      items={pages.map((page) => ({
        key: page.key,
        icon: page.icon,
        label:
          page.key === '/merchant/orders' && pendingCount > 0 ? (
            <span>
              {page.label}
              <Badge
                count={pendingCount}
                size="small"
                style={{ marginLeft: 8 }}
                title={`待接单 ${pendingCount}`}
              />
            </span>
          ) : (
            page.label
          ),
      }))}
    />
  )

  const logout = () => {
    clearSession()
    navigate('/login', { replace: true })
  }

  const statusMeta = storeInfo ? STATUS_META[storeInfo.merchant_status] : null

  return (
    <Layout style={{ minHeight: '100dvh' }}>
      {wide ? (
        <Sider
          width={208}
          collapsedWidth={64}
          collapsed={collapsed}
          trigger={null}
          style={{ position: 'sticky', top: 0, height: '100vh', overflowY: 'auto' }}
        >
          <Flex
            align="center"
            justify="center"
            gap={10}
            style={{ height: 64, color: token.colorWhite, fontSize: 22, fontWeight: 600 }}
          >
            <CoffeeOutlined style={{ fontSize: 26, color: token.blue5 }} />
            {!collapsed && 'Doppio'}
          </Flex>
          {menu}
        </Sider>
      ) : (
        <Drawer
          title="商家工作台"
          placement="left"
          open={drawerOpen}
          onClose={() => setDrawerOpen(false)}
          size={260}
          styles={{ body: { padding: 0, background: '#001529' } }}
        >
          {menu}
        </Drawer>
      )}

      <Layout style={{ minWidth: 0 }}>
        <Header
          style={{
            background: token.colorBgContainer,
            paddingInline: wide ? 24 : 12,
            lineHeight: 'normal',
            boxShadow: token.boxShadowTertiary,
            zIndex: 1,
          }}
        >
          <Flex align="center" justify="space-between" style={{ height: '100%' }}>
            <Space size="middle">
              <Button
                aria-label="切换导航"
                type="text"
                onClick={() => (wide ? setCollapsed(!collapsed) : setDrawerOpen(true))}
                icon={wide && !collapsed ? <MenuFoldOutlined /> : <MenuUnfoldOutlined />}
              />
              {wide && (
                <>
                  <Breadcrumb items={[{ title: '商家工作台' }, { title: current.label }]} />
                  {storeInfo && (
                    <>
                      <Divider orientation="vertical" />
                      <ShopOutlined />
                      <Text>
                        {storeInfo.merchant_name} · {storeInfo.store_name}
                      </Text>
                      {statusMeta && <Tag color={statusMeta.color}>{statusMeta.label}</Tag>}
                    </>
                  )}
                </>
              )}
            </Space>
            <Space size="middle">
              <Space>
                <Avatar style={{ background: token.colorPrimary }}>{admin?.name?.[0] ?? '商'}</Avatar>
                {wide && <Text>{admin?.name ?? ''}</Text>}
              </Space>
              <Button type="text" icon={<LogoutOutlined />} onClick={logout}>
                {wide ? '退出登录' : undefined}
              </Button>
            </Space>
          </Flex>
        </Header>

        <Content style={{ padding: wide ? 24 : 12 }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  )
}
