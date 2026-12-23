// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentConnectionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListAgentConnectionsResponseBody
	GetCode() *string
	SetItems(v []*ListAgentConnectionsResponseBodyItems) *ListAgentConnectionsResponseBody
	GetItems() []*ListAgentConnectionsResponseBodyItems
	SetMessage(v string) *ListAgentConnectionsResponseBody
	GetMessage() *string
	SetPage(v int64) *ListAgentConnectionsResponseBody
	GetPage() *int64
	SetPageSize(v int64) *ListAgentConnectionsResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *ListAgentConnectionsResponseBody
	GetRequestId() *string
	SetTotal(v int64) *ListAgentConnectionsResponseBody
	GetTotal() *int64
}

type ListAgentConnectionsResponseBody struct {
	// The business status code. A value of 200 indicates success. A backend error code (ERR.	- or InvalidParameter.*) indicates failure.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The list of application connections on the current page.
	Items []*ListAgentConnectionsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The error message. This field is empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	Page *int64 `json:"page,omitempty" xml:"page,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of visible connections that meet the filter conditions.
	//
	// example:
	//
	// 1
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListAgentConnectionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAgentConnectionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAgentConnectionsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListAgentConnectionsResponseBody) GetItems() []*ListAgentConnectionsResponseBodyItems {
	return s.Items
}

func (s *ListAgentConnectionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListAgentConnectionsResponseBody) GetPage() *int64 {
	return s.Page
}

func (s *ListAgentConnectionsResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListAgentConnectionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAgentConnectionsResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListAgentConnectionsResponseBody) SetCode(v string) *ListAgentConnectionsResponseBody {
	s.Code = &v
	return s
}

func (s *ListAgentConnectionsResponseBody) SetItems(v []*ListAgentConnectionsResponseBodyItems) *ListAgentConnectionsResponseBody {
	s.Items = v
	return s
}

func (s *ListAgentConnectionsResponseBody) SetMessage(v string) *ListAgentConnectionsResponseBody {
	s.Message = &v
	return s
}

func (s *ListAgentConnectionsResponseBody) SetPage(v int64) *ListAgentConnectionsResponseBody {
	s.Page = &v
	return s
}

func (s *ListAgentConnectionsResponseBody) SetPageSize(v int64) *ListAgentConnectionsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListAgentConnectionsResponseBody) SetRequestId(v string) *ListAgentConnectionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAgentConnectionsResponseBody) SetTotal(v int64) *ListAgentConnectionsResponseBody {
	s.Total = &v
	return s
}

func (s *ListAgentConnectionsResponseBody) Validate() error {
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

type ListAgentConnectionsResponseBodyItems struct {
	// Indicates whether the current user can select this connection.
	//
	// example:
	//
	// false
	Available *bool `json:"available,omitempty" xml:"available,omitempty"`
	// The connection code of the application snippet.
	//
	// example:
	//
	// quickbi
	ConnectionCode *string `json:"connectionCode,omitempty" xml:"connectionCode,omitempty"`
	// The environment identifier of the connection. If this field has a value, pass it along with the connection code.
	//
	// example:
	//
	// env_101
	ConnectionId *string `json:"connectionId,omitempty" xml:"connectionId,omitempty"`
	// The description of the application connection.
	//
	// example:
	//
	// Query sales data
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name of the application connection.
	//
	// example:
	//
	// Sales Report
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The connection status of the current user. Valid values: ACTIVE: connected. INACTIVE: pending configuration.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The reason why the connection is unavailable and the suggested solution.
	//
	// example:
	//
	// The connection is disabled. Enable it first
	UnavailableReason *string `json:"unavailableReason,omitempty" xml:"unavailableReason,omitempty"`
}

func (s ListAgentConnectionsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListAgentConnectionsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListAgentConnectionsResponseBodyItems) GetAvailable() *bool {
	return s.Available
}

func (s *ListAgentConnectionsResponseBodyItems) GetConnectionCode() *string {
	return s.ConnectionCode
}

func (s *ListAgentConnectionsResponseBodyItems) GetConnectionId() *string {
	return s.ConnectionId
}

func (s *ListAgentConnectionsResponseBodyItems) GetDescription() *string {
	return s.Description
}

func (s *ListAgentConnectionsResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListAgentConnectionsResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListAgentConnectionsResponseBodyItems) GetUnavailableReason() *string {
	return s.UnavailableReason
}

func (s *ListAgentConnectionsResponseBodyItems) SetAvailable(v bool) *ListAgentConnectionsResponseBodyItems {
	s.Available = &v
	return s
}

func (s *ListAgentConnectionsResponseBodyItems) SetConnectionCode(v string) *ListAgentConnectionsResponseBodyItems {
	s.ConnectionCode = &v
	return s
}

func (s *ListAgentConnectionsResponseBodyItems) SetConnectionId(v string) *ListAgentConnectionsResponseBodyItems {
	s.ConnectionId = &v
	return s
}

func (s *ListAgentConnectionsResponseBodyItems) SetDescription(v string) *ListAgentConnectionsResponseBodyItems {
	s.Description = &v
	return s
}

func (s *ListAgentConnectionsResponseBodyItems) SetName(v string) *ListAgentConnectionsResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListAgentConnectionsResponseBodyItems) SetStatus(v string) *ListAgentConnectionsResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListAgentConnectionsResponseBodyItems) SetUnavailableReason(v string) *ListAgentConnectionsResponseBodyItems {
	s.UnavailableReason = &v
	return s
}

func (s *ListAgentConnectionsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
