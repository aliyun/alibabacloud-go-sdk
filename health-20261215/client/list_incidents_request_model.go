// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListIncidentsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListIncidentsRequest
	GetPageSize() *int32
	SetProductCode(v string) *ListIncidentsRequest
	GetProductCode() *string
	SetRegionCode(v string) *ListIncidentsRequest
	GetRegionCode() *string
	SetStartTime(v string) *ListIncidentsRequest
	GetStartTime() *string
	SetStatus(v string) *ListIncidentsRequest
	GetStatus() *string
}

type ListIncidentsRequest struct {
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
	// 状态过滤，JSON数组字符串，1处理中，2已完成，如[1,2]
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListIncidentsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsRequest) GoString() string {
	return s.String()
}

func (s *ListIncidentsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListIncidentsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListIncidentsRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListIncidentsRequest) GetRegionCode() *string {
	return s.RegionCode
}

func (s *ListIncidentsRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListIncidentsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListIncidentsRequest) SetPageNumber(v int32) *ListIncidentsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListIncidentsRequest) SetPageSize(v int32) *ListIncidentsRequest {
	s.PageSize = &v
	return s
}

func (s *ListIncidentsRequest) SetProductCode(v string) *ListIncidentsRequest {
	s.ProductCode = &v
	return s
}

func (s *ListIncidentsRequest) SetRegionCode(v string) *ListIncidentsRequest {
	s.RegionCode = &v
	return s
}

func (s *ListIncidentsRequest) SetStartTime(v string) *ListIncidentsRequest {
	s.StartTime = &v
	return s
}

func (s *ListIncidentsRequest) SetStatus(v string) *ListIncidentsRequest {
	s.Status = &v
	return s
}

func (s *ListIncidentsRequest) Validate() error {
	return dara.Validate(s)
}
