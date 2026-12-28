// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackUpExportInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeBackUpExportInfoRequest
	GetCurrentPage() *int32
	SetExportType(v string) *DescribeBackUpExportInfoRequest
	GetExportType() *string
	SetLang(v string) *DescribeBackUpExportInfoRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeBackUpExportInfoRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeBackUpExportInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeBackUpExportInfoRequest struct {
	// The page number of the current page for paging queries. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The type of archived data to export. Valid values:
	//
	// - **suspiciousExport**: Security alerts.
	//
	// This parameter is required.
	//
	// example:
	//
	// suspiciousExport
	ExportType *string `json:"ExportType,omitempty" xml:"ExportType,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return on each page for paging queries. Default value: 1.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member account (Alibaba Cloud account) in the resource directory.
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeBackUpExportInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackUpExportInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeBackUpExportInfoRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeBackUpExportInfoRequest) GetExportType() *string {
	return s.ExportType
}

func (s *DescribeBackUpExportInfoRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeBackUpExportInfoRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeBackUpExportInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeBackUpExportInfoRequest) SetCurrentPage(v int32) *DescribeBackUpExportInfoRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeBackUpExportInfoRequest) SetExportType(v string) *DescribeBackUpExportInfoRequest {
	s.ExportType = &v
	return s
}

func (s *DescribeBackUpExportInfoRequest) SetLang(v string) *DescribeBackUpExportInfoRequest {
	s.Lang = &v
	return s
}

func (s *DescribeBackUpExportInfoRequest) SetPageSize(v int32) *DescribeBackUpExportInfoRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeBackUpExportInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeBackUpExportInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeBackUpExportInfoRequest) Validate() error {
	return dara.Validate(s)
}
