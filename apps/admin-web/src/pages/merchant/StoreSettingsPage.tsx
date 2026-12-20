import { useEffect, useState } from 'react'
import {
  App,
  Button,
  Card,
  Col,
  Descriptions,
  Divider,
  Form,
  Input,
  InputNumber,
  Row,
  Skeleton,
  Tag,
  TimePicker,
  Typography,
} from 'antd'
import dayjs from 'dayjs'
import type { Dayjs } from 'dayjs'
import { fetchMerchantStore, updateMerchantStore } from '../../api'
import { errorMessage } from '../../api/http'
import type { MerchantStatus, MerchantStoreInfo } from '../../types'

const { Title } = Typography

const STATUS_META: Record<MerchantStatus, { label: string; color: string }> = {
  pending: { label: '待审核', color: 'orange' },
  active: { label: '营业中', color: 'success' },
  disabled: { label: '已停用', color: 'error' },
}

interface StoreFormValues {
  merchant_name: string
  store_name: string
  address: string
  hours: [Dayjs, Dayjs]
  fee: number
}

export default function StoreSettingsPage() {
  const { message } = App.useApp()
  const [form] = Form.useForm<StoreFormValues>()
  const [info, setInfo] = useState<MerchantStoreInfo | null>(null)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)

  const applyInfo = (data: MerchantStoreInfo) => {
    setInfo(data)
    form.setFieldsValue({
      merchant_name: data.merchant_name,
      store_name: data.store_name,
      address: data.address,
      hours: [dayjs(data.open_time, 'HH:mm'), dayjs(data.close_time, 'HH:mm')],
      fee: data.delivery_fee_cents / 100,
    })
  }

  useEffect(() => {
    let active = true
    setLoading(true)
    fetchMerchantStore()
      .then((data) => {
        if (active) applyInfo(data)
      })
      .catch((err) => {
        if (active) message.error(errorMessage(err, '加载门店信息失败'))
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const onFinish = async (values: StoreFormValues) => {
    setSaving(true)
    try {
      const [open, close] = values.hours
      const updated = await updateMerchantStore({
        merchant_name: values.merchant_name.trim(),
        store_name: values.store_name.trim(),
        address: values.address.trim(),
        open_time: open.format('HH:mm'),
        close_time: close.format('HH:mm'),
        delivery_fee_cents: Math.round(values.fee * 100),
      })
      applyInfo(updated)
      message.success('门店信息已保存')
      window.dispatchEvent(new Event('doppio:store-updated'))
    } catch (err) {
      message.error(errorMessage(err, '保存失败，请检查输入'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div>
      <Title level={3} style={{ marginTop: 0, marginBottom: 20 }}>
        店铺设置
      </Title>
      <Row gutter={[16, 16]}>
        <Col xs={24} xl={15}>
          <Card title="门店信息">
            {loading ? (
              <Skeleton active />
            ) : (
              <Form<StoreFormValues> form={form} layout="vertical" onFinish={onFinish}>
                <Row gutter={16}>
                  <Col xs={24} sm={12}>
                    <Form.Item
                      name="merchant_name"
                      label="商家名称"
                      rules={[{ required: true, whitespace: true, message: '请填写商家名称' }]}
                    >
                      <Input maxLength={32} showCount />
                    </Form.Item>
                  </Col>
                  <Col xs={24} sm={12}>
                    <Form.Item
                      name="store_name"
                      label="门店名称"
                      rules={[{ required: true, whitespace: true, message: '请填写门店名称' }]}
                    >
                      <Input maxLength={32} showCount />
                    </Form.Item>
                  </Col>
                </Row>
                <Form.Item
                  name="address"
                  label="店铺地址"
                  rules={[{ required: true, whitespace: true, message: '请填写店铺地址' }]}
                >
                  <Input maxLength={64} showCount />
                </Form.Item>

                <Divider />
                <Title level={5} style={{ marginTop: 0 }}>
                  营业与配送
                </Title>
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
                    style={{ width: 320, maxWidth: '100%' }}
                  />
                </Form.Item>
                <Form.Item
                  name="fee"
                  label="每单配送费"
                  rules={[{ required: true, message: '请输入配送费' }]}
                  extra="顾客可在营业时段内预约配送或到店取餐。"
                >
                  <InputNumber prefix="¥" min={0} max={99} precision={0} style={{ width: 190 }} />
                </Form.Item>
                <Button type="primary" htmlType="submit" loading={saving}>
                  保存更改
                </Button>
              </Form>
            )}
          </Card>
        </Col>
        <Col xs={24} xl={9}>
          <Card
            title="当前门店"
            extra={
              info ? (
                <Tag color={STATUS_META[info.merchant_status].color}>
                  {STATUS_META[info.merchant_status].label}
                </Tag>
              ) : null
            }
          >
            {loading || !info ? (
              <Skeleton active />
            ) : (
              <Descriptions
                column={1}
                items={[
                  { key: 'merchant', label: '商家', children: info.merchant_name },
                  { key: 'store', label: '门店', children: info.store_name },
                  { key: 'address', label: '店铺地址', children: info.address },
                  { key: 'hours', label: '营业时间', children: `${info.open_time} – ${info.close_time}` },
                  {
                    key: 'fee',
                    label: '配送费',
                    children: `¥${(info.delivery_fee_cents / 100).toFixed(2)}`,
                  },
                  { key: 'contact', label: '负责人', children: info.contact_name },
                ]}
              />
            )}
          </Card>
        </Col>
      </Row>
    </div>
  )
}
