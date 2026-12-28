// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteSessionResponseBody
	GetRequestId() *string
}

type DeleteSessionResponseBody struct {
	// The request ID used to locate and troubleshoot issues.
	//
	// example:
	//
	// 01A2BA7D-C6B9-1234-ABCD-0123456789AB
	RequestId *string `json:"request_id,omitempty" xml:"request_id,omitempty"`
}

func (s DeleteSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSessionResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSessionResponseBody) SetRequestId(v string) *DeleteSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSessionResponseBody) Validate() error {
	return dara.Validate(s)
}
