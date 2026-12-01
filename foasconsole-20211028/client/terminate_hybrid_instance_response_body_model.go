// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTerminateHybridInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *TerminateHybridInstanceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TerminateHybridInstanceResponseBody
	GetSuccess() *bool
}

type TerminateHybridInstanceResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 8C4B2D79-5C23-4FC4-8A46-D7E1B90E8216
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s TerminateHybridInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TerminateHybridInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *TerminateHybridInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TerminateHybridInstanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TerminateHybridInstanceResponseBody) SetRequestId(v string) *TerminateHybridInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *TerminateHybridInstanceResponseBody) SetSuccess(v bool) *TerminateHybridInstanceResponseBody {
	s.Success = &v
	return s
}

func (s *TerminateHybridInstanceResponseBody) Validate() error {
	return dara.Validate(s)
}
