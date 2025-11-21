package common

import (
	"encoding/json"
	http2 "net/http"

	"github.com/fengtu957/frps_manager/internal/ierr"

	"github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type Message struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func HandlerFunc(f func(ctx http.Context) (any, error)) func(ctx http.Context) error {
	return func(ctx http.Context) error {
		data, err := f(ctx)
		if err != nil {
			// 拦截错误并转换为标准的Message格式
			return convertErrorToMessage(ctx, err)
		}
		return RenderJson(ctx, &Message{Code: ierr.CodeSuccess, Message: "success", Data: data})
	}
}

// convertErrorToMessage 将error转换为统一的Message响应格式
func convertErrorToMessage(ctx http.Context, err error) error {
	// 检查是否是自定义的IError类型
	if ierror, ok := err.(*ierr.IError); ok {
		// 根据SubCode映射到业务错误码
		businessCode := mapHTTPCodeToBusinessCode(ierror.SubCode, ierror.Message)

		// 优先使用错误本身的详细消息，若为空再使用默认描述
		message := ierror.Message
		if message == "" {
			message = ierr.GetErrorMessage(businessCode)
		}
		if message == "" {
			message = "未知错误"
		}

		return RenderJson(ctx, &Message{
			Code:    businessCode,
			Message: message,
			Data:    nil,
		})
	}

	// 如果不是IError类型，返回通用错误
	return RenderJson(ctx, &Message{
		Code:    ierr.CodeInternalError,
		Message: err.Error(),
		Data:    nil,
	})
}

// mapHTTPCodeToBusinessCode 将HTTP状态码映射为业务错误码
func mapHTTPCodeToBusinessCode(httpCode int, message string) int {
	// 如果httpCode已经是业务错误码（大于1000），直接返回
	if httpCode >= 1000 {
		return httpCode
	}

	// 根据HTTP状态码映射到通用业务错误码
	switch httpCode {
	case http2.StatusBadRequest:
		return ierr.CodeInvalidArgument
	case http2.StatusUnauthorized:
		return ierr.CodeUnauthorized
	case http2.StatusForbidden:
		return ierr.CodeForbidden
	case http2.StatusNotFound:
		return ierr.CodeNotFound
	case http2.StatusInternalServerError:
		return ierr.CodeInternalError
	default:
		return ierr.CodeInternalError
	}
}

func RenderJson(ctx http.Context, data interface{}) error {
	var buf []byte
	var err error

	// 如果data是Message类型且Data字段是proto消息，使用protojson序列化
	if msg, ok := data.(*Message); ok && msg.Data != nil {
		if protoMsg, ok := msg.Data.(proto.Message); ok {
			// 使用protojson序列化proto消息（EmitUnpopulated去除omitempty效果）
			marshaler := protojson.MarshalOptions{
				EmitUnpopulated: true,
			}
			protoBytes, err := marshaler.Marshal(protoMsg)
			if err != nil {
				return err
			}
			// 将proto序列化结果转为map
			var protoData map[string]interface{}
			if err := json.Unmarshal(protoBytes, &protoData); err != nil {
				return err
			}
			// 用标准json序列化整个Message（Data现在是map）
			msg.Data = protoData
			buf, err = json.Marshal(msg)
			if err != nil {
				return err
			}
		} else {
			// Data不是proto消息，直接序列化
			buf, err = json.Marshal(data)
			if err != nil {
				return err
			}
		}
	} else {
		// 不是Message类型，直接序列化
		buf, err = json.Marshal(data)
		if err != nil {
			return err
		}
	}

	w := ctx.Response()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_, err = w.Write(buf)
	return err
}
