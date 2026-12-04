// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateQuotaRoutingRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *CreateQuotaRoutingRuleResponseBody
	GetData() *string
	SetRequestId(v string) *CreateQuotaRoutingRuleResponseBody
	GetRequestId() *string
}

type CreateQuotaRoutingRuleResponseBody struct {
	// The result returned after the routing rule is successfully created.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The request ID of the call, which can be used to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateQuotaRoutingRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateQuotaRoutingRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateQuotaRoutingRuleResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateQuotaRoutingRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateQuotaRoutingRuleResponseBody) SetData(v string) *CreateQuotaRoutingRuleResponseBody {
	s.Data = &v
	return s
}

func (s *CreateQuotaRoutingRuleResponseBody) SetRequestId(v string) *CreateQuotaRoutingRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateQuotaRoutingRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
