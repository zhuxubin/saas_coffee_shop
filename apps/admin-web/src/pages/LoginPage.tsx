import { useState } from 'react'
import { Navigate, useNavigate } from 'react-router-dom'
import { App, Button, Card, Flex, Form, Input, Segmented, Typography } from 'antd'
import { CoffeeOutlined, LockOutlined, UserOutlined } from '@ant-design/icons'
import { login, merchantLogin } from '../api'
import { errorMessage } from '../api/http'
import { getStoredAdmin, getToken, saveSession } from '../auth'
import type { AdminUser } from '../types'

interface LoginFormValues {
  username: string
  password: string
}

type LoginRole = 'platform' | 'merchant'

function homePathFor(admin: AdminUser): string {
  return admin.role === 'merchant_owner' ? '/merchant/store' : '/admin/merchants'
}

export default function LoginPage() {
  const { message } = App.useApp()
  const navigate = useNavigate()
  const [role, setRole] = useState<LoginRole>('platform')
  const [loading, setLoading] = useState(false)

  const storedAdmin = getStoredAdmin()
  if (getToken() && storedAdmin) {
    return <Navigate to={homePathFor(storedAdmin)} replace />
  }

  const onFinish = async (values: LoginFormValues) => {
    setLoading(true)
    try {
      const username = values.username.trim()
      const result =
        role === 'platform'
          ? await login(username, values.password)
          : await merchantLogin(username, values.password)
      saveSession(result.token, result.admin)
      message.success('登录成功')
      navigate(homePathFor(result.admin), { replace: true })
    } catch (err) {
      message.error(
        errorMessage(
          err,
          role === 'platform' ? '登录失败，请检查账号或密码' : '登录失败，请检查账号密码或商家状态',
        ),
      )
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page">
      <Card className="login-card" styles={{ body: { padding: 36 } }}>
        <Flex vertical align="center" gap={8} style={{ marginBottom: 24 }}>
          <Flex align="center" gap={10}>
            <CoffeeOutlined style={{ fontSize: 30, color: '#1677ff' }} />
            <span className="login-brand">Doppio</span>
          </Flex>
          <Typography.Text type="secondary">
            {role === 'platform' ? '平台管理中心' : '商家工作台'}
          </Typography.Text>
        </Flex>

        <Segmented
          block
          value={role}
          options={[
            { label: '平台管理员', value: 'platform' },
            { label: '商家负责人', value: 'merchant' },
          ]}
          onChange={(value) => setRole(value as LoginRole)}
          style={{ marginBottom: 20 }}
        />

        <Form layout="vertical" size="large" onFinish={onFinish} requiredMark={false}>
          <Form.Item
            name="username"
            label="登录账号"
            rules={[{ required: true, whitespace: true, message: '请输入登录账号' }]}
          >
            <Input prefix={<UserOutlined />} placeholder="请输入账号" autoComplete="username" />
          </Form.Item>
          <Form.Item
            name="password"
            label="密码"
            rules={[{ required: true, message: '请输入密码' }]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              placeholder="请输入密码"
              autoComplete="current-password"
            />
          </Form.Item>
          <Button type="primary" htmlType="submit" block loading={loading} style={{ marginTop: 8 }}>
            登录
          </Button>
        </Form>

        <Typography.Paragraph
          type="secondary"
          style={{ marginTop: 20, marginBottom: 0, fontSize: 12, textAlign: 'center' }}
        >
          {role === 'platform'
            ? '初始管理员账号 admin / admin123'
            : '使用平台创建的负责人账号登录，商家须审核通过'}
        </Typography.Paragraph>
      </Card>
    </div>
  )
}
