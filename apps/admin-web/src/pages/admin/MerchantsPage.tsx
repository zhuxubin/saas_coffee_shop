import { useCallback, useEffect, useState } from 'react'
import {
  App,
  Avatar,
  Button,
  Card,
  Col,
  Descriptions,
  Flex,
  Form,
  Input,
  InputNumber,
  Modal,
  Row,
  Segmented,
  Space,
  Table,
  Tag,
  TimePicker,
  Typography,
} from 'antd'
import type { TableProps } from 'antd'
import { PlusOutlined, SearchOutlined, ShopOutlined } from '@ant-design/icons'
import dayjs from 'dayjs'
import type { Dayjs } from 'dayjs'
import { createMerchant, fetchMerchants, merchantAction } from '../../api'
import { errorMessage } from '../../api/http'
import type { MerchantAction, MerchantListItem, MerchantStatus } from '../../types'

const { Title, Text } = Typography

const PAGE_SIZE = 7

type StatusFilter = '全部' | '待审核' | '营业中' | '已停用'

const STATUS_FILTER_VALUES: Record<Exclude<StatusFilter, '全部'>, MerchantStatus> = {
  待审核: 'pending',
  营业中: 'active',
  已停用: 'disabled',
}

const STATUS_META: Record<MerchantStatus, { label: string; color: string }> = {
  pending: { label: '待审核', color: 'orange' },
  active: { label: '营业中', color: 'success' },
  disabled: { label: '已停用', color: 'error' },
}

interface CreateFormValues {
  name: string
  contact_name: string
  contact_phone?: string
  owner_username: string
  owner_password: string
  store_name: string
  store_address: string
  hours: [Dayjs, Dayjs]
  fee: number
}

function formatMoney(cents: number): string {
  return `¥${(cents / 100).toFixed(2)}`
}

export default function MerchantsPage() {
  const { message } = App.useApp()
  const [form] = Form.useForm<CreateFormValues>()

  const [statusFilter, setStatusFilter] = useState<StatusFilter>('全部')
  const [keywordInput, setKeywordInput] = useState('')
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const [reloadTick, setReloadTick] = useState(0)

  const [list, setList] = useState<MerchantListItem[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)

  const [createOpen, setCreateOpen] = useState(false)
  const [creating, setCreating] = useState(false)
  const [detail, setDetail] = useState<MerchantListItem | null>(null)
  const [acting, setActing] = useState(false)

  const actionLabels: Record<MerchantAction, string> = {
    approve: '通过审核',
    reject: '不予通过',
    disable: '已停用',
    enable: '恢复营业',
  }

  const runAction = async (action: MerchantAction) => {
    if (!detail) return
    setActing(true)
    try {
      await merchantAction(detail.id, action)
      message.success(`${detail.name} · ${actionLabels[action]}`)
      setDetail(null)
      setReloadTick((n) => n + 1)
    } catch (err) {
      message.error(errorMessage(err, '操作失败'))
    } finally {
      setActing(false)
    }
  }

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
      const data = await fetchMerchants({
        status: statusFilter === '全部' ? undefined : STATUS_FILTER_VALUES[statusFilter],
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
      message.error(errorMessage(err, '加载商家列表失败'))
    } finally {
      setLoading(false)
    }
  }, [statusFilter, keyword, page, message, reloadTick])

  useEffect(() => {
    void load()
  }, [load])

  const resetFilters = () => {
    setStatusFilter('全部')
    setKeywordInput('')
    setKeyword('')
    setPage(1)
  }

  const openCreateModal = () => {
    form.resetFields()
    setCreateOpen(true)
  }

  const closeCreateModal = () => {
    setCreateOpen(false)
    form.resetFields()
  }

  const handleCreate = async (values: CreateFormValues) => {
    setCreating(true)
    try {
      const [open, close] = values.hours
      await createMerchant({
        name: values.name.trim(),
        contact_name: values.contact_name.trim(),
        contact_phone: (values.contact_phone ?? '').trim(),
        owner_username: values.owner_username.trim(),
        owner_password: values.owner_password,
        store_name: values.store_name.trim(),
        store_address: values.store_address.trim(),
        open_time: open.format('HH:mm'),
        close_time: close.format('HH:mm'),
        delivery_fee_cents: Math.round(values.fee * 100),
      })
      message.success('商家已创建，等待审核')
      setCreateOpen(false)
      form.resetFields()
      setStatusFilter('全部')
      setKeywordInput('')
      setKeyword('')
      setPage(1)
      setReloadTick((n) => n + 1)
    } catch (err) {
      message.error(errorMessage(err, '创建商家失败'))
    } finally {
      setCreating(false)
    }
  }

  const columns: TableProps<MerchantListItem>['columns'] = [
    {
      title: '商家 / 门店',
      dataIndex: 'name',
      key: 'name',
      render: (_, record) => (
        <Space size="middle">
          <Avatar
            shape="square"
            size={40}
            icon={<ShopOutlined />}
            style={{ background: '#f5f5f5', color: '#8c8c8c' }}
          />
          <div>
            <Text strong>{record.name}</Text>
            <br />
            <Text type="secondary">{record.store_name || '—'}</Text>
          </div>
        </Space>
      ),
    },
    {
      title: '联系人',
      dataIndex: 'contact_name',
      key: 'contact_name',
      render: (_, record) => (
        <div>
          <span>{record.contact_name}</span>
          {record.contact_phone ? (
            <>
              <br />
              <Text type="secondary">{record.contact_phone}</Text>
            </>
          ) : null}
        </div>
      ),
    },
    {
      title: '店铺地址',
      dataIndex: 'store_address',
      key: 'store_address',
      render: (value: string) => value || '—',
    },
    {
      title: '在售商品',
      dataIndex: 'on_sale_count',
      key: 'on_sale_count',
      width: 100,
    },
    {
      title: '商家状态',
      dataIndex: 'status',
      key: 'status',
      width: 110,
      render: (value: MerchantStatus) => (
        <Tag color={STATUS_META[value].color}>{STATUS_META[value].label}</Tag>
      ),
    },
    {
      title: '操作',
      key: 'action',
      width: 100,
      render: (_, record) => (
        <Button type="link" size="small" style={{ paddingInline: 0 }} onClick={() => setDetail(record)}>
          {record.status === 'pending' ? '审核入驻' : '查看详情'}
        </Button>
      ),
    },
  ]

  return (
    <div>
      <Flex align="center" justify="space-between" wrap gap={12} style={{ marginBottom: 20 }}>
        <Title level={3} style={{ margin: 0 }}>
          商家管理
        </Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreateModal}>
          创建商家
        </Button>
      </Flex>

      <Card>
        <Flex align="center" justify="space-between" gap={16} wrap style={{ marginBottom: 24 }}>
          <Segmented
            options={['全部', '待审核', '营业中', '已停用']}
            value={statusFilter}
            onChange={(value) => {
              setStatusFilter(value as StatusFilter)
              setPage(1)
            }}
            style={{ maxWidth: '100%', overflowX: 'auto' }}
          />
          <Space wrap>
            <Input
              allowClear
              prefix={<SearchOutlined />}
              value={keywordInput}
              placeholder="搜索商家名或联系人"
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

        <Table<MerchantListItem>
          rowKey="id"
          dataSource={list}
          columns={columns}
          loading={loading}
          scroll={{ x: 900 }}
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
        title="创建商家"
        open={createOpen}
        onCancel={closeCreateModal}
        onOk={() => form.submit()}
        okText="创建商家"
        cancelText="取消"
        confirmLoading={creating}
        width={680}
      >
        <Form<CreateFormValues>
          form={form}
          layout="vertical"
          onFinish={handleCreate}
          initialValues={{
            hours: [dayjs('08:00', 'HH:mm'), dayjs('20:00', 'HH:mm')],
            fee: 4,
          }}
        >
          <Row gutter={16}>
            <Col xs={24} sm={12}>
              <Form.Item
                name="name"
                label="商家名称"
                rules={[{ required: true, whitespace: true, message: '请填写商家名称' }]}
              >
                <Input maxLength={32} showCount placeholder="如 拾光咖啡" />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item
                name="contact_name"
                label="负责人姓名"
                rules={[{ required: true, whitespace: true, message: '请填写负责人姓名' }]}
              >
                <Input maxLength={32} showCount placeholder="如 林屿" />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item name="contact_phone" label="联系电话">
                <Input maxLength={20} placeholder="选填" />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item
                name="owner_username"
                label="负责人登录账号"
                rules={[
                  { required: true, message: '请填写负责人登录账号' },
                  {
                    pattern: /^[A-Za-z0-9_]{3,32}$/,
                    message: '账号需为 3-32 位字母、数字或下划线',
                  },
                ]}
              >
                <Input maxLength={32} placeholder="用于登录商家工作台" autoComplete="off" />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item
                name="owner_password"
                label="初始密码"
                rules={[
                  { required: true, message: '请填写初始密码' },
                  { min: 6, max: 64, message: '密码长度需为 6-64 位' },
                ]}
              >
                <Input.Password maxLength={64} placeholder="至少 6 位" autoComplete="new-password" />
              </Form.Item>
            </Col>
          </Row>

          <Row gutter={16}>
            <Col xs={24} sm={12}>
              <Form.Item
                name="store_name"
                label="门店名称"
                rules={[{ required: true, whitespace: true, message: '请填写门店名称' }]}
              >
                <Input maxLength={32} showCount placeholder="如 静安寺店" />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item
                name="store_address"
                label="店铺地址"
                rules={[{ required: true, whitespace: true, message: '请填写店铺地址' }]}
              >
                <Input maxLength={64} showCount placeholder="如 愚园路 168 号 1 层" />
              </Form.Item>
            </Col>
          </Row>

          <Row gutter={16}>
            <Col xs={24} sm={12}>
              <Form.Item
                name="hours"
                label="营业时间"
                rules={[
                  { required: true, message: '请选择营业时间' },
                  {
                    validator: (_, value?: [Dayjs, Dayjs]) => {
                      if (!value || value.length !== 2) {
                        return Promise.reject(new Error('请选择营业时间'))
                      }
                      if (value[1].diff(value[0], 'minute') < 60) {
                        return Promise.reject(new Error('营业时间至少为一小时'))
                      }
                      return Promise.resolve()
                    },
                  },
                ]}
              >
                <TimePicker.RangePicker
                  format="HH:mm"
                  minuteStep={5}
                  allowClear={false}
                  order={false}
                  style={{ width: '100%' }}
                />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item
                name="fee"
                label="每单配送费"
                rules={[{ required: true, message: '请输入配送费' }]}
              >
                <InputNumber prefix="¥" min={0} max={99} precision={0} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
          </Row>
        </Form>
      </Modal>

      <Modal
        title={
          detail
            ? `${detail.name} · ${detail.store_name || '未设置门店'}`
            : '商家详情'
        }
        open={detail !== null}
        onCancel={() => {
          if (!acting) setDetail(null)
        }}
        footer={
          <Space>
            <Button disabled={acting} onClick={() => setDetail(null)}>
              取消
            </Button>
            {detail?.status === 'pending' && (
              <Button danger loading={acting} onClick={() => runAction('reject')}>
                不予通过
              </Button>
            )}
            {detail?.status === 'pending' && (
              <Button type="primary" loading={acting} onClick={() => runAction('approve')}>
                通过审核
              </Button>
            )}
            {detail?.status === 'active' && (
              <Button type="primary" danger loading={acting} onClick={() => runAction('disable')}>
                停用商家
              </Button>
            )}
            {detail?.status === 'disabled' && (
              <Button type="primary" loading={acting} onClick={() => runAction('enable')}>
                恢复营业
              </Button>
            )}
          </Space>
        }
      >
        {detail && (
          <Descriptions
            column={1}
            items={[
              {
                key: 'status',
                label: '商家状态',
                children: <Tag color={STATUS_META[detail.status].color}>{STATUS_META[detail.status].label}</Tag>,
              },
              { key: 'merchant', label: '商家', children: detail.name },
              { key: 'store', label: '门店', children: detail.store_name || '—' },
              { key: 'contact', label: '联系人', children: detail.contact_name },
              { key: 'phone', label: '联系电话', children: detail.contact_phone || '—' },
              { key: 'address', label: '店铺地址', children: detail.store_address || '—' },
              {
                key: 'hours',
                label: '营业时间',
                children: detail.open_time ? `${detail.open_time} – ${detail.close_time}` : '—',
              },
              { key: 'fee', label: '配送费', children: formatMoney(detail.delivery_fee_cents) },
              { key: 'on_sale', label: '在售商品', children: `${detail.on_sale_count} 款` },
              {
                key: 'rating',
                label: '评分',
                children: detail.rating === null ? '—' : detail.rating.toFixed(1),
              },
              { key: 'created_at', label: '创建时间', children: detail.created_at },
            ]}
          />
        )}
      </Modal>
    </div>
  )
}
