// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateQuotaRoutingRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateQuotaRoutingRuleResponseBody
	GetData() *string
	SetRequestId(v string) *UpdateQuotaRoutingRuleResponseBody
	GetRequestId() *string
}

type UpdateQuotaRoutingRuleResponseBody struct {
	// The result returned after the routing rule is updated.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The ID of the request. You can use this ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateQuotaRoutingRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateQuotaRoutingRuleResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateQuotaRoutingRuleResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateQuotaRoutingRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateQuotaRoutingRuleResponseBody) SetData(v string) *UpdateQuotaRoutingRuleResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateQuotaRoutingRuleResponseBody) SetRequestId(v string) *UpdateQuotaRoutingRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateQuotaRoutingRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
