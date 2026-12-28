// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRLSamplesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *ListRLSamplesRequest
	GetEndTime() *string
	SetPageNumber(v int32) *ListRLSamplesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListRLSamplesRequest
	GetPageSize() *int32
	SetStartTime(v string) *ListRLSamplesRequest
	GetStartTime() *string
	SetTrajectoryKind(v string) *ListRLSamplesRequest
	GetTrajectoryKind() *string
}

type ListRLSamplesRequest struct {
	// The end time of the query window in UTC RFC 3339 format. Default value: now.
	//
	// example:
	//
	// 2026-08-07T00:00:00Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The page number. Pages start from 1. This parameter must be specified together with PageSize. If neither is specified, the default values PageNumber=1 and PageSize=10 are used.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Maximum value: 1000. This parameter must be specified together with PageNumber. If neither is specified, the default value 10 is used.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The start time of the query window in UTC RFC 3339 format. Default value: EndTime-7d.
	//
	// example:
	//
	// 2026-08-04T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// 取值区分大小写。train 选择训练采样轨迹，eval 选择评估轨迹。省略或留空时返回两类轨迹。
	//
	// example:
	//
	// train
	TrajectoryKind *string `json:"TrajectoryKind,omitempty" xml:"TrajectoryKind,omitempty"`
}

func (s ListRLSamplesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRLSamplesRequest) GoString() string {
	return s.String()
}

func (s *ListRLSamplesRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListRLSamplesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListRLSamplesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListRLSamplesRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListRLSamplesRequest) GetTrajectoryKind() *string {
	return s.TrajectoryKind
}

func (s *ListRLSamplesRequest) SetEndTime(v string) *ListRLSamplesRequest {
	s.EndTime = &v
	return s
}

func (s *ListRLSamplesRequest) SetPageNumber(v int32) *ListRLSamplesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListRLSamplesRequest) SetPageSize(v int32) *ListRLSamplesRequest {
	s.PageSize = &v
	return s
}

func (s *ListRLSamplesRequest) SetStartTime(v string) *ListRLSamplesRequest {
	s.StartTime = &v
	return s
}

func (s *ListRLSamplesRequest) SetTrajectoryKind(v string) *ListRLSamplesRequest {
	s.TrajectoryKind = &v
	return s
}

func (s *ListRLSamplesRequest) Validate() error {
	return dara.Validate(s)
}
