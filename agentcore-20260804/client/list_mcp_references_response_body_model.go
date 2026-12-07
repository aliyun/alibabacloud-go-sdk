// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMcpReferencesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListMcpReferencesResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListMcpReferencesResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListMcpReferencesResponseBodyItems) *ListMcpReferencesResponseBody
	GetItems() []*ListMcpReferencesResponseBodyItems
	SetMaxResults(v int32) *ListMcpReferencesResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListMcpReferencesResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListMcpReferencesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListMcpReferencesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListMcpReferencesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListMcpReferencesResponseBody
	GetTotalCount() *int64
}

type ListMcpReferencesResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The list of references.
	Items []*ListMcpReferencesResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The maximum number of results per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The token for the next page.
	//
	// example:
	//
	// next-token-123
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// request-123456
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of references.
	//
	// example:
	//
	// 2
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListMcpReferencesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMcpReferencesResponseBody) GoString() string {
	return s.String()
}

func (s *ListMcpReferencesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListMcpReferencesResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListMcpReferencesResponseBody) GetItems() []*ListMcpReferencesResponseBodyItems {
	return s.Items
}

func (s *ListMcpReferencesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMcpReferencesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListMcpReferencesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMcpReferencesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMcpReferencesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListMcpReferencesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMcpReferencesResponseBody) SetCode(v string) *ListMcpReferencesResponseBody {
	s.Code = &v
	return s
}

func (s *ListMcpReferencesResponseBody) SetHttpStatusCode(v int32) *ListMcpReferencesResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListMcpReferencesResponseBody) SetItems(v []*ListMcpReferencesResponseBodyItems) *ListMcpReferencesResponseBody {
	s.Items = v
	return s
}

func (s *ListMcpReferencesResponseBody) SetMaxResults(v int32) *ListMcpReferencesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListMcpReferencesResponseBody) SetMessage(v string) *ListMcpReferencesResponseBody {
	s.Message = &v
	return s
}

func (s *ListMcpReferencesResponseBody) SetNextToken(v string) *ListMcpReferencesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListMcpReferencesResponseBody) SetRequestId(v string) *ListMcpReferencesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMcpReferencesResponseBody) SetSuccess(v bool) *ListMcpReferencesResponseBody {
	s.Success = &v
	return s
}

func (s *ListMcpReferencesResponseBody) SetTotalCount(v int64) *ListMcpReferencesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListMcpReferencesResponseBody) Validate() error {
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

type ListMcpReferencesResponseBodyItems struct {
	// The name of the referenced object.
	//
	// example:
	//
	// my-virtual-mcp
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The ID of the referenced object.
	//
	// example:
	//
	// mcp-server-virtual-1
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The reference status. Valid values: ACTIVE, PENDING, REMOVING, or UNKNOWN.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The object type. Valid values: VIRTUAL_MCP or AGENT.
	//
	// example:
	//
	// VIRTUAL_MCP
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListMcpReferencesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListMcpReferencesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListMcpReferencesResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListMcpReferencesResponseBodyItems) GetResourceId() *string {
	return s.ResourceId
}

func (s *ListMcpReferencesResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListMcpReferencesResponseBodyItems) GetType() *string {
	return s.Type
}

func (s *ListMcpReferencesResponseBodyItems) SetName(v string) *ListMcpReferencesResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListMcpReferencesResponseBodyItems) SetResourceId(v string) *ListMcpReferencesResponseBodyItems {
	s.ResourceId = &v
	return s
}

func (s *ListMcpReferencesResponseBodyItems) SetStatus(v string) *ListMcpReferencesResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListMcpReferencesResponseBodyItems) SetType(v string) *ListMcpReferencesResponseBodyItems {
	s.Type = &v
	return s
}

func (s *ListMcpReferencesResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
