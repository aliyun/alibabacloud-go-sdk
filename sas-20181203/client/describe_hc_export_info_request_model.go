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
	// > To obtain the task ID (**Id**), call the [ExportWarning](https://help.aliyun.com/document_detail/425092.html) operation.
	//
	// This parameter is required. If you do not specify this parameter, the API returns HTTP 400 and the error code -101.
	//
	// example:
	//
	// 443285
	ExportId                   *int64 `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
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
