// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomizeReportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetReportId(v int64) *DeleteCustomizeReportRequest
	GetReportId() *int64
	SetResourceDirectoryAccountId(v int64) *DeleteCustomizeReportRequest
	GetResourceDirectoryAccountId() *int64
}

type DeleteCustomizeReportRequest struct {
	// The report ID.
	//
	// > Call the [DescribeCustomizeReportList](~~DescribeCustomizeReportList~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	ReportId *int64 `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DeleteCustomizeReportRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomizeReportRequest) GoString() string {
	return s.String()
}

func (s *DeleteCustomizeReportRequest) GetReportId() *int64 {
	return s.ReportId
}

func (s *DeleteCustomizeReportRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteCustomizeReportRequest) SetReportId(v int64) *DeleteCustomizeReportRequest {
	s.ReportId = &v
	return s
}

func (s *DeleteCustomizeReportRequest) SetResourceDirectoryAccountId(v int64) *DeleteCustomizeReportRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteCustomizeReportRequest) Validate() error {
	return dara.Validate(s)
}
