// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDnsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyDnsResponseBody
	GetRequestId() *string
	SetResult(v string) *ModifyDnsResponseBody
	GetResult() *string
	SetSuccess(v bool) *ModifyDnsResponseBody
	GetSuccess() *bool
}

type ModifyDnsResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-4718-9012-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The returned data for the domain name configuration modification.
	//
	// example:
	//
	// F2C5B6A8-DD04-51F5-AAD5-BA2FE6FD****
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ModifyDnsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyDnsResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyDnsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyDnsResponseBody) GetResult() *string {
	return s.Result
}

func (s *ModifyDnsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyDnsResponseBody) SetRequestId(v string) *ModifyDnsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyDnsResponseBody) SetResult(v string) *ModifyDnsResponseBody {
	s.Result = &v
	return s
}

func (s *ModifyDnsResponseBody) SetSuccess(v bool) *ModifyDnsResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyDnsResponseBody) Validate() error {
	return dara.Validate(s)
}
