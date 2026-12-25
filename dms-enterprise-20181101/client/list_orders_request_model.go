// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOrdersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *ListOrdersRequest
	GetEndTime() *string
	SetOrderResultType(v string) *ListOrdersRequest
	GetOrderResultType() *string
	SetOrderStatus(v string) *ListOrdersRequest
	GetOrderStatus() *string
	SetPageNumber(v int32) *ListOrdersRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListOrdersRequest
	GetPageSize() *int32
	SetPluginType(v string) *ListOrdersRequest
	GetPluginType() *string
	SetSearchContent(v string) *ListOrdersRequest
	GetSearchContent() *string
	SetSearchDateType(v string) *ListOrdersRequest
	GetSearchDateType() *string
	SetStartTime(v string) *ListOrdersRequest
	GetStartTime() *string
	SetTid(v int64) *ListOrdersRequest
	GetTid() *int64
}

type ListOrdersRequest struct {
	// The end time.
	//
	// example:
	//
	// 2022-04-09 11:00:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The search type. If you do not specify this parameter, the system queries the tickets that you initiated (AS_COMMITTER) by default. Valid values:
	//
	// - **AS_ADMIN**: The ticket dashboard. This value requires the administrator role.
	//
	// - **AS_COMMITTER**: the tickets that you initiated
	//
	// - **AS_HANDLER**: the tickets pending your processing
	//
	// - **AS_OWNER**: the tickets that you have processed
	//
	// - **AS_Related**: the tickets related to you
	//
	// > - Set this parameter to AS_ADMIN.
	//
	// example:
	//
	// AS_COMMITTER
	OrderResultType *string `json:"OrderResultType,omitempty" xml:"OrderResultType,omitempty"`
	// The ticket status. Valid values:
	//
	// - **ALL**: all statuses
	//
	// - **FINISHED**: finished
	//
	// - **RUNNING**: running
	//
	// example:
	//
	// ALL
	OrderStatus *string `json:"OrderStatus,omitempty" xml:"OrderStatus,omitempty"`
	// The starting page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ticket type. For valid values, see [PluginType parameter description](https://help.aliyun.com/document_detail/429109.html).
	//
	// example:
	//
	// DC_COMMON
	PluginType *string `json:"PluginType,omitempty" xml:"PluginType,omitempty"`
	// The search content.
	//
	// example:
	//
	// test
	SearchContent *string `json:"SearchContent,omitempty" xml:"SearchContent,omitempty"`
	// The time search condition. Valid values:
	//
	// - **CREATE_TIME**: the creation time
	//
	// - **MODIFY_TIME**: the modification time
	//
	// example:
	//
	// CREATE_TIME
	SearchDateType *string `json:"SearchDateType,omitempty" xml:"SearchDateType,omitempty"`
	// The start time.
	//
	// example:
	//
	// 2022-04-08 11:00:00
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) or [ListUserTenants](https://help.aliyun.com/document_detail/198074.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 3***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s ListOrdersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOrdersRequest) GoString() string {
	return s.String()
}

func (s *ListOrdersRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListOrdersRequest) GetOrderResultType() *string {
	return s.OrderResultType
}

func (s *ListOrdersRequest) GetOrderStatus() *string {
	return s.OrderStatus
}

func (s *ListOrdersRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListOrdersRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListOrdersRequest) GetPluginType() *string {
	return s.PluginType
}

func (s *ListOrdersRequest) GetSearchContent() *string {
	return s.SearchContent
}

func (s *ListOrdersRequest) GetSearchDateType() *string {
	return s.SearchDateType
}

func (s *ListOrdersRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListOrdersRequest) GetTid() *int64 {
	return s.Tid
}

func (s *ListOrdersRequest) SetEndTime(v string) *ListOrdersRequest {
	s.EndTime = &v
	return s
}

func (s *ListOrdersRequest) SetOrderResultType(v string) *ListOrdersRequest {
	s.OrderResultType = &v
	return s
}

func (s *ListOrdersRequest) SetOrderStatus(v string) *ListOrdersRequest {
	s.OrderStatus = &v
	return s
}

func (s *ListOrdersRequest) SetPageNumber(v int32) *ListOrdersRequest {
	s.PageNumber = &v
	return s
}

func (s *ListOrdersRequest) SetPageSize(v int32) *ListOrdersRequest {
	s.PageSize = &v
	return s
}

func (s *ListOrdersRequest) SetPluginType(v string) *ListOrdersRequest {
	s.PluginType = &v
	return s
}

func (s *ListOrdersRequest) SetSearchContent(v string) *ListOrdersRequest {
	s.SearchContent = &v
	return s
}

func (s *ListOrdersRequest) SetSearchDateType(v string) *ListOrdersRequest {
	s.SearchDateType = &v
	return s
}

func (s *ListOrdersRequest) SetStartTime(v string) *ListOrdersRequest {
	s.StartTime = &v
	return s
}

func (s *ListOrdersRequest) SetTid(v int64) *ListOrdersRequest {
	s.Tid = &v
	return s
}

func (s *ListOrdersRequest) Validate() error {
	return dara.Validate(s)
}
