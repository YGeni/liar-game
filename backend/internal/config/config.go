// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string `json:"source"`
	}
	Auth struct {
		AccessSecret string `json:"AccessSecret"`
		AccessExpire int64  `json:"AccessExpire"`
	}
}
