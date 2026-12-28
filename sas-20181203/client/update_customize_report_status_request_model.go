// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCustomizeReportStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPinnedTime(v int64) *UpdateCustomizeReportStatusRequest
	GetPinnedTime() *int64
	SetReportId(v int64) *UpdateCustomizeReportStatusRequest
	GetReportId() *int64
	SetReportStatus(v int32) *UpdateCustomizeReportStatusRequest
	GetReportStatus() *int32
	SetResourceDirectoryAccountId(v int64) *UpdateCustomizeReportStatusRequest
	GetResourceDirectoryAccountId() *int64
}

type UpdateCustomizeReportStatusRequest struct {
	// The pin time. Unit: milliseconds.
	//
	// example:
	//
	// 1717430400000
	PinnedTime *int64 `json:"PinnedTime,omitempty" xml:"PinnedTime,omitempty"`
	// The report ID.
	//
	// >You can call the [DescribeCustomizeReportList](~~DescribeCustomizeReportList~~) operation to retrieve this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	ReportId *int64 `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// The report status. Valid values:
	//
	//  - **0**: Disabled.
	//
	//  - **1**: Enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	ReportStatus *int32 `json:"ReportStatus,omitempty" xml:"ReportStatus,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s UpdateCustomizeReportStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomizeReportStatusRequest) GoString() string {
	return s.String()
}

func (s *UpdateCustomizeReportStatusRequest) GetPinnedTime() *int64 {
	return s.PinnedTime
}

func (s *UpdateCustomizeReportStatusRequest) GetReportId() *int64 {
	return s.ReportId
}

func (s *UpdateCustomizeReportStatusRequest) GetReportStatus() *int32 {
	return s.ReportStatus
}

func (s *UpdateCustomizeReportStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateCustomizeReportStatusRequest) SetPinnedTime(v int64) *UpdateCustomizeReportStatusRequest {
	s.PinnedTime = &v
	return s
}

func (s *UpdateCustomizeReportStatusRequest) SetReportId(v int64) *UpdateCustomizeReportStatusRequest {
	s.ReportId = &v
	return s
}

func (s *UpdateCustomizeReportStatusRequest) SetReportStatus(v int32) *UpdateCustomizeReportStatusRequest {
	s.ReportStatus = &v
	return s
}

func (s *UpdateCustomizeReportStatusRequest) SetResourceDirectoryAccountId(v int64) *UpdateCustomizeReportStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateCustomizeReportStatusRequest) Validate() error {
	return dara.Validate(s)
}
