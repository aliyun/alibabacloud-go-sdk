// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListScanTasksByTargetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v string) *ListScanTasksByTargetRequest
	GetPageNumber() *string
	SetPageSize(v string) *ListScanTasksByTargetRequest
	GetPageSize() *string
	SetSampleLevel(v string) *ListScanTasksByTargetRequest
	GetSampleLevel() *string
	SetScanType(v string) *ListScanTasksByTargetRequest
	GetScanType() *string
	SetTargetId(v string) *ListScanTasksByTargetRequest
	GetTargetId() *string
	SetTaskStatus(v string) *ListScanTasksByTargetRequest
	GetTaskStatus() *string
}

type ListScanTasksByTargetRequest struct {
	// The page number. Pages start from 1. If the value is less than 1, it is normalized to 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *string `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100. If the value is greater than 100, it is clamped to 100. If the value is less than 1, a 400 error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Filters tasks by detection intensity. If this parameter is not specified, tasks are not filtered by intensity.
	//
	// example:
	//
	// 2
	SampleLevel *string `json:"SampleLevel,omitempty" xml:"SampleLevel,omitempty"`
	// Filters tasks by scan mode. If this parameter is not specified, tasks of all modes are returned.
	//
	// example:
	//
	// attack
	ScanType *string `json:"ScanType,omitempty" xml:"ScanType,omitempty"`
	// The unique identifier of the scan target. Only tasks under this target are queried. If the target does not exist or does not belong to the current tenant, a 400 error is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// target-abc123def4567
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
	// Filters tasks by task status. If this parameter is not specified, tasks of all statuses are returned.
	//
	// example:
	//
	// completed
	TaskStatus *string `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
}

func (s ListScanTasksByTargetRequest) String() string {
	return dara.Prettify(s)
}

func (s ListScanTasksByTargetRequest) GoString() string {
	return s.String()
}

func (s *ListScanTasksByTargetRequest) GetPageNumber() *string {
	return s.PageNumber
}

func (s *ListScanTasksByTargetRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *ListScanTasksByTargetRequest) GetSampleLevel() *string {
	return s.SampleLevel
}

func (s *ListScanTasksByTargetRequest) GetScanType() *string {
	return s.ScanType
}

func (s *ListScanTasksByTargetRequest) GetTargetId() *string {
	return s.TargetId
}

func (s *ListScanTasksByTargetRequest) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *ListScanTasksByTargetRequest) SetPageNumber(v string) *ListScanTasksByTargetRequest {
	s.PageNumber = &v
	return s
}

func (s *ListScanTasksByTargetRequest) SetPageSize(v string) *ListScanTasksByTargetRequest {
	s.PageSize = &v
	return s
}

func (s *ListScanTasksByTargetRequest) SetSampleLevel(v string) *ListScanTasksByTargetRequest {
	s.SampleLevel = &v
	return s
}

func (s *ListScanTasksByTargetRequest) SetScanType(v string) *ListScanTasksByTargetRequest {
	s.ScanType = &v
	return s
}

func (s *ListScanTasksByTargetRequest) SetTargetId(v string) *ListScanTasksByTargetRequest {
	s.TargetId = &v
	return s
}

func (s *ListScanTasksByTargetRequest) SetTaskStatus(v string) *ListScanTasksByTargetRequest {
	s.TaskStatus = &v
	return s
}

func (s *ListScanTasksByTargetRequest) Validate() error {
	return dara.Validate(s)
}
