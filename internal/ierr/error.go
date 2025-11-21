package ierr

import (
	"encoding/json"
	"fmt"
)

type IError struct {
	Code          int    `json:"code"`                     // 状态码
	SubCode       int    `json:"sub_code"`                 // 子状态码
	Message       string `json:"message"`                  // 错误消息 一般返回给相关方
	Reason        string `json:"reason"`                   // 错误原因 一般做日志记录
	Level         Level  `json:"level"`                    // 错误等级
	RetryInterval int64  `json:"retry_interval,omitempty"` // 重试间隔时间（单位：ms（毫秒））
}

func (e *IError) Error() string {
	// 使用json.Marshal来确保正确的JSON格式和字符转义
	errorResponse := map[string]interface{}{
		"code":    e.Code,
		"subCode": e.SubCode,
		"message": e.Message,
		"reason":  e.Reason,
		"level":   e.Level.String(),
	}

	if e.RetryInterval > 0 {
		errorResponse["retry_interval"] = e.RetryInterval
	}

	jsonBytes, err := json.Marshal(errorResponse)
	if err != nil {
		// 如果JSON序列化失败，返回一个安全的错误格式
		return fmt.Sprintf(`{"code":%d,"message":"JSON serialization error","reason":"Failed to serialize error response"}`, e.Code)
	}

	return string(jsonBytes)
}

// NewIError 创建新的IError
func NewIError(code, subCode int, message, reason string, level Level) *IError {
	return &IError{
		Code:    code,
		SubCode: subCode,
		Message: message,
		Reason:  reason,
		Level:   level,
	}
}

// NewError 创建新的IError（简化版本，使用默认的subCode和level）
func NewError(code int, message string) *IError {
	return &IError{
		Code:    code,
		SubCode: code,
		Message: message,
		Reason:  message,
		Level:   LevelError,
	}
}