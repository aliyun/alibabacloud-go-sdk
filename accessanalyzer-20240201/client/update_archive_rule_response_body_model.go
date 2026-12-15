// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateArchiveRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateArchiveRuleResponseBody
	GetRequestId() *string
}

type UpdateArchiveRuleResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateArchiveRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateArchiveRuleResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateArchiveRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateArchiveRuleResponseBody) SetRequestId(v string) *UpdateArchiveRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateArchiveRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
