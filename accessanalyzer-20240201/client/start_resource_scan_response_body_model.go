// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartResourceScanResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *StartResourceScanResponseBody
	GetRequestId() *string
}

type StartResourceScanResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s StartResourceScanResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StartResourceScanResponseBody) GoString() string {
	return s.String()
}

func (s *StartResourceScanResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StartResourceScanResponseBody) SetRequestId(v string) *StartResourceScanResponseBody {
	s.RequestId = &v
	return s
}

func (s *StartResourceScanResponseBody) Validate() error {
	return dara.Validate(s)
}
