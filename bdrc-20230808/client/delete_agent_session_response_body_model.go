// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteAgentSessionResponseBody
	GetRequestId() *string
}

type DeleteAgentSessionResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteAgentSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentSessionResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteAgentSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteAgentSessionResponseBody) SetRequestId(v string) *DeleteAgentSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteAgentSessionResponseBody) Validate() error {
	return dara.Validate(s)
}
