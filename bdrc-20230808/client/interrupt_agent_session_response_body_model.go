// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInterruptAgentSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *InterruptAgentSessionResponseBody
	GetRequestId() *string
}

type InterruptAgentSessionResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s InterruptAgentSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s InterruptAgentSessionResponseBody) GoString() string {
	return s.String()
}

func (s *InterruptAgentSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *InterruptAgentSessionResponseBody) SetRequestId(v string) *InterruptAgentSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *InterruptAgentSessionResponseBody) Validate() error {
	return dara.Validate(s)
}
