// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeHcExportInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportId(v int64) *DescribeHcExportInfoRequest
	GetExportId() *int64
	SetResourceDirectoryAccountId(v int64) *DescribeHcExportInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeHcExportInfoRequest struct {
	// The ID of the export task.
	//
	// > The **ExportWarning*	- operation is deprecated. Call the [ExportRecord](~~ExportRecord~~) operation, set **ExportType*	- to **exportHcWarning*	- (system baseline risk list) to initiate the export, and use the returned **Id*	- as the value for this parameter.
	//
	// This parameter is required. If it is not provided, the API returns HTTP 400 with the error code -101.
	//
	// example:
	//
	// 443285
	ExportId *int64 `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// The ID of the member accounts of the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeHcExportInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeHcExportInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeHcExportInfoRequest) GetExportId() *int64 {
	return s.ExportId
}

func (s *DescribeHcExportInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeHcExportInfoRequest) SetExportId(v int64) *DescribeHcExportInfoRequest {
	s.ExportId = &v
	return s
}

func (s *DescribeHcExportInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeHcExportInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeHcExportInfoRequest) Validate() error {
	return dara.Validate(s)
}
