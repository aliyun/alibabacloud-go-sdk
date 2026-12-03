// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableReplicationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DisableReplicationResponseBody
	GetCode() *string
	SetMessage(v string) *DisableReplicationResponseBody
	GetMessage() *string
	SetRequestId(v string) *DisableReplicationResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DisableReplicationResponseBody
	GetSuccess() *bool
}

type DisableReplicationResponseBody struct {
	// Interface status or POP error code. Value descriptions are as follows: 2xx: Success. 3xx: Redirection. 4xx: Request error. 5xx: Server error.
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
	// The ID of the request.
	//
	// example:
	//
	// B7F69F73-51C4-5D3F-B2BE-E1BD99022C15
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation succeeded.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DisableReplicationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableReplicationResponseBody) GoString() string {
	return s.String()
}

func (s *DisableReplicationResponseBody) GetCode() *string {
	return s.Code
}

func (s *DisableReplicationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DisableReplicationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableReplicationResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DisableReplicationResponseBody) SetCode(v string) *DisableReplicationResponseBody {
	s.Code = &v
	return s
}

func (s *DisableReplicationResponseBody) SetMessage(v string) *DisableReplicationResponseBody {
	s.Message = &v
	return s
}

func (s *DisableReplicationResponseBody) SetRequestId(v string) *DisableReplicationResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableReplicationResponseBody) SetSuccess(v bool) *DisableReplicationResponseBody {
	s.Success = &v
	return s
}

func (s *DisableReplicationResponseBody) Validate() error {
	return dara.Validate(s)
}
