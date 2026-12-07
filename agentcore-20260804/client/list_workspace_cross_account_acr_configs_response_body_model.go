// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceCrossAccountAcrConfigsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListWorkspaceCrossAccountAcrConfigsResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) *ListWorkspaceCrossAccountAcrConfigsResponseBody
	GetItems() []*ListWorkspaceCrossAccountAcrConfigsResponseBodyItems
	SetMaxResults(v int32) *ListWorkspaceCrossAccountAcrConfigsResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListWorkspaceCrossAccountAcrConfigsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListWorkspaceCrossAccountAcrConfigsResponseBody
	GetTotalCount() *int64
}

type ListWorkspaceCrossAccountAcrConfigsResponseBody struct {
	// The business status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The instance configurations on the current page.
	//
	// This parameter is required.
	Items []*ListWorkspaceCrossAccountAcrConfigsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The actual number of items per page. If maxResults is omitted or set to 0 in the request, the default page size of 20 is returned.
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
	// The total number of configurations matched under the current query conditions.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListWorkspaceCrossAccountAcrConfigsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceCrossAccountAcrConfigsResponseBody) GoString() string {
	return s.String()
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) GetItems() []*ListWorkspaceCrossAccountAcrConfigsResponseBodyItems {
	return s.Items
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) SetCode(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	s.Code = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) SetHttpStatusCode(v int32) *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) SetItems(v []*ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	s.Items = v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) SetMaxResults(v int32) *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) SetMessage(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	s.Message = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) SetNextToken(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) SetRequestId(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) SetSuccess(v bool) *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	s.Success = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) SetTotalCount(v int64) *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBody) Validate() error {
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

type ListWorkspaceCrossAccountAcrConfigsResponseBodyItems struct {
	// The ACR Enterprise instance ID of the account to which the image belongs. The instance is in the same region as the current workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// cri-example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The ACR instance name.
	//
	// This parameter is required.
	//
	// example:
	//
	// Production image instance
	InstanceName *string `json:"instanceName,omitempty" xml:"instanceName,omitempty"`
	// The RAM pull role ARN of the account to which the image belongs. The role trusts agentcore.aliyuncs.com and can query the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/acr-pull
	PullRoleArn *string `json:"pullRoleArn,omitempty" xml:"pullRoleArn,omitempty"`
	// The number of agents that use this instance in at least one running version within the current workspace. The count is deduplicated by agentId and includes agents with direct pull and cache enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	RelatedAgentCount *int64 `json:"relatedAgentCount,omitempty" xml:"relatedAgentCount,omitempty"`
}

func (s ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) GetPullRoleArn() *string {
	return s.PullRoleArn
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) GetRelatedAgentCount() *int64 {
	return s.RelatedAgentCount
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) SetInstanceId(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems {
	s.InstanceId = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) SetInstanceName(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems {
	s.InstanceName = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) SetPullRoleArn(v string) *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems {
	s.PullRoleArn = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) SetRelatedAgentCount(v int64) *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems {
	s.RelatedAgentCount = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
