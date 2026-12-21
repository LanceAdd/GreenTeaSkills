package exception

var (
	TokenMissingError = apiError(50000, "token缺失")
	DBError           = apiError(50013, "数据库错误")
	CacheError        = apiError(50014, "缓存错误")
	// ... 其余业务码同此：动作/状态 + Error 命名，消息写最终用户可见文案
)
