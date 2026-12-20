import { useCallback, useEffect, useState } from 'react'
import {
  App,
  Avatar,
  Button,
  Card,
  Col,
  Flex,
  Form,
  Input,
  InputNumber,
  Modal,
  Row,
  Segmented,
  Select,
  Space,
  Switch,
  Table,
  Typography,
  Upload,
} from 'antd'
import type { TableProps, UploadProps } from 'antd'
import { CoffeeOutlined, LoadingOutlined, PlusOutlined, SearchOutlined } from '@ant-design/icons'
import {
  createProduct,
  fetchCategories,
  fetchProducts,
  updateProduct,
  updateProductStatus,
  uploadFile,
} from '../../api'
import { errorMessage } from '../../api/http'
import type { Category, Product, ProductStatus, TemperatureType } from '../../types'

const { Text, Title } = Typography

const PAGE_SIZE = 7

type StatusFilter = '全部' | '在售中' | '已下架'

const STATUS_FILTER_VALUES: Record<Exclude<StatusFilter, '全部'>, ProductStatus> = {
  在售中: 'on_sale',
  已下架: 'off_shelf',
}

const TEMPERATURE_OPTIONS: { label: string; value: TemperatureType }[] = [
  { label: '热饮', value: 'hot' },
  { label: '冷饮', value: 'cold' },
  { label: '冷热皆可', value: 'both' },
]

interface ProductFormValues {
  name: string
  flavor_note: string
  category_id: number
  price: number
  temperature_type: TemperatureType
}

function formatPrice(cents: number): string {
  return `¥${(cents / 100).toFixed(2)}`
}

function ProductThumb({ product }: { product: Product }) {
  if (product.image_url) {
    return (
      <img
        src={product.image_url}
        alt={product.name}
        style={{ width: 44, height: 44, objectFit: 'cover', borderRadius: 8, background: '#f5f5f5' }}
      />
    )
  }
  return (
    <Avatar
      shape="square"
      size={44}
      icon={<CoffeeOutlined />}
      style={{ background: '#f5f5f5', color: '#8c8c8c' }}
    />
  )
}

export default function ProductsPage() {
  const { message } = App.useApp()
  const [form] = Form.useForm<ProductFormValues>()

  const [statusFilter, setStatusFilter] = useState<StatusFilter>('全部')
  const [keywordInput, setKeywordInput] = useState('')
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const [reloadTick, setReloadTick] = useState(0)

  const [list, setList] = useState<Product[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [categories, setCategories] = useState<Category[]>([])

  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Product | null>(null)
  const [saving, setSaving] = useState(false)
  const [imageUrl, setImageUrl] = useState('')
  const [uploading, setUploading] = useState(false)

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setKeyword(keywordInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [keywordInput])

  useEffect(() => {
    let active = true
    fetchCategories()
      .then((data) => {
        if (active) setCategories(data.list)
      })
      .catch((err) => {
        if (active) message.error(errorMessage(err, '加载商品分类失败'))
      })
    return () => {
      active = false
    }
  }, [message])

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const data = await fetchProducts({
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
      message.error(errorMessage(err, '加载商品列表失败'))
    } finally {
      setLoading(false)
    }
  }, [statusFilter, keyword, page, message, reloadTick])

  useEffect(() => {
    void load()
  }, [load])

  useEffect(() => {
    if (!modalOpen) return
    if (editing) {
      form.setFieldsValue({
        name: editing.name,
        flavor_note: editing.flavor_note,
        category_id: editing.category_id,
        price: editing.base_price_cents / 100,
        temperature_type: editing.temperature_type,
      })
    } else {
      form.resetFields()
      form.setFieldsValue({ temperature_type: 'hot' })
    }
  }, [modalOpen, editing, form])

  const resetFilters = () => {
    setStatusFilter('全部')
    setKeywordInput('')
    setKeyword('')
    setPage(1)
  }

  const openCreateModal = () => {
    setEditing(null)
    setImageUrl('')
    setModalOpen(true)
  }

  const openEditModal = (product: Product) => {
    setEditing(product)
    setImageUrl(product.image_url)
    setModalOpen(true)
  }

  const closeModal = () => {
    if (saving) return
    setModalOpen(false)
    setEditing(null)
    setImageUrl('')
  }

  const handleSubmit = async (values: ProductFormValues) => {
    setSaving(true)
    try {
      const payload = {
        name: values.name.trim(),
        flavor_note: values.flavor_note.trim(),
        category_id: values.category_id,
        base_price_cents: Math.round(values.price * 100),
        image_url: imageUrl,
        temperature_type: values.temperature_type,
      }
      if (editing) {
        await updateProduct(editing.id, payload)
        message.success('商品已保存')
      } else {
        await createProduct(payload)
        message.success('商品已上架')
      }
      setModalOpen(false)
      setEditing(null)
      setImageUrl('')
      form.resetFields()
      setStatusFilter('全部')
      setKeywordInput('')
      setKeyword('')
      setPage(1)
      setReloadTick((n) => n + 1)
    } catch (err) {
      message.error(errorMessage(err, editing ? '保存商品失败' : '创建商品失败'))
    } finally {
      setSaving(false)
    }
  }

  const toggleStatus = async (product: Product, checked: boolean) => {
    try {
      const next: ProductStatus = checked ? 'on_sale' : 'off_shelf'
      const updated = await updateProductStatus(product.id, next)
      setList((prev) => prev.map((item) => (item.id === product.id ? updated : item)))
      message.success(`${product.name} ${checked ? '已上架' : '已下架'}`)
    } catch (err) {
      message.error(errorMessage(err, '更新上架状态失败'))
    }
  }

  const uploadProps: UploadProps = {
    name: 'file',
    listType: 'picture-card',
    showUploadList: false,
    accept: 'image/png,image/jpeg,image/webp,image/gif',
    beforeUpload: (file) => {
      const allowed = ['image/png', 'image/jpeg', 'image/webp', 'image/gif']
      if (!allowed.includes(file.type)) {
        message.error('仅支持 PNG、JPG、WEBP、GIF 图片')
        return Upload.LIST_IGNORE
      }
      if (file.size > 2 * 1024 * 1024) {
        message.error('图片大小不能超过 2MB')
        return Upload.LIST_IGNORE
      }
      return true
    },
    customRequest: async ({ file, onSuccess, onError }) => {
      setUploading(true)
      try {
        const result = await uploadFile(file as File)
        setImageUrl(result.url)
        message.success('配图已上传')
        onSuccess?.(result)
      } catch (err) {
        message.error(errorMessage(err, '图片上传失败'))
        onError?.(err as Error)
      } finally {
        setUploading(false)
      }
    },
  }

  const columns: TableProps<Product>['columns'] = [
    {
      title: '商品名称',
      dataIndex: 'name',
      key: 'name',
      render: (_, record) => (
        <Space size="middle">
          <ProductThumb product={record} />
          <div>
            <Text strong>{record.name}</Text>
            <br />
            <Text type="secondary">{record.flavor_note}</Text>
          </div>
        </Space>
      ),
    },
    { title: '分类', dataIndex: 'category_name', key: 'category_name', width: 100 },
    {
      title: '售价',
      dataIndex: 'base_price_cents',
      key: 'base_price_cents',
      width: 110,
      render: (value: number) => formatPrice(value),
    },
    {
      title: '近 7 日销量',
      dataIndex: 'sold_7d',
      key: 'sold_7d',
      width: 130,
      sorter: (a, b) => a.sold_7d - b.sold_7d,
      render: (value: number) => `${value} 杯`,
    },
    {
      title: '上架状态',
      dataIndex: 'status',
      key: 'status',
      width: 120,
      render: (_, record) => (
        <Switch
          aria-label={`${record.name} 上架状态`}
          checked={record.status === 'on_sale'}
          checkedChildren="在售"
          unCheckedChildren="下架"
          onChange={(checked) => void toggleStatus(record, checked)}
        />
      ),
    },
    {
      title: '操作',
      key: 'action',
      width: 90,
      render: (_, record) => (
        <Button type="link" size="small" style={{ paddingInline: 0 }} onClick={() => openEditModal(record)}>
          编辑
        </Button>
      ),
    },
  ]

  return (
    <div>
      <Flex align="center" justify="space-between" wrap gap={12} style={{ marginBottom: 20 }}>
        <Title level={3} style={{ margin: 0 }}>
          商品管理
        </Title>
        <Button type="primary" icon={<PlusOutlined />} onClick={openCreateModal}>
          新增商品
        </Button>
      </Flex>

      <Card>
        <Flex align="center" justify="space-between" gap={16} wrap style={{ marginBottom: 24 }}>
          <Segmented
            options={['全部', '在售中', '已下架']}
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
              placeholder="搜索商品名称"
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

        <Table<Product>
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
        title={editing ? '编辑商品' : '新增商品'}
        open={modalOpen}
        onCancel={closeModal}
        onOk={() => form.submit()}
        okText={editing ? '保存更改' : '保存并上架'}
        cancelText="取消"
        confirmLoading={saving}
        width={620}
        forceRender
      >
        <Form<ProductFormValues> form={form} layout="vertical" onFinish={handleSubmit}>
          <Form.Item
            name="name"
            label="商品名称"
            rules={[{ required: true, whitespace: true, message: '请填写商品名称' }]}
          >
            <Input maxLength={32} showCount placeholder="如 燕麦拿铁" />
          </Form.Item>
          <Form.Item
            name="flavor_note"
            label="风味描述"
            rules={[{ required: true, whitespace: true, message: '请填写风味描述' }]}
          >
            <Input maxLength={64} showCount placeholder="如 燕麦奶 · 双份浓缩" />
          </Form.Item>
          <Row gutter={16}>
            <Col xs={24} sm={12}>
              <Form.Item
                name="category_id"
                label="分类"
                rules={[{ required: true, message: '请选择分类' }]}
              >
                <Select
                  placeholder="请选择分类"
                  options={categories.map((category) => ({
                    label: category.name,
                    value: category.id,
                  }))}
                />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item
                name="price"
                label="售价"
                rules={[{ required: true, message: '请输入售价' }]}
              >
                <InputNumber prefix="¥" min={1} max={999} precision={2} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col xs={24} sm={12}>
              <Form.Item
                name="temperature_type"
                label="饮品温度"
                rules={[{ required: true, message: '请选择饮品温度' }]}
              >
                <Select options={TEMPERATURE_OPTIONS} />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item label="饮品配图">
            <Flex align="center" gap={12} wrap>
              <Upload {...uploadProps}>
                {imageUrl ? (
                  <img
                    src={imageUrl}
                    alt="商品配图"
                    style={{ width: 96, height: 96, objectFit: 'cover', borderRadius: 8 }}
                  />
                ) : (
                  <div style={{ color: '#8c8c8c' }}>
                    {uploading ? <LoadingOutlined /> : <PlusOutlined />}
                    <div style={{ marginTop: 8, fontSize: 12 }}>上传配图</div>
                  </div>
                )}
              </Upload>
              {imageUrl && (
                <Button type="link" size="small" onClick={() => setImageUrl('')}>
                  移除配图
                </Button>
              )}
              <Text type="secondary">支持 PNG / JPG / WEBP / GIF，不超过 2MB</Text>
            </Flex>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
