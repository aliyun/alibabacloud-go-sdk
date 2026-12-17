// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOptimizeTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetExtra(v map[string]interface{}) *UpdateOptimizeTaskResponseBody
	GetExtra() map[string]interface{}
	SetRequestId(v string) *UpdateOptimizeTaskResponseBody
	GetRequestId() *string
}

type UpdateOptimizeTaskResponseBody struct {
	// The version number and update time returned when saving managed backtesting configurations. Idempotent replays return the original receipt from the first save.
	//
	// example:
	//
	// {"revision":19,"updateTime":"2026-12-15T06:00:00.123456Z"}
	Extra map[string]interface{} `json:"extra,omitempty" xml:"extra,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-3D4E-5F6G-7H8I9J0K1L2M
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateOptimizeTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateOptimizeTaskResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateOptimizeTaskResponseBody) GetExtra() map[string]interface{} {
	return s.Extra
}

func (s *UpdateOptimizeTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateOptimizeTaskResponseBody) SetExtra(v map[string]interface{}) *UpdateOptimizeTaskResponseBody {
	s.Extra = v
	return s
}

func (s *UpdateOptimizeTaskResponseBody) SetRequestId(v string) *UpdateOptimizeTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateOptimizeTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
