package ierr

const (
	CodeSuccess = 200 // 成功
	// ===== 通用错误码 1000-1099 =====
	CodeInvalidArgument = 1001 // 参数错误
	CodeUnauthorized    = 1002 // 未授权
	CodeForbidden       = 1003 // 权限不足
	CodeNotFound        = 1004 // 资源未找到
	CodeInternalError   = 1005 // 内部服务器错误
	CodeDatabaseError   = 1006 // 数据库错误
	CodeNoChanges       = 1007 // 无变更
	// ===== 认证错误码 1100-1199 =====
	CodeInvalidCredentials = 1101 // 用户名或密码错误
	CodeSessionExpired     = 1102 // 会话已过期
)

var ErrorCodeMessages = map[int]string{
	CodeSuccess:           "成功",
	CodeInvalidArgument:   "参数错误",
	CodeUnauthorized:      "未授权",
	CodeForbidden:         "权限不足",
	CodeNotFound:          "资源未找到",
	CodeInternalError:     "内部服务器错误",
	CodeDatabaseError:     "数据库错误",
	CodeNoChanges:         "无变更",
	CodeInvalidCredentials: "用户名或密码错误",
	CodeSessionExpired:     "会话已过期",
}

// GetErrorMessage 获取错误码对应的中文描述
func GetErrorMessage(code int) string {
	if msg, ok := ErrorCodeMessages[code]; ok {
		return msg
	}
	return "未知错误"
}
