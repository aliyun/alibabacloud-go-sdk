// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQwenScanOcrResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *QwenScanOcrResponseBody
	GetRequestId() *string
}

type QwenScanOcrResponseBody struct {
	// example:
	//
	// b1e2c3d4-5f6a-4789-90ab-1234567890cd
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s QwenScanOcrResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QwenScanOcrResponseBody) GoString() string {
	return s.String()
}

func (s *QwenScanOcrResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QwenScanOcrResponseBody) SetRequestId(v string) *QwenScanOcrResponseBody {
	s.RequestId = &v
	return s
}

func (s *QwenScanOcrResponseBody) Validate() error {
	return dara.Validate(s)
}
