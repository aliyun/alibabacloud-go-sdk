// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReversedDisableReplicationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ReversedDisableReplicationResponseBody
	GetCode() *string
	SetMessage(v string) *ReversedDisableReplicationResponseBody
	GetMessage() *string
	SetRequestId(v string) *ReversedDisableReplicationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ReversedDisableReplicationResponseBody
	GetSuccess() *bool
}

type ReversedDisableReplicationResponseBody struct {
	// Return code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Request ID.
	//
	// example:
	//
	// 5904D638-152A-5F1F-8652-E535EABF3ABA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation succeeded.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ReversedDisableReplicationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReversedDisableReplicationResponseBody) GoString() string {
	return s.String()
}

func (s *ReversedDisableReplicationResponseBody) GetCode() *string {
	return s.Code
}

func (s *ReversedDisableReplicationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ReversedDisableReplicationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ReversedDisableReplicationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ReversedDisableReplicationResponseBody) SetCode(v string) *ReversedDisableReplicationResponseBody {
	s.Code = &v
	return s
}

func (s *ReversedDisableReplicationResponseBody) SetMessage(v string) *ReversedDisableReplicationResponseBody {
	s.Message = &v
	return s
}

func (s *ReversedDisableReplicationResponseBody) SetRequestId(v string) *ReversedDisableReplicationResponseBody {
	s.RequestId = &v
	return s
}

func (s *ReversedDisableReplicationResponseBody) SetSuccess(v bool) *ReversedDisableReplicationResponseBody {
	s.Success = &v
	return s
}

func (s *ReversedDisableReplicationResponseBody) Validate() error {
	return dara.Validate(s)
}
