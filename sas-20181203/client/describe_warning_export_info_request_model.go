// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeWarningExportInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportId(v int64) *DescribeWarningExportInfoRequest
	GetExportId() *int64
	SetResourceDirectoryAccountId(v int64) *DescribeWarningExportInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeWarningExportInfoRequest struct {
	// The ID of the export task.
	//
	// > The **ExportWarning*	- operation is deprecated. Call the [ExportRecord](~~ExportRecord~~) operation, set **ExportType*	- to **exportHcWarning*	- (system baseline risk list) to initiate the export, and use the returned **Id*	- as the value for this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 14356
	ExportId *int64 `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeWarningExportInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeWarningExportInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeWarningExportInfoRequest) GetExportId() *int64 {
	return s.ExportId
}

func (s *DescribeWarningExportInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeWarningExportInfoRequest) SetExportId(v int64) *DescribeWarningExportInfoRequest {
	s.ExportId = &v
	return s
}

func (s *DescribeWarningExportInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeWarningExportInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeWarningExportInfoRequest) Validate() error {
	return dara.Validate(s)
}
