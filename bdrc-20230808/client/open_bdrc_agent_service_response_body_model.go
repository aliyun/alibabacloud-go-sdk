// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenBdrcAgentServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *OpenBdrcAgentServiceResponseBody
	GetRequestId() *string
}

type OpenBdrcAgentServiceResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OpenBdrcAgentServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OpenBdrcAgentServiceResponseBody) GoString() string {
	return s.String()
}

func (s *OpenBdrcAgentServiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OpenBdrcAgentServiceResponseBody) SetRequestId(v string) *OpenBdrcAgentServiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *OpenBdrcAgentServiceResponseBody) Validate() error {
	return dara.Validate(s)
}
