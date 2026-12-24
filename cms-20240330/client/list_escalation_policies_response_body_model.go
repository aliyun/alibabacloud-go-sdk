// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEscalationPoliciesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEscalationPolicyList(v []*IncidentEscalationPolicyForView) *ListEscalationPoliciesResponseBody
	GetEscalationPolicyList() []*IncidentEscalationPolicyForView
	SetMaxResults(v int32) *ListEscalationPoliciesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEscalationPoliciesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEscalationPoliciesResponseBody
	GetRequestId() *string
}

type ListEscalationPoliciesResponseBody struct {
	// The list of alert escalation policies returned on the current page.
	EscalationPolicyList []*IncidentEscalationPolicyForView `json:"escalationPolicyList,omitempty" xml:"escalationPolicyList,omitempty" type:"Repeated"`
	// The maximum number of entries returned in the current request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token used to retrieve the next page. To retrieve the next page, pass this value to the nextToken request parameter. Pagination ends when the token is empty. Even if the number of entries on the current page reaches the value of maxResults, the next page may still be empty.
	//
	// example:
	//
	// ZXhhbXBsZS1jdXJzb3ItMQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// cms_7c4b26d4eb314f7b829ae2fe78965103
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListEscalationPoliciesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEscalationPoliciesResponseBody) GoString() string {
	return s.String()
}

func (s *ListEscalationPoliciesResponseBody) GetEscalationPolicyList() []*IncidentEscalationPolicyForView {
	return s.EscalationPolicyList
}

func (s *ListEscalationPoliciesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEscalationPoliciesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEscalationPoliciesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEscalationPoliciesResponseBody) SetEscalationPolicyList(v []*IncidentEscalationPolicyForView) *ListEscalationPoliciesResponseBody {
	s.EscalationPolicyList = v
	return s
}

func (s *ListEscalationPoliciesResponseBody) SetMaxResults(v int32) *ListEscalationPoliciesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEscalationPoliciesResponseBody) SetNextToken(v string) *ListEscalationPoliciesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEscalationPoliciesResponseBody) SetRequestId(v string) *ListEscalationPoliciesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEscalationPoliciesResponseBody) Validate() error {
	if s.EscalationPolicyList != nil {
		for _, item := range s.EscalationPolicyList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
