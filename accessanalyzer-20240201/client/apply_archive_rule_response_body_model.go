// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyArchiveRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ApplyArchiveRuleResponseBody
	GetRequestId() *string
}

type ApplyArchiveRuleResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 29DC0726-CDA5-5D68-9723-5F3A044CB8ED
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ApplyArchiveRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ApplyArchiveRuleResponseBody) GoString() string {
	return s.String()
}

func (s *ApplyArchiveRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ApplyArchiveRuleResponseBody) SetRequestId(v string) *ApplyArchiveRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *ApplyArchiveRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
