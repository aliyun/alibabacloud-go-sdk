// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenQwenScanServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *OpenQwenScanServiceResponseBody
	GetRequestId() *string
}

type OpenQwenScanServiceResponseBody struct {
	// example:
	//
	// b1e2c3d4-5f6a-4789-90ab-1234567890cd
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s OpenQwenScanServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OpenQwenScanServiceResponseBody) GoString() string {
	return s.String()
}

func (s *OpenQwenScanServiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OpenQwenScanServiceResponseBody) SetRequestId(v string) *OpenQwenScanServiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *OpenQwenScanServiceResponseBody) Validate() error {
	return dara.Validate(s)
}
