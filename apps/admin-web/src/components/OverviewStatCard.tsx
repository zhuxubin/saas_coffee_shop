import type { ReactNode } from 'react'
import { Avatar, Button, Card, Flex, Typography } from 'antd'
import { ArrowRightOutlined, FallOutlined, RiseOutlined } from '@ant-design/icons'

const { Text } = Typography

export function changeText(percent: number): string {
  const sign = percent > 0 ? '+' : ''
  return `${sign}${percent}%`
}

interface OverviewStatCardProps {
  title: string
  value: string
  icon: ReactNode
  iconBackground: string
  iconColor: string
  changePercent?: number
  actionLabel?: string
  onAction?: () => void
}

export default function OverviewStatCard({
  title,
  value,
  icon,
  iconBackground,
  iconColor,
  changePercent,
  actionLabel,
  onAction,
}: OverviewStatCardProps) {
  const trendColor = changePercent && changePercent < 0 ? '#cf1322' : '#389e0d'
  return (
    <Card styles={{ body: { padding: 20 } }}>
      <Flex align="center" justify="space-between">
        <div>
          <Text type="secondary">{title}</Text>
          <div style={{ marginTop: 6, fontSize: 26, fontWeight: 600, lineHeight: 1.2 }}>{value}</div>
        </div>
        <Avatar size={40} icon={icon} style={{ background: iconBackground, color: iconColor }} />
      </Flex>
      <Flex align="center" gap={8} style={{ marginTop: 12, minHeight: 24 }}>
        {actionLabel && onAction ? (
          <Button type="link" size="small" style={{ paddingInline: 0 }} onClick={onAction}>
            {actionLabel}
            <ArrowRightOutlined />
          </Button>
        ) : changePercent !== undefined ? (
          <>
            <Text type="secondary">较上期</Text>
            <Text style={{ color: trendColor, fontWeight: 600 }}>
              {changePercent > 0 ? <RiseOutlined /> : changePercent < 0 ? <FallOutlined /> : null}{' '}
              {changeText(changePercent)}
            </Text>
          </>
        ) : null}
      </Flex>
    </Card>
  )
}
