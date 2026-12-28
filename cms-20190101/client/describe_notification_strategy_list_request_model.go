// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNotificationStrategyListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *DescribeNotificationStrategyListRequest
	GetName() *string
	SetPage(v int32) *DescribeNotificationStrategyListRequest
	GetPage() *int32
	SetPageSize(v int32) *DescribeNotificationStrategyListRequest
	GetPageSize() *int32
	SetRegionId(v string) *DescribeNotificationStrategyListRequest
	GetRegionId() *string
	SetUuid(v string) *DescribeNotificationStrategyListRequest
	GetUuid() *string
}

type DescribeNotificationStrategyListRequest struct {
	// The Policy Name of the notification policy to query.
	//
	// example:
	//
	// Production environment alert notification
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The page number to query.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The maximum number of notification policies to return per page.
	//
	// example:
	//
	// 10
	PageSize *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The UUID of the notification policy to query.
	//
	// example:
	//
	// b1234c567d8941e2845f6a789bcdefab
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DescribeNotificationStrategyListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeNotificationStrategyListRequest) GoString() string {
	return s.String()
}

func (s *DescribeNotificationStrategyListRequest) GetName() *string {
	return s.Name
}

func (s *DescribeNotificationStrategyListRequest) GetPage() *int32 {
	return s.Page
}

func (s *DescribeNotificationStrategyListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeNotificationStrategyListRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeNotificationStrategyListRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeNotificationStrategyListRequest) SetName(v string) *DescribeNotificationStrategyListRequest {
	s.Name = &v
	return s
}

func (s *DescribeNotificationStrategyListRequest) SetPage(v int32) *DescribeNotificationStrategyListRequest {
	s.Page = &v
	return s
}

func (s *DescribeNotificationStrategyListRequest) SetPageSize(v int32) *DescribeNotificationStrategyListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeNotificationStrategyListRequest) SetRegionId(v string) *DescribeNotificationStrategyListRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeNotificationStrategyListRequest) SetUuid(v string) *DescribeNotificationStrategyListRequest {
	s.Uuid = &v
	return s
}

func (s *DescribeNotificationStrategyListRequest) Validate() error {
	return dara.Validate(s)
}
