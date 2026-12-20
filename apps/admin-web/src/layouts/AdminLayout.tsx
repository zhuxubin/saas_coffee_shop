import { useState } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import {
  Avatar,
  Breadcrumb,
  Button,
  Drawer,
  Flex,
  Grid,
  Layout,
  Menu,
  Space,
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
  TeamOutlined,
} from '@ant-design/icons'
import { clearSession, getStoredAdmin } from '../auth'

const { Header, Sider, Content } = Layout
const { Text } = Typography

const pages = [
  { key: '/admin/overview', label: '平台概览', icon: <AppstoreOutlined /> },
  { key: '/admin/merchants', label: '商家管理', icon: <TeamOutlined /> },
  { key: '/admin/orders', label: '平台订单', icon: <FileTextOutlined /> },
]

export default function AdminLayout() {
  const { token } = theme.useToken()
  const navigate = useNavigate()
  const location = useLocation()
  const wide = Grid.useBreakpoint().lg
  const admin = getStoredAdmin()

  const [collapsed, setCollapsed] = useState(false)
  const [drawerOpen, setDrawerOpen] = useState(false)

  const current = pages.find((page) => location.pathname.startsWith(page.key)) ?? pages[1]
  const breadcrumbItems = [{ title: '平台管理中心' }, { title: current.label }]

  const menu = (
    <Menu
      theme="dark"
      mode="inline"
      selectedKeys={[current.key]}
      onClick={({ key }) => {
        navigate(key)
        setDrawerOpen(false)
      }}
      items={pages.map((page) => ({ key: page.key, icon: page.icon, label: page.label }))}
    />
  )

  const logout = () => {
    clearSession()
    navigate('/login', { replace: true })
  }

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
          title="平台管理中心"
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
              {wide && <Breadcrumb items={breadcrumbItems} />}
            </Space>
            <Space size="middle">
              <Space>
                <Avatar style={{ background: token.colorPrimary }}>
                  {admin?.name?.[0] ?? '管'}
                </Avatar>
                {wide && <Text>{admin?.name ?? '平台管理员'}</Text>}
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
