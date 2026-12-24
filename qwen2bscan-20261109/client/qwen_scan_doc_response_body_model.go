// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQwenScanDocResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *QwenScanDocResponseBody
	GetRequestId() *string
}

type QwenScanDocResponseBody struct {
	// example:
	//
	// b1e2c3d4-5f6a-4789-90ab-1234567890cd
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QwenScanDocResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QwenScanDocResponseBody) GoString() string {
	return s.String()
}

func (s *QwenScanDocResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QwenScanDocResponseBody) SetRequestId(v string) *QwenScanDocResponseBody {
	s.RequestId = &v
	return s
}

func (s *QwenScanDocResponseBody) Validate() error {
	return dara.Validate(s)
}
