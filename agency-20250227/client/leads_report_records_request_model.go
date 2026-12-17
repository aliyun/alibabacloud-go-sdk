// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsReportRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLeadsId(v int64) *LeadsReportRecordsRequest
	GetLeadsId() *int64
	SetPageNo(v int32) *LeadsReportRecordsRequest
	GetPageNo() *int32
	SetPageSize(v int32) *LeadsReportRecordsRequest
	GetPageSize() *int32
}

type LeadsReportRecordsRequest struct {
	// The primary key ID of the lead. This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12321
	LeadsId *int64 `json:"LeadsId,omitempty" xml:"LeadsId,omitempty"`
	// The page number. Pages start from 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page. Default value: 20.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s LeadsReportRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s LeadsReportRecordsRequest) GoString() string {
	return s.String()
}

func (s *LeadsReportRecordsRequest) GetLeadsId() *int64 {
	return s.LeadsId
}

func (s *LeadsReportRecordsRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *LeadsReportRecordsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *LeadsReportRecordsRequest) SetLeadsId(v int64) *LeadsReportRecordsRequest {
	s.LeadsId = &v
	return s
}

func (s *LeadsReportRecordsRequest) SetPageNo(v int32) *LeadsReportRecordsRequest {
	s.PageNo = &v
	return s
}

func (s *LeadsReportRecordsRequest) SetPageSize(v int32) *LeadsReportRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *LeadsReportRecordsRequest) Validate() error {
	return dara.Validate(s)
}
