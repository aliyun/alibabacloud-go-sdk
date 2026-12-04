// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListQuotaRoutingRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*string) *ListQuotaRoutingRulesResponseBody
	GetData() []*string
	SetRequestId(v string) *ListQuotaRoutingRulesResponseBody
	GetRequestId() *string
}

type ListQuotaRoutingRulesResponseBody struct {
	// The list of routing rule names for the specified sub-quota.
	Data []*string `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListQuotaRoutingRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListQuotaRoutingRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListQuotaRoutingRulesResponseBody) GetData() []*string {
	return s.Data
}

func (s *ListQuotaRoutingRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListQuotaRoutingRulesResponseBody) SetData(v []*string) *ListQuotaRoutingRulesResponseBody {
	s.Data = v
	return s
}

func (s *ListQuotaRoutingRulesResponseBody) SetRequestId(v string) *ListQuotaRoutingRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListQuotaRoutingRulesResponseBody) Validate() error {
	return dara.Validate(s)
}
