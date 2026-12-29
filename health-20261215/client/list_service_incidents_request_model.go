// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListServiceIncidentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListServiceIncidentsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListServiceIncidentsRequest
	GetPageSize() *int32
	SetProductCode(v string) *ListServiceIncidentsRequest
	GetProductCode() *string
	SetRegionCode(v string) *ListServiceIncidentsRequest
	GetRegionCode() *string
	SetStartTime(v string) *ListServiceIncidentsRequest
	GetStartTime() *string
}

type ListServiceIncidentsRequest struct {
	// 页码，从1开始
	//
	// This parameter is required.
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// 每页条数
	//
	// This parameter is required.
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// 产品code过滤，JSON数组字符串，如["mysql","rds"]
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	// 地域code过滤，JSON数组字符串，如["cn-hangzhou"]
	RegionCode *string `json:"RegionCode,omitempty" xml:"RegionCode,omitempty"`
	// 开始时间过滤，毫秒时间戳的JSON数组字符串，如[1757064536000]
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s ListServiceIncidentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListServiceIncidentsRequest) GoString() string {
	return s.String()
}

func (s *ListServiceIncidentsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListServiceIncidentsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListServiceIncidentsRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListServiceIncidentsRequest) GetRegionCode() *string {
	return s.RegionCode
}

func (s *ListServiceIncidentsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListServiceIncidentsRequest) SetPageNumber(v int32) *ListServiceIncidentsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListServiceIncidentsRequest) SetPageSize(v int32) *ListServiceIncidentsRequest {
	s.PageSize = &v
	return s
}

func (s *ListServiceIncidentsRequest) SetProductCode(v string) *ListServiceIncidentsRequest {
	s.ProductCode = &v
	return s
}

func (s *ListServiceIncidentsRequest) SetRegionCode(v string) *ListServiceIncidentsRequest {
	s.RegionCode = &v
	return s
}

func (s *ListServiceIncidentsRequest) SetStartTime(v string) *ListServiceIncidentsRequest {
	s.StartTime = &v
	return s
}

func (s *ListServiceIncidentsRequest) Validate() error {
	return dara.Validate(s)
}
