// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeReportExportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportId(v int64) *DescribeReportExportRequest
	GetExportId() *int64
	SetLang(v string) *DescribeReportExportRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *DescribeReportExportRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeReportExportRequest struct {
	// The ID of the export task. Obtain the ID in the following order:
	//
	// 1. Call [DescribeCustomizeReportList](~~DescribeCustomizeReportList~~) to obtain the ReportId.
	//
	// 2. Pass the ReportId to [ExportCustomizeReport](~~ExportCustomizeReport~~) to obtain the ExportId in the response.
	//
	// 3. Pass the ExportId to this operation to query the export status.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	ExportId *int64 `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// Specifies the language of the request and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the Alibaba Cloud account for member accounts in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeReportExportRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeReportExportRequest) GoString() string {
	return s.String()
}

func (s *DescribeReportExportRequest) GetExportId() *int64 {
	return s.ExportId
}

func (s *DescribeReportExportRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeReportExportRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeReportExportRequest) SetExportId(v int64) *DescribeReportExportRequest {
	s.ExportId = &v
	return s
}

func (s *DescribeReportExportRequest) SetLang(v string) *DescribeReportExportRequest {
	s.Lang = &v
	return s
}

func (s *DescribeReportExportRequest) SetResourceDirectoryAccountId(v int64) *DescribeReportExportRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeReportExportRequest) Validate() error {
	return dara.Validate(s)
}
