package apperr

import "fmt"

type HTTPCode struct {
	HTTPMsg    string // 字符串错误码
	HTTPStatus int    // 对应的 HTTP 响应状态
}
type MyError struct {
	HTTPCode HTTPCode
	Msg      string //用户友好消息
	Err      error  //包装底层错误
}

func (e *MyError) Error() string {
	unwrappedErr := e.Unwrap()
	if unwrappedErr != nil {
		return fmt.Sprintf(" Msg: %s, Err: %v", e.Msg, unwrappedErr)
	}
	return fmt.Sprintf(" Msg: %s", e.Msg)
}

// 包含底层错误的业务错误
func Wrap(httpCode HTTPCode, err error) *MyError {
	if err == nil {
		return New(httpCode)
	}
	return &MyError{
		HTTPCode: httpCode,
		Err:      err,
	}
}

func (e *MyError) Unwrap() error {
	return e.Err
}

// 不包含底层错误
func New(httpCode HTTPCode) *MyError {
	return &MyError{
		HTTPCode: httpCode,
	}
}

// 允许创建时添加格式化信息
func Newf(httpCode HTTPCode, format string, a ...interface{}) *MyError {
	return &MyError{
		HTTPCode: httpCode,
		Msg:      fmt.Sprintf(format, a...),
	}
}

var (
	SUCCESS               = HTTPCode{"SUCCESS", 200}
	ErrInternalSystem     = HTTPCode{"系统内部错误", 500}
	ErrClientBadParam     = HTTPCode{"客户端请求参数无效", 400}
	ErrAuthUnauthorized   = HTTPCode{"认证失败", 401}
	ErrBusinessNotFound   = HTTPCode{"业务资源不存在", 404}
	ErrBusinessConflict   = HTTPCode{"业务状态冲突", 409}
	ErrServiceUnavailable = HTTPCode{"依赖的服务不可用", 503}
)
