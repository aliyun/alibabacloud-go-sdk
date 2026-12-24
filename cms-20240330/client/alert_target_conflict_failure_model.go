// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictFailure interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *AlertTargetConflictFailure
	GetCode() *string
	SetMessage(v string) *AlertTargetConflictFailure
	GetMessage() *string
}

type AlertTargetConflictFailure struct {
	// 检测阶段的安全失败码，不是接口调用错误码。
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 安全通用失败说明，不包含客户配置、SQL、URL 或凭证。
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s AlertTargetConflictFailure) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictFailure) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictFailure) GetCode() *string {
	return s.Code
}

func (s *AlertTargetConflictFailure) GetMessage() *string {
	return s.Message
}

func (s *AlertTargetConflictFailure) SetCode(v string) *AlertTargetConflictFailure {
	s.Code = &v
	return s
}

func (s *AlertTargetConflictFailure) SetMessage(v string) *AlertTargetConflictFailure {
	s.Message = &v
	return s
}

func (s *AlertTargetConflictFailure) Validate() error {
	return dara.Validate(s)
}
