// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAgentSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateAgentSessionResponseBody
	GetRequestId() *string
}

type UpdateAgentSessionResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateAgentSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAgentSessionResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAgentSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAgentSessionResponseBody) SetRequestId(v string) *UpdateAgentSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAgentSessionResponseBody) Validate() error {
	return dara.Validate(s)
}
