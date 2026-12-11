// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertEventIntegrationPoliciesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertEventIntegrationPolicyList(v []*AlertEventIntegrationPolicyForView) *ListAlertEventIntegrationPoliciesResponseBody
	GetAlertEventIntegrationPolicyList() []*AlertEventIntegrationPolicyForView
	SetMaxResults(v int32) *ListAlertEventIntegrationPoliciesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertEventIntegrationPoliciesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListAlertEventIntegrationPoliciesResponseBody
	GetRequestId() *string
}

type ListAlertEventIntegrationPoliciesResponseBody struct {
	// The list of integrations.
	AlertEventIntegrationPolicyList []*AlertEventIntegrationPolicyForView `json:"alertEventIntegrationPolicyList,omitempty" xml:"alertEventIntegrationPolicyList,omitempty" type:"Repeated"`
	// The maximum number of results returned.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// OCAQV0pBqldexv7EidbIZw==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 264C3E89-BE6E-5F82-A484-CE9C2196C7DC
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAlertEventIntegrationPoliciesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAlertEventIntegrationPoliciesResponseBody) GoString() string {
	return s.String()
}

func (s *ListAlertEventIntegrationPoliciesResponseBody) GetAlertEventIntegrationPolicyList() []*AlertEventIntegrationPolicyForView {
	return s.AlertEventIntegrationPolicyList
}

func (s *ListAlertEventIntegrationPoliciesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertEventIntegrationPoliciesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertEventIntegrationPoliciesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAlertEventIntegrationPoliciesResponseBody) SetAlertEventIntegrationPolicyList(v []*AlertEventIntegrationPolicyForView) *ListAlertEventIntegrationPoliciesResponseBody {
	s.AlertEventIntegrationPolicyList = v
	return s
}

func (s *ListAlertEventIntegrationPoliciesResponseBody) SetMaxResults(v int32) *ListAlertEventIntegrationPoliciesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesResponseBody) SetNextToken(v string) *ListAlertEventIntegrationPoliciesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesResponseBody) SetRequestId(v string) *ListAlertEventIntegrationPoliciesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesResponseBody) Validate() error {
	if s.AlertEventIntegrationPolicyList != nil {
		for _, item := range s.AlertEventIntegrationPolicyList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
