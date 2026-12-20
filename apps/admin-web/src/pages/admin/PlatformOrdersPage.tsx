import { useCallback, useEffect, useState } from 'react'
import {
  App,
  Avatar,
  Button,
  Card,
  Descriptions,
  Divider,
  Flex,
  Image,
  Input,
  Modal,
  Segmented,
  Select,
  Space,
  Table,
  Tag,
  Typography,
} from 'antd'
import type { TableProps } from 'antd'
import { CoffeeOutlined, SearchOutlined } from '@ant-design/icons'
import { fetchMerchants, fetchPlatformOrder, fetchPlatformOrders } from '../../api'
import { errorMessage } from '../../api/http'
import type { MerchantListItem, MerchantOrder, OrderStatus } from '../../types'

const { Text, Title } = Typography

const PAGE_SIZE = 7

type StatusFilter = '全部' | '待接单' | '制作中' | '待取餐' | '配送中' | '已完成' | '已取消'

const STATUS_FILTER_VALUES: Partial<Record<StatusFilter, OrderStatus>> = {
  待接单: 'pending_accept',
  制作中: 'preparing',
  待取餐: 'ready',
  配送中: 'delivering',
  已完成: 'completed',
  已取消: 'cancelled',
}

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

function formatDateTime(value: string): string {
  return value.slice(0, 16)
}

function formatExpectedTime(order: MerchantOrder): string {
  const start = order.expected_start_at
  const end = order.expected_end_at
  if (order.fulfillment_mode === 'delivery') {
    return `${start.slice(5, 10)} ${start.slice(11, 16)}–${end.slice(11, 16)}`
  }
  if (order.time_mode === 'asap') {
    return `尽快取餐 ${start.slice(11, 16)}`
  }
  return `${start.slice(5, 10)} ${start.slice(11, 16)}`
}

function itemsSummary(order: MerchantOrder): string {
  if (order.items.length === 0) return '-'
  const totalQty = order.items.reduce((sum, item) => sum + item.qty, 0)
  const first = order.items[0].product_name
  return `${first}${order.items.length > 1 ? ' 等' : ''} × ${totalQty}`
}

export default function PlatformOrdersPage() {
  const { message } = App.useApp()

  const [statusFilter, setStatusFilter] = useState<StatusFilter>('全部')
  const [merchantFilter, setMerchantFilter] = useState<number | undefined>(undefined)
  const [merchants, setMerchants] = useState<MerchantListItem[]>([])
  const [keywordInput, setKeywordInput] = useState('')
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)

  const [list, setList] = useState<MerchantOrder[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)

  const [detailOpen, setDetailOpen] = useState(false)
  const [detail, setDetail] = useState<MerchantOrder | null>(null)

  useEffect(() => {
    let active = true
    fetchMerchants({ page: 1, page_size: 100 })
      .then((data) => {
        if (active) setMerchants(data.list)
      })
      .catch(() => undefined)
    return () => {
      active = false
    }
  }, [])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setKeyword(keywordInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [keywordInput])

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const data = await fetchPlatformOrders({
        status: STATUS_FILTER_VALUES[statusFilter],
        merchant_id: merchantFilter,
        keyword: keyword || undefined,
        page,
        page_size: PAGE_SIZE,
      })
      setList(data.list)
      setTotal(data.total)
      if (data.list.length === 0 && data.total > 0 && page > 1) {
        setPage(1)
      }
    } catch (err) {
      message.error(errorMessage(err, '加载平台订单失败'))
    } finally {
      setLoading(false)
    }
  }, [statusFilter, merchantFilter, keyword, page, message])

  useEffect(() => {
    void load()
  }, [load])

  const resetFilters = () => {
    setStatusFilter('全部')
    setMerchantFilter(undefined)
    setKeywordInput('')
    setKeyword('')
    setPage(1)
  }

  const openDetail = (order: MerchantOrder) => {
    setDetail(order)
    setDetailOpen(true)
    fetchPlatformOrder(order.id)
      .then((fresh) => {
        setDetail((prev) => (prev && prev.id === fresh.id ? fresh : prev))
      })
      .catch(() => undefined)
  }

  const columns: TableProps<MerchantOrder>['columns'] = [
    {
      title: '订单号',
      dataIndex: 'order_no',
      key: 'order_no',
      width: 160,
      render: (_, record) => (
        <Button
          type="link"
          size="small"
          style={{ paddingInline: 0 }}
          onClick={() => openDetail(record)}
        >
          #{record.order_no}
        </Button>
      ),
    },
    {
      title: '商家 / 门店',
      key: 'merchant',
      width: 180,
      render: (_, record) => (
        <div>
          <Text strong>{record.merchant_name}</Text>
          <br />
          <Text type="secondary" style={{ fontSize: 12 }}>
            {record.store_name}
          </Text>
        </div>
      ),
    },
    {
      title: '商品',
      key: 'items',
      width: 190,
      render: (_, record) => (
        <div>
          <Text strong>{itemsSummary(record)}</Text>
          {record.items[0] && (
            <div>
              <Text type="secondary" style={{ fontSize: 12 }}>
                {record.items[0].spec_text}
              </Text>
            </div>
          )}
        </div>
      ),
    },
    {
      title: '履约方式',
      key: 'fulfillment_mode',
      width: 150,
      render: (_, record) => (
        <div>
          <Text>{record.fulfillment_mode === 'delivery' ? '预约配送' : '到店自取'}</Text>
          <br />
          <Text type="secondary" style={{ fontSize: 12 }}>
            {formatExpectedTime(record)}
          </Text>
        </div>
      ),
    },
    {
      title: '顾客',
      key: 'customer',
      width: 140,
      render: (_, record) => (
        <div>
          <Text>{record.customer_name || '顾客'}</Text>
          <br />
          <Text type="secondary" style={{ fontSize: 12 }}>
            {record.customer_phone}
          </Text>
        </div>
      ),
    },
    {
      title: '下单时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 140,
      render: (value: string) => formatDateTime(value),
    },
    {
      title: '金额',
      dataIndex: 'total_amount_cents',
      key: 'total_amount_cents',
      align: 'right',
      width: 100,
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
    {
      title: '操作',
      key: 'action',
      width: 80,
      fixed: 'end',
      render: (_, record) => (
        <Button
          type="link"
          size="small"
          style={{ paddingInline: 0 }}
          onClick={() => openDetail(record)}
        >
          详情
        </Button>
      ),
    },
  ]

  return (
    <div>
      <Flex align="center" justify="space-between" wrap gap={12} style={{ marginBottom: 20 }}>
        <Title level={3} style={{ margin: 0 }}>
          平台订单
        </Title>
      </Flex>

      <Card>
        <Flex align="center" justify="space-between" gap={16} wrap style={{ marginBottom: 24 }}>
          <Segmented
            options={['全部', '待接单', '制作中', '待取餐', '配送中', '已完成', '已取消']}
            value={statusFilter}
            onChange={(value) => {
              setStatusFilter(value as StatusFilter)
              setPage(1)
            }}
            style={{ maxWidth: '100%', overflowX: 'auto' }}
          />
          <Space wrap>
            <Select
              allowClear
              placeholder="全部商家"
              value={merchantFilter}
              onChange={(value) => {
                setMerchantFilter(value)
                setPage(1)
              }}
              style={{ width: 160 }}
              options={merchants.map((merchant) => ({
                label: merchant.name,
                value: merchant.id,
              }))}
            />
            <Input
              allowClear
              prefix={<SearchOutlined />}
              value={keywordInput}
              placeholder="搜索商家、订单号或商品"
              onChange={(e) => setKeywordInput(e.target.value)}
              onPressEnter={() => {
                setKeyword(keywordInput.trim())
                setPage(1)
              }}
              style={{ width: 240 }}
            />
            <Button onClick={resetFilters}>重置</Button>
          </Space>
        </Flex>

        <Table<MerchantOrder>
          rowKey="id"
          dataSource={list}
          columns={columns}
          loading={loading}
          scroll={{ x: 1250 }}
          pagination={{
            current: page,
            pageSize: PAGE_SIZE,
            total,
            showSizeChanger: false,
            hideOnSinglePage: false,
            showTotal: (count) => `共 ${count} 条`,
            onChange: (nextPage) => setPage(nextPage),
          }}
        />
      </Card>

      <Modal
        title={detail ? `订单 #${detail.order_no}` : '订单详情'}
        open={detailOpen}
        onCancel={() => setDetailOpen(false)}
        width={680}
        footer={<Button onClick={() => setDetailOpen(false)}>关闭</Button>}
      >
        {detail && (
          <>
            <Descriptions
              column={1}
              size="small"
              items={[
                {
                  key: 'store',
                  label: '门店',
                  children: `${detail.merchant_name} · ${detail.store_name}（${detail.store_address}）`,
                },
                {
                  key: 'status',
                  label: '订单状态',
                  children: (
                    <Tag color={STATUS_META[detail.status].color}>
                      {STATUS_META[detail.status].label}
                    </Tag>
                  ),
                },
                {
                  key: 'fulfillment',
                  label: detail.fulfillment_mode === 'delivery' ? '预约配送' : '到店自取',
                  children: formatExpectedTime(detail),
                },
                {
                  key: 'customer',
                  label: '顾客',
                  children: `${detail.customer_name || '顾客'}　${detail.customer_phone}`,
                },
                detail.fulfillment_mode === 'delivery'
                  ? {
                      key: 'destination',
                      label: '配送地址',
                      children: `${detail.address_detail}（${detail.contact_name} ${detail.contact_phone}）`,
                    }
                  : {
                      key: 'destination',
                      label: '取餐码',
                      children: detail.pickup_code,
                    },
                {
                  key: 'created',
                  label: '下单时间',
                  children: formatDateTime(detail.created_at),
                },
                {
                  key: 'note',
                  label: '备注',
                  children: detail.note || '无',
                },
              ]}
            />

            <Divider style={{ margin: '12px 0' }} />

            {detail.items.map((item, index) => (
              <Flex
                key={`${item.product_id}-${index}`}
                justify="space-between"
                align="center"
                style={{ marginBottom: 12 }}
              >
                <Space>
                  {item.image_url ? (
                    <Image
                      src={item.image_url}
                      alt={item.product_name}
                      width={44}
                      height={44}
                      style={{ objectFit: 'cover', borderRadius: 8 }}
                      preview={false}
                    />
                  ) : (
                    <Avatar
                      shape="square"
                      size={44}
                      icon={<CoffeeOutlined />}
                      style={{ background: '#f5f5f5', color: '#8c8c8c' }}
                    />
                  )}
                  <div>
                    <Text strong>
                      {item.product_name} × {item.qty}
                    </Text>
                    <br />
                    <Text type="secondary">{item.spec_text}</Text>
                  </div>
                </Space>
                <Text strong>{formatPrice(item.line_amount_cents)}</Text>
              </Flex>
            ))}

            <Flex justify="space-between" style={{ marginBottom: 6 }}>
              <Text type="secondary">商品小计</Text>
              <Text>{formatPrice(detail.items_amount_cents)}</Text>
            </Flex>
            <Flex justify="space-between" style={{ marginBottom: 6 }}>
              <Text type="secondary">配送费</Text>
              <Text>{formatPrice(detail.delivery_fee_cents)}</Text>
            </Flex>
            <Flex justify="space-between">
              <Text strong>合计</Text>
              <Text strong>{formatPrice(detail.total_amount_cents)}</Text>
            </Flex>
          </>
        )}
      </Modal>
    </div>
  )
}
