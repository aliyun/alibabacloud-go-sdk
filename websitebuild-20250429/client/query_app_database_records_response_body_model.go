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
	Code      *string                                  `json:"Code,omitempty" xml:"Code,omitempty"`
	Data      *QueryAppDatabaseRecordsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	Message   *string                                  `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                  `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                    `json:"Success,omitempty" xml:"Success,omitempty"`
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
	HasMore    *bool                    `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	Items      []map[string]interface{} `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	NextCursor map[string]*string       `json:"NextCursor,omitempty" xml:"NextCursor,omitempty"`
	Page       *int32                   `json:"Page,omitempty" xml:"Page,omitempty"`
	PageSize   *int32                   `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	Total      *int64                   `json:"Total,omitempty" xml:"Total,omitempty"`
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
