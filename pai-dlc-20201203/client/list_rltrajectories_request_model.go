// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRLTrajectoriesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEndTime(v string) *ListRLTrajectoriesRequest
	GetEndTime() *string
	SetPageNumber(v int32) *ListRLTrajectoriesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListRLTrajectoriesRequest
	GetPageSize() *int32
	SetPromptUid(v string) *ListRLTrajectoriesRequest
	GetPromptUid() *string
	SetStartTime(v string) *ListRLTrajectoriesRequest
	GetStartTime() *string
}

type ListRLTrajectoriesRequest struct {
	// The end time of the query window in UTC RFC3339 format. Default value: the current time.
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
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sample UID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3afcfbdf-3956-4ab2-b9cb-f9c204b8fc9c
	PromptUid *string `json:"PromptUid,omitempty" xml:"PromptUid,omitempty"`
	// The start time of the query window in UTC RFC3339 format. Default value: EndTime minus 7 days.
	//
	// example:
	//
	// 2026-08-04T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s ListRLTrajectoriesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListRLTrajectoriesRequest) GoString() string {
	return s.String()
}

func (s *ListRLTrajectoriesRequest) GetEndTime() *string {
	return s.EndTime
}

func (s *ListRLTrajectoriesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListRLTrajectoriesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListRLTrajectoriesRequest) GetPromptUid() *string {
	return s.PromptUid
}

func (s *ListRLTrajectoriesRequest) GetStartTime() *string {
	return s.StartTime
}

func (s *ListRLTrajectoriesRequest) SetEndTime(v string) *ListRLTrajectoriesRequest {
	s.EndTime = &v
	return s
}

func (s *ListRLTrajectoriesRequest) SetPageNumber(v int32) *ListRLTrajectoriesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListRLTrajectoriesRequest) SetPageSize(v int32) *ListRLTrajectoriesRequest {
	s.PageSize = &v
	return s
}

func (s *ListRLTrajectoriesRequest) SetPromptUid(v string) *ListRLTrajectoriesRequest {
	s.PromptUid = &v
	return s
}

func (s *ListRLTrajectoriesRequest) SetStartTime(v string) *ListRLTrajectoriesRequest {
	s.StartTime = &v
	return s
}

func (s *ListRLTrajectoriesRequest) Validate() error {
	return dara.Validate(s)
}
