// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListManagedAgentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListManagedAgentsResponseBody
	GetCode() *string
	SetItems(v []*ListManagedAgentsResponseBodyItems) *ListManagedAgentsResponseBody
	GetItems() []*ListManagedAgentsResponseBodyItems
	SetMessage(v string) *ListManagedAgentsResponseBody
	GetMessage() *string
	SetPage(v int64) *ListManagedAgentsResponseBody
	GetPage() *int64
	SetPageSize(v int64) *ListManagedAgentsResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *ListManagedAgentsResponseBody
	GetRequestId() *string
	SetTotal(v int64) *ListManagedAgentsResponseBody
	GetTotal() *int64
}

type ListManagedAgentsResponseBody struct {
	// The business execution status code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The summaries of the manageable digital employees on the current page. If no results are found, an empty array is returned.
	Items []*ListManagedAgentsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The business result description. If the request fails, this parameter contains the error message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The current page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of entries per page. Default value: 20. Maximum value: 100.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The tracking ID of the request.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of records within the authorization scope and filter conditions.
	//
	// example:
	//
	// 1
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListManagedAgentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListManagedAgentsResponseBody) GoString() string {
	return s.String()
}

func (s *ListManagedAgentsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListManagedAgentsResponseBody) GetItems() []*ListManagedAgentsResponseBodyItems {
	return s.Items
}

func (s *ListManagedAgentsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListManagedAgentsResponseBody) GetPage() *int64 {
	return s.Page
}

func (s *ListManagedAgentsResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListManagedAgentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListManagedAgentsResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListManagedAgentsResponseBody) SetCode(v string) *ListManagedAgentsResponseBody {
	s.Code = &v
	return s
}

func (s *ListManagedAgentsResponseBody) SetItems(v []*ListManagedAgentsResponseBodyItems) *ListManagedAgentsResponseBody {
	s.Items = v
	return s
}

func (s *ListManagedAgentsResponseBody) SetMessage(v string) *ListManagedAgentsResponseBody {
	s.Message = &v
	return s
}

func (s *ListManagedAgentsResponseBody) SetPage(v int64) *ListManagedAgentsResponseBody {
	s.Page = &v
	return s
}

func (s *ListManagedAgentsResponseBody) SetPageSize(v int64) *ListManagedAgentsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListManagedAgentsResponseBody) SetRequestId(v string) *ListManagedAgentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListManagedAgentsResponseBody) SetTotal(v int64) *ListManagedAgentsResponseBody {
	s.Total = &v
	return s
}

func (s *ListManagedAgentsResponseBody) Validate() error {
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

type ListManagedAgentsResponseBodyItems struct {
	// The ID of the digital employee, represented as a decimal string.
	//
	// example:
	//
	// 123456
	AgentId *string `json:"agentId,omitempty" xml:"agentId,omitempty"`
	// The authorization mode. Valid values: SPECIFIED_USERS: Specified users. ALL_USERS: All users.
	//
	// example:
	//
	// SPECIFIED_USERS
	AuthMode *string `json:"authMode,omitempty" xml:"authMode,omitempty"`
	// The display name of the digital employee. Maximum length: 100 characters.
	//
	// example:
	//
	// Sales Assistant
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The technical name of the graph. This parameter is empty when no graph is bound.
	//
	// example:
	//
	// sales_graph
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// Indicates whether the digital employee is enabled.
	//
	// example:
	//
	// true
	IsActive *bool `json:"isActive,omitempty" xml:"isActive,omitempty"`
	// The technical name of the digital employee, which is unique within the tenant.
	//
	// example:
	//
	// sales_assistant
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
}

func (s ListManagedAgentsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListManagedAgentsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListManagedAgentsResponseBodyItems) GetAgentId() *string {
	return s.AgentId
}

func (s *ListManagedAgentsResponseBodyItems) GetAuthMode() *string {
	return s.AuthMode
}

func (s *ListManagedAgentsResponseBodyItems) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListManagedAgentsResponseBodyItems) GetGraphName() *string {
	return s.GraphName
}

func (s *ListManagedAgentsResponseBodyItems) GetIsActive() *bool {
	return s.IsActive
}

func (s *ListManagedAgentsResponseBodyItems) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *ListManagedAgentsResponseBodyItems) SetAgentId(v string) *ListManagedAgentsResponseBodyItems {
	s.AgentId = &v
	return s
}

func (s *ListManagedAgentsResponseBodyItems) SetAuthMode(v string) *ListManagedAgentsResponseBodyItems {
	s.AuthMode = &v
	return s
}

func (s *ListManagedAgentsResponseBodyItems) SetDisplayName(v string) *ListManagedAgentsResponseBodyItems {
	s.DisplayName = &v
	return s
}

func (s *ListManagedAgentsResponseBodyItems) SetGraphName(v string) *ListManagedAgentsResponseBodyItems {
	s.GraphName = &v
	return s
}

func (s *ListManagedAgentsResponseBodyItems) SetIsActive(v bool) *ListManagedAgentsResponseBodyItems {
	s.IsActive = &v
	return s
}

func (s *ListManagedAgentsResponseBodyItems) SetOperatingObjectName(v string) *ListManagedAgentsResponseBodyItems {
	s.OperatingObjectName = &v
	return s
}

func (s *ListManagedAgentsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
