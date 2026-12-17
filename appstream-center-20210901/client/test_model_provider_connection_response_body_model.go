// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestModelProviderConnectionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *TestModelProviderConnectionResponseBody
	GetRequestId() *string
}

type TestModelProviderConnectionResponseBody struct {
	// The request ID for this connection test.
	//
	// example:
	//
	// XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s TestModelProviderConnectionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TestModelProviderConnectionResponseBody) GoString() string {
	return s.String()
}

func (s *TestModelProviderConnectionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TestModelProviderConnectionResponseBody) SetRequestId(v string) *TestModelProviderConnectionResponseBody {
	s.RequestId = &v
	return s
}

func (s *TestModelProviderConnectionResponseBody) Validate() error {
	return dara.Validate(s)
}
