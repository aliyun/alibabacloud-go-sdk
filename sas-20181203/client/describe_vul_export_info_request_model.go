// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulExportInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportId(v int64) *DescribeVulExportInfoRequest
	GetExportId() *int64
	SetResourceDirectoryAccountId(v int64) *DescribeVulExportInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeVulExportInfoRequest struct {
	// The ID of the vulnerability export task.
	//
	// This parameter is required.
	//
	// example:
	//
	// 14356
	ExportId *int64 `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeVulExportInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulExportInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeVulExportInfoRequest) GetExportId() *int64 {
	return s.ExportId
}

func (s *DescribeVulExportInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeVulExportInfoRequest) SetExportId(v int64) *DescribeVulExportInfoRequest {
	s.ExportId = &v
	return s
}

func (s *DescribeVulExportInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeVulExportInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeVulExportInfoRequest) Validate() error {
	return dara.Validate(s)
}
