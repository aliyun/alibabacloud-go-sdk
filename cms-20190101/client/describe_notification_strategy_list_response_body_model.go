// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNotificationStrategyListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDataList(v []*NotificationStrategy) *DescribeNotificationStrategyListResponseBody
	GetDataList() []*NotificationStrategy
	SetPage(v int32) *DescribeNotificationStrategyListResponseBody
	GetPage() *int32
	SetPageSize(v int32) *DescribeNotificationStrategyListResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeNotificationStrategyListResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeNotificationStrategyListResponseBody
	GetTotalCount() *int32
}

type DescribeNotificationStrategyListResponseBody struct {
	// The list of notification policies returned for the current query.
	DataList []*NotificationStrategy `json:"DataList,omitempty" xml:"DataList,omitempty" type:"Repeated"`
	// The page number of the returned results.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The maximum number of records returned for the current request.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 12B3CD4E-5F67-4AB8-B9C0-1D2EF3456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries that meet the query conditions. This parameter is optional and is not returned by default.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeNotificationStrategyListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeNotificationStrategyListResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeNotificationStrategyListResponseBody) GetDataList() []*NotificationStrategy {
	return s.DataList
}

func (s *DescribeNotificationStrategyListResponseBody) GetPage() *int32 {
	return s.Page
}

func (s *DescribeNotificationStrategyListResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeNotificationStrategyListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeNotificationStrategyListResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeNotificationStrategyListResponseBody) SetDataList(v []*NotificationStrategy) *DescribeNotificationStrategyListResponseBody {
	s.DataList = v
	return s
}

func (s *DescribeNotificationStrategyListResponseBody) SetPage(v int32) *DescribeNotificationStrategyListResponseBody {
	s.Page = &v
	return s
}

func (s *DescribeNotificationStrategyListResponseBody) SetPageSize(v int32) *DescribeNotificationStrategyListResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeNotificationStrategyListResponseBody) SetRequestId(v string) *DescribeNotificationStrategyListResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeNotificationStrategyListResponseBody) SetTotalCount(v int32) *DescribeNotificationStrategyListResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeNotificationStrategyListResponseBody) Validate() error {
	if s.DataList != nil {
		for _, item := range s.DataList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
