// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateArchiveRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateArchiveRuleResponseBody
	GetRequestId() *string
}

type CreateArchiveRuleResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 330471C2-F8D7-5EAA-9AED-AC3D79C209AC
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateArchiveRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateArchiveRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateArchiveRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateArchiveRuleResponseBody) SetRequestId(v string) *CreateArchiveRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateArchiveRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
