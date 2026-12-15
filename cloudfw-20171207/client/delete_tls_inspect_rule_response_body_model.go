// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTlsInspectRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteTlsInspectRuleResponseBody
	GetRequestId() *string
}

type DeleteTlsInspectRuleResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 3F2BED13-F3D0-5984-80D6-******FEA88
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteTlsInspectRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteTlsInspectRuleResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteTlsInspectRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteTlsInspectRuleResponseBody) SetRequestId(v string) *DeleteTlsInspectRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteTlsInspectRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
