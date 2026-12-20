import { Card, Empty, Typography } from 'antd'

interface PlaceholderPageProps {
  title: string
  description: string
}

export default function PlaceholderPage({ title, description }: PlaceholderPageProps) {
  return (
    <div>
      <Typography.Title level={3} style={{ marginTop: 0, marginBottom: 20 }}>
        {title}
      </Typography.Title>
      <Card>
        <Empty description={description} />
      </Card>
    </div>
  )
}
