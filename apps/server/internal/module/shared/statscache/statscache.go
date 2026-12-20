package statscache

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

const TTLSeconds = 60

var shanghai = time.FixedZone("Asia/Shanghai", 8*3600)

// Day 返回统计缓存键使用的本地自然日（yyyyMMdd）。
func Day(now time.Time) string {
	return now.In(shanghai).Format("20060102")
}

func MerchantKey(merchantID uint64, period, day string) string {
	return fmt.Sprintf("stats:merchant:%d:%s:%s", merchantID, period, day)
}

func PlatformKey(period, day string) string {
	return fmt.Sprintf("stats:platform:%s:%s", period, day)
}

// Invalidate 删除指定商家相关与平台概览的当日缓存键（周期 7 与 30）。
func Invalidate(ctx context.Context, rds *redis.Redis, merchantID uint64, now time.Time) {
	if rds == nil {
		return
	}
	day := Day(now)
	keys := []string{
		MerchantKey(merchantID, "7", day),
		MerchantKey(merchantID, "30", day),
		PlatformKey("7", day),
		PlatformKey("30", day),
	}
	if _, err := rds.DelCtx(ctx, keys...); err != nil {
		logx.Errorf("invalidate stats cache for merchant %d failed: %v", merchantID, err)
	}
}
