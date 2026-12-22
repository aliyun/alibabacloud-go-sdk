// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteProtectionModuleRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteProtectionModuleRuleResponseBody
	GetRequestId() *string
}

type DeleteProtectionModuleRuleResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 1557B42F-B889-460A-B17F-1DE5C5AD7FF2
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteProtectionModuleRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteProtectionModuleRuleResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteProtectionModuleRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteProtectionModuleRuleResponseBody) SetRequestId(v string) *DeleteProtectionModuleRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteProtectionModuleRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
