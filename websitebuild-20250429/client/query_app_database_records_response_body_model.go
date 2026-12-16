// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAppDatabaseRecordsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *QueryAppDatabaseRecordsResponseBody
	GetCode() *string
	SetData(v *QueryAppDatabaseRecordsResponseBodyData) *QueryAppDatabaseRecordsResponseBody
	GetData() *QueryAppDatabaseRecordsResponseBodyData
	SetMessage(v string) *QueryAppDatabaseRecordsResponseBody
	GetMessage() *string
	SetRequestId(v string) *QueryAppDatabaseRecordsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *QueryAppDatabaseRecordsResponseBody
	GetSuccess() *bool
}

type QueryAppDatabaseRecordsResponseBody struct {
	// The error code returned when the request fails.
	//
	// example:
	//
	// SITE_ACCESS_DENIED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The paging query results of site content records.
	Data *QueryAppDatabaseRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// You are not authorized to access the target site
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 2BF206B1-8ACB-48D1-9578-3BEF56881FC9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. For batch operations, also check the processing result of each record.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s QueryAppDatabaseRecordsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryAppDatabaseRecordsResponseBody) GoString() string {
	return s.String()
}

func (s *QueryAppDatabaseRecordsResponseBody) GetCode() *string {
	return s.Code
}

func (s *QueryAppDatabaseRecordsResponseBody) GetData() *QueryAppDatabaseRecordsResponseBodyData {
	return s.Data
}

func (s *QueryAppDatabaseRecordsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *QueryAppDatabaseRecordsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryAppDatabaseRecordsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *QueryAppDatabaseRecordsResponseBody) SetCode(v string) *QueryAppDatabaseRecordsResponseBody {
	s.Code = &v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBody) SetData(v *QueryAppDatabaseRecordsResponseBodyData) *QueryAppDatabaseRecordsResponseBody {
	s.Data = v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBody) SetMessage(v string) *QueryAppDatabaseRecordsResponseBody {
	s.Message = &v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBody) SetRequestId(v string) *QueryAppDatabaseRecordsResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBody) SetSuccess(v bool) *QueryAppDatabaseRecordsResponseBody {
	s.Success = &v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryAppDatabaseRecordsResponseBodyData struct {
	// Indicates whether a next page exists.
	//
	// example:
	//
	// true
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// The list of records on the current page. An empty list is returned if no records match the conditions.
	Items []map[string]interface{} `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The cursor returned when a next page exists. It includes UpdatedAt and Id. Pass the entire object to the Cursor parameter in the next request.
	//
	// example:
	//
	// {"UpdatedAt":"2026-12-15T08:30:20.123456Z","Id":"c45ac3e8-e885-4b8f-91c9-b5b9a3103c21"}
	NextCursor map[string]*string `json:"NextCursor,omitempty" xml:"NextCursor,omitempty"`
	// The current page number. This parameter is returned only for offset pagination.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The number of records per page used in the current query.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of records that match the conditions. This parameter may not be returned if the total count is not requested.
	//
	// example:
	//
	// 45
	Total *int64 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s QueryAppDatabaseRecordsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s QueryAppDatabaseRecordsResponseBodyData) GoString() string {
	return s.String()
}

func (s *QueryAppDatabaseRecordsResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *QueryAppDatabaseRecordsResponseBodyData) GetItems() []map[string]interface{} {
	return s.Items
}

func (s *QueryAppDatabaseRecordsResponseBodyData) GetNextCursor() map[string]*string {
	return s.NextCursor
}

func (s *QueryAppDatabaseRecordsResponseBodyData) GetPage() *int32 {
	return s.Page
}

func (s *QueryAppDatabaseRecordsResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryAppDatabaseRecordsResponseBodyData) GetTotal() *int64 {
	return s.Total
}

func (s *QueryAppDatabaseRecordsResponseBodyData) SetHasMore(v bool) *QueryAppDatabaseRecordsResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBodyData) SetItems(v []map[string]interface{}) *QueryAppDatabaseRecordsResponseBodyData {
	s.Items = v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBodyData) SetNextCursor(v map[string]*string) *QueryAppDatabaseRecordsResponseBodyData {
	s.NextCursor = v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBodyData) SetPage(v int32) *QueryAppDatabaseRecordsResponseBodyData {
	s.Page = &v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBodyData) SetPageSize(v int32) *QueryAppDatabaseRecordsResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBodyData) SetTotal(v int64) *QueryAppDatabaseRecordsResponseBodyData {
	s.Total = &v
	return s
}

func (s *QueryAppDatabaseRecordsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
