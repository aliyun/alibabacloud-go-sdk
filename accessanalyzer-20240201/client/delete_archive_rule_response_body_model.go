// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteArchiveRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteArchiveRuleResponseBody
	GetRequestId() *string
}

type DeleteArchiveRuleResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A0D8EF11-AB34-5CD6-B7B0-2F1A0DB9C123
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteArchiveRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteArchiveRuleResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteArchiveRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteArchiveRuleResponseBody) SetRequestId(v string) *DeleteArchiveRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteArchiveRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
