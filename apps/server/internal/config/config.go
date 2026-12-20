package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	MySQL   MySQLConf
	Redis   redis.RedisConf
	Auth    AuthConf
	Storage StorageConf
}

type MySQLConf struct {
	DataSource string
}

type StorageConf struct {
	UploadDir string `json:",default=data/uploads"`
	AssetDir  string `json:",default=assets/products"`
}

type AuthConf struct {
	AdminSecret           string
	AdminTokenTTLHours    int `json:",default=24"`
	MerchantSecret        string
	MerchantTokenTTLHours int `json:",default=24"`
	CustomerSecret        string
	CustomerTokenTTLHours int `json:",default=24"`
}
