// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryIpcQuotaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCapability(v string) *QueryIpcQuotaRequest
	GetCapability() *string
	SetEndTime(v string) *QueryIpcQuotaRequest
	GetEndTime() *string
	SetPageNo(v int32) *QueryIpcQuotaRequest
	GetPageNo() *int32
	SetPageSize(v int32) *QueryIpcQuotaRequest
	GetPageSize() *int32
	SetStartTime(v string) *QueryIpcQuotaRequest
	GetStartTime() *string
}

type QueryIpcQuotaRequest struct {
	// The capability. Default value: understand. Valid values:
	//
	// - understand: Understanding.
	//
	// - understand-reid: Understanding with ReID.
	//
	// - search: Search.
	//
	// example:
	//
	// understand
	Capability *string `json:"Capability,omitempty" xml:"Capability,omitempty"`
	// The end time. The time must be in UTC and follow the yyyy-MM-ddTHH:mm:ssZ format. The interval between the end time and the start time cannot exceed 180 days.
	//
	// example:
	//
	// 2025-05-09T08:52:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 50.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time. The time must be in UTC and follow the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2025-05-08T08:52:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s QueryIpcQuotaRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryIpcQuotaRequest) GoString() string {
	return s.String()
}

func (s *QueryIpcQuotaRequest) GetCapability() *string {
	return s.Capability
}

func (s *QueryIpcQuotaRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *QueryIpcQuotaRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *QueryIpcQuotaRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *QueryIpcQuotaRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *QueryIpcQuotaRequest) SetCapability(v string) *QueryIpcQuotaRequest {
	s.Capability = &v
	return s
}

func (s *QueryIpcQuotaRequest) SetEndTime(v string) *QueryIpcQuotaRequest {
	s.EndTime = &v
	return s
}

func (s *QueryIpcQuotaRequest) SetPageNo(v int32) *QueryIpcQuotaRequest {
	s.PageNo = &v
	return s
}

func (s *QueryIpcQuotaRequest) SetPageSize(v int32) *QueryIpcQuotaRequest {
	s.PageSize = &v
	return s
}

func (s *QueryIpcQuotaRequest) SetStartTime(v string) *QueryIpcQuotaRequest {
	s.StartTime = &v
	return s
}

func (s *QueryIpcQuotaRequest) Validate() error {
	return dara.Validate(s)
}
