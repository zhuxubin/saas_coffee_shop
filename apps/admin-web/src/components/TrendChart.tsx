import type { OverviewTrendPoint } from '../types'

interface TrendChartProps {
  points: OverviewTrendPoint[]
  height?: number
}

const WIDTH = 640
const PADDING_LEFT = 8
const PADDING_RIGHT = 8
const PADDING_TOP = 16
const PADDING_BOTTOM = 12

function formatYuanShort(cents: number): string {
  const yuan = cents / 100
  if (yuan >= 10000) return `¥${(yuan / 10000).toFixed(1)}万`
  if (yuan >= 100) return `¥${Math.round(yuan)}`
  return `¥${yuan.toFixed(yuan % 1 === 0 ? 0 : 2)}`
}

export default function TrendChart({ points, height = 220 }: TrendChartProps) {
  if (points.length === 0) {
    return <div style={{ height, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#8c8c8c' }}>暂无趋势数据</div>
  }

  const maxValue = Math.max(...points.map((point) => point.amount_cents), 1)
  const innerWidth = WIDTH - PADDING_LEFT - PADDING_RIGHT
  const innerHeight = height - PADDING_TOP - PADDING_BOTTOM
  const step = points.length > 1 ? innerWidth / (points.length - 1) : 0

  const coords = points.map((point, index) => {
    const x = PADDING_LEFT + step * index
    const y = PADDING_TOP + innerHeight * (1 - point.amount_cents / maxValue)
    return { x, y, ...point }
  })

  const linePath = coords
    .map((coord, index) => `${index === 0 ? 'M' : 'L'} ${coord.x.toFixed(1)} ${coord.y.toFixed(1)}`)
    .join(' ')
  const areaPath = `${linePath} L ${coords[coords.length - 1].x.toFixed(1)} ${(
    PADDING_TOP + innerHeight
  ).toFixed(1)} L ${coords[0].x.toFixed(1)} ${(PADDING_TOP + innerHeight).toFixed(1)} Z`

  const gridLines = [0, 0.5, 1]
  const labelIndexes = Array.from(
    new Set([0, Math.floor((points.length - 1) / 2), points.length - 1]),
  )

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
        <span style={{ fontSize: 12, color: '#8c8c8c' }}>{formatYuanShort(maxValue)}</span>
        <span style={{ fontSize: 12, color: '#8c8c8c' }}>¥0</span>
      </div>
      <svg
        viewBox={`0 0 ${WIDTH} ${height}`}
        width="100%"
        height={height}
        preserveAspectRatio="none"
        role="img"
        aria-label="营业额趋势图"
        data-points={points.length}
      >
        <defs>
          <linearGradient id="trend-area" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#1677ff" stopOpacity="0.28" />
            <stop offset="100%" stopColor="#1677ff" stopOpacity="0.02" />
          </linearGradient>
        </defs>
        {gridLines.map((ratio) => {
          const y = PADDING_TOP + innerHeight * ratio
          return (
            <line
              key={ratio}
              x1={PADDING_LEFT}
              x2={WIDTH - PADDING_RIGHT}
              y1={y}
              y2={y}
              stroke="#f0f0f0"
              strokeWidth={1}
            />
          )
        })}
        <path d={areaPath} fill="url(#trend-area)" />
        <path d={linePath} fill="none" stroke="#1677ff" strokeWidth={2.5} strokeLinejoin="round" />
        {points.length <= 14 &&
          coords.map((coord) => (
            <circle key={coord.date} cx={coord.x} cy={coord.y} r={3} fill="#1677ff" />
          ))}
      </svg>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: 4 }}>
        {labelIndexes.map((index) => (
          <span key={index} style={{ fontSize: 12, color: '#8c8c8c' }}>
            {points[index].date.slice(5).replace('-', '/')}
          </span>
        ))}
      </div>
    </div>
  )
}
