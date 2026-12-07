// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceCrossAccountAcrConfigAgentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetCode() *string
	SetCurrentPullRoleArn(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetCurrentPullRoleArn() *string
	SetHttpStatusCode(v int32) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetHttpStatusCode() *int32
	SetImpactToken(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetImpactToken() *string
	SetItems(v []*ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetItems() []*ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems
	SetMaxResults(v int32) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
	GetTotalCount() *int64
}

type ListWorkspaceCrossAccountAcrConfigAgentsResponseBody struct {
	// The business status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The current pull role from the same snapshot as the confirmation credential.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/acr-pull
	CurrentPullRoleArn *string `json:"currentPullRoleArn,omitempty" xml:"currentPullRoleArn,omitempty"`
	// The HTTP status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The impact confirmation credential issued by the server. It is bound to the tenant, workspace, instance, current role revision, and the complete set of associated agent IDs. It is also issued for an empty list.
	//
	// This parameter is required.
	//
	// example:
	//
	// opaque-confirmation
	ImpactToken *string `json:"impactToken,omitempty" xml:"impactToken,omitempty"`
	// The associated agents on the current page.
	//
	// This parameter is required.
	Items []*ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// Returns the default page size of 20 when maxResults is omitted or set to 0 in the request.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The response message.
	//
	// This parameter is required.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The cursor for the next page. Empty for the last page.
	//
	// example:
	//
	// opaque-cursor
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345678-1234-1234-1234-123456789012
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of deduplicated agents in the current snapshot.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GoString() string {
	return s.String()
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetCurrentPullRoleArn() *string {
	return s.CurrentPullRoleArn
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetImpactToken() *string {
	return s.ImpactToken
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetItems() []*ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems {
	return s.Items
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetCode(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.Code = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetCurrentPullRoleArn(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.CurrentPullRoleArn = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetHttpStatusCode(v int32) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetImpactToken(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.ImpactToken = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetItems(v []*ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.Items = v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetMaxResults(v int32) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetMessage(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.Message = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetNextToken(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetRequestId(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetSuccess(v bool) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.Success = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) SetTotalCount(v int64) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems struct {
	// The stable identifier of the associated agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// agent-orders
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The display name of the associated agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// Order Assistant
	AgentName *string `json:"agentName,omitempty" xml:"agentName,omitempty"`
}

func (s ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems) GetAgentId() *string {
	return s.AgentId
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems) GetAgentName() *string {
	return s.AgentName
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems) SetAgentId(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems {
	s.AgentId = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems) SetAgentName(v string) *ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems {
	s.AgentName = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
