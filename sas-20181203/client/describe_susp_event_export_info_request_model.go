// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSuspEventExportInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportId(v int32) *DescribeSuspEventExportInfoRequest
	GetExportId() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeSuspEventExportInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeSuspEventExportInfoRequest struct {
	// The ID of the export task.
	//
	// > You can call the [ExportSuspEvents](~~ExportSuspEvents~~) operation to export data and obtain this parameter.
	//
	// This parameter is required. If it is not provided, the API returns an HTTP 400 error.
	//
	// example:
	//
	// 123
	ExportId                   *int32 `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeSuspEventExportInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSuspEventExportInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeSuspEventExportInfoRequest) GetExportId() *int32 {
	return s.ExportId
}

func (s *DescribeSuspEventExportInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSuspEventExportInfoRequest) SetExportId(v int32) *DescribeSuspEventExportInfoRequest {
	s.ExportId = &v
	return s
}

func (s *DescribeSuspEventExportInfoRequest) SetResourceDirectoryAccountId(v int64) *DescribeSuspEventExportInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSuspEventExportInfoRequest) Validate() error {
	return dara.Validate(s)
}
