// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveQuotaRoutingRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *RemoveQuotaRoutingRuleResponseBody
	GetData() *string
	SetRequestId(v string) *RemoveQuotaRoutingRuleResponseBody
	GetRequestId() *string
}

type RemoveQuotaRoutingRuleResponseBody struct {
	// The result returned after the routing rule is successfully deleted.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RemoveQuotaRoutingRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveQuotaRoutingRuleResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveQuotaRoutingRuleResponseBody) GetData() *string {
	return s.Data
}

func (s *RemoveQuotaRoutingRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveQuotaRoutingRuleResponseBody) SetData(v string) *RemoveQuotaRoutingRuleResponseBody {
	s.Data = &v
	return s
}

func (s *RemoveQuotaRoutingRuleResponseBody) SetRequestId(v string) *RemoveQuotaRoutingRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveQuotaRoutingRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
