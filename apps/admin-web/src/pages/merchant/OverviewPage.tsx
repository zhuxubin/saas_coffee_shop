import { useCallback, useEffect, useState } from 'react'
import {
  Avatar,
  Button,
  Card,
  Col,
  Empty,
  Flex,
  Row,
  Segmented,
  Space,
  Table,
  Tag,
  Typography,
} from 'antd'
import type { TableProps } from 'antd'
import {
  ArrowRightOutlined,
  ClockCircleOutlined,
  CoffeeOutlined,
  DollarOutlined,
  FileTextOutlined,
} from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { fetchMerchantOverview } from '../../api'
import { errorMessage } from '../../api/http'
import OverviewStatCard from '../../components/OverviewStatCard'
import TrendChart from '../../components/TrendChart'
import type { MerchantOverview, OrderStatus, OverviewLatestOrder } from '../../types'

const { Text, Title } = Typography

const STATUS_META: Record<OrderStatus, { label: string; color: string }> = {
  pending_accept: { label: '待接单', color: 'orange' },
  preparing: { label: '制作中', color: 'processing' },
  ready: { label: '待取餐', color: 'cyan' },
  delivering: { label: '配送中', color: 'processing' },
  completed: { label: '已完成', color: 'success' },
  cancelled: { label: '已取消', color: 'error' },
}

function formatPrice(cents: number): string {
  return `¥${(cents / 100).toFixed(2)}`
}

export default function MerchantOverviewPage() {
  const navigate = useNavigate()
  const [period, setPeriod] = useState<7 | 30>(7)
  const [data, setData] = useState<MerchantOverview | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const result = await fetchMerchantOverview(period)
      setData(result)
    } catch (err) {
      setError(errorMessage(err, '加载经营概览失败'))
    } finally {
      setLoading(false)
    }
  }, [period])

  useEffect(() => {
    void load()
  }, [load])

  const columns: TableProps<OverviewLatestOrder>['columns'] = [
    {
      title: '订单号',
      dataIndex: 'order_no',
      key: 'order_no',
      width: 160,
      render: (value: string) => <Text strong>#{value}</Text>,
    },
    {
      title: '商品',
      key: 'items',
      render: (_, record) => (
        <Text>
          {record.first_product_name}
          {record.item_count > 1 ? ' 等' : ''} × {record.total_qty}
        </Text>
      ),
    },
    {
      title: '履约方式',
      key: 'fulfillment_mode',
      width: 110,
      render: (_, record) => (record.fulfillment_mode === 'delivery' ? '预约配送' : '到店自取'),
    },
    {
      title: '下单时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 150,
      render: (value: string) => value.slice(0, 16),
    },
    {
      title: '金额',
      dataIndex: 'total_amount_cents',
      key: 'total_amount_cents',
      align: 'right',
      width: 110,
      render: (value: number) => formatPrice(value),
    },
    {
      title: '订单状态',
      dataIndex: 'status',
      key: 'status',
      align: 'center',
      width: 100,
      render: (value: OrderStatus) => (
        <Tag color={STATUS_META[value].color}>{STATUS_META[value].label}</Tag>
      ),
    },
  ]

  return (
    <div>
      <Flex align="center" justify="space-between" wrap gap={12} style={{ marginBottom: 20 }}>
        <Title level={3} style={{ margin: 0 }}>
          经营概览
        </Title>
        <Segmented
          options={[
            { label: '近 7 天', value: 7 },
            { label: '近 30 天', value: 30 },
          ]}
          value={period}
          onChange={(value) => setPeriod(value as 7 | 30)}
        />
      </Flex>

      {error && !data ? (
        <Card>
          <Empty description={error}>
            <Button type="primary" onClick={() => void load()}>
              重新加载
            </Button>
          </Empty>
        </Card>
      ) : !data ? (
        <Card loading style={{ minHeight: 240 }} />
      ) : (
        <Row gutter={[16, 16]}>
          <Col xs={12} lg={6}>
            <OverviewStatCard
              title="营业额"
              value={formatPrice(data.revenue_cents)}
              icon={<DollarOutlined />}
              iconBackground="#e6f4ff"
              iconColor="#1677ff"
              changePercent={data.revenue_change_percent}
            />
          </Col>
          <Col xs={12} lg={6}>
            <OverviewStatCard
              title="订单总数"
              value={String(data.order_count)}
              icon={<FileTextOutlined />}
              iconBackground="#e6fffb"
              iconColor="#08979c"
              changePercent={data.order_count_change_percent}
            />
          </Col>
          <Col xs={12} lg={6}>
            <OverviewStatCard
              title="待接单"
              value={String(data.pending_count)}
              icon={<ClockCircleOutlined />}
              iconBackground="#fff7e6"
              iconColor="#d46b08"
              actionLabel="处理订单"
              onAction={() => navigate('/merchant/orders')}
            />
          </Col>
          <Col xs={12} lg={6}>
            <OverviewStatCard
              title="在售商品"
              value={String(data.on_sale_count)}
              icon={<CoffeeOutlined />}
              iconBackground="#f9f0ff"
              iconColor="#722ed1"
              actionLabel="管理商品"
              onAction={() => navigate('/merchant/products')}
            />
          </Col>

          <Col xs={24} lg={15}>
            <Card
              title="营业额趋势"
              loading={loading}
              extra={
                <Space>
                  <Text type="secondary">
                    {data.start_date} ~ {data.end_date}
                  </Text>
                  <Text type="secondary">单位（元）</Text>
                </Space>
              }
              styles={{ body: { padding: 16 } }}
            >
              <TrendChart points={data.trend} />
            </Card>
          </Col>
          <Col xs={24} lg={9}>
            <Card title="热销饮品" loading={loading} style={{ height: '100%' }} styles={{ body: { padding: '12px 20px' } }}>
              {data.top_products.length === 0 ? (
                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无销售数据" />
              ) : (
                data.top_products.map((product, index) => (
                  <Flex
                    key={product.product_id}
                    align="center"
                    justify="space-between"
                    style={{
                      padding: '10px 0',
                      borderBottom:
                        index < data.top_products.length - 1 ? '1px solid #f0f0f0' : undefined,
                    }}
                  >
                    <Space size="middle">
                      <Avatar
                        size={22}
                        style={{
                          background: index === 0 ? '#1677ff' : '#f0f0f0',
                          color: index === 0 ? '#ffffff' : '#595959',
                          fontSize: 12,
                        }}
                      >
                        {index + 1}
                      </Avatar>
                      {product.image_url ? (
                        <img
                          src={product.image_url}
                          alt={product.name}
                          style={{ width: 32, height: 32, objectFit: 'cover', borderRadius: 6 }}
                        />
                      ) : (
                        <Avatar
                          shape="square"
                          size={32}
                          icon={<CoffeeOutlined />}
                          style={{ background: '#f5f5f5', color: '#8c8c8c' }}
                        />
                      )}
                      <Text strong>{product.name}</Text>
                    </Space>
                    <Text strong>{product.sold_qty} 杯</Text>
                  </Flex>
                ))
              )}
            </Card>
          </Col>

          <Col span={24}>
            <Card
              title="最新订单"
              extra={
                <Button
                  type="link"
                  size="small"
                  style={{ paddingInline: 0 }}
                  onClick={() => navigate('/merchant/orders')}
                >
                  全部订单
                  <ArrowRightOutlined />
                </Button>
              }
              styles={{ body: { padding: '12px 24px 20px' } }}
            >
              <Table<OverviewLatestOrder>
                rowKey="id"
                size="middle"
                dataSource={data.latest_orders}
                columns={columns}
                loading={loading}
                pagination={false}
                scroll={{ x: 720 }}
                locale={{ emptyText: '暂无订单' }}
              />
            </Card>
          </Col>
        </Row>
      )}
    </div>
  )
}
