// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyModuleConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFailedCount(v int32) *ModifyModuleConfigResponseBody
	GetFailedCount() *int32
	SetRequestId(v string) *ModifyModuleConfigResponseBody
	GetRequestId() *string
	SetSuccessCount(v int32) *ModifyModuleConfigResponseBody
	GetSuccessCount() *int32
}

type ModifyModuleConfigResponseBody struct {
	FailedCount  *int32  `json:"FailedCount,omitempty" xml:"FailedCount,omitempty"`
	RequestId    *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	SuccessCount *int32  `json:"SuccessCount,omitempty" xml:"SuccessCount,omitempty"`
}

func (s ModifyModuleConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyModuleConfigResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyModuleConfigResponseBody) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *ModifyModuleConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyModuleConfigResponseBody) GetSuccessCount() *int32 {
	return s.SuccessCount
}

func (s *ModifyModuleConfigResponseBody) SetFailedCount(v int32) *ModifyModuleConfigResponseBody {
	s.FailedCount = &v
	return s
}

func (s *ModifyModuleConfigResponseBody) SetRequestId(v string) *ModifyModuleConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyModuleConfigResponseBody) SetSuccessCount(v int32) *ModifyModuleConfigResponseBody {
	s.SuccessCount = &v
	return s
}

func (s *ModifyModuleConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
