// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditLogExportResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDownloadUrl(v string) *DescribeAuditLogExportResponseBody
	GetDownloadUrl() *string
	SetErrorCode(v string) *DescribeAuditLogExportResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *DescribeAuditLogExportResponseBody
	GetErrorMessage() *string
	SetExpireTime(v string) *DescribeAuditLogExportResponseBody
	GetExpireTime() *string
	SetExportId(v string) *DescribeAuditLogExportResponseBody
	GetExportId() *string
	SetExportedRows(v int64) *DescribeAuditLogExportResponseBody
	GetExportedRows() *int64
	SetFileName(v string) *DescribeAuditLogExportResponseBody
	GetFileName() *string
	SetFileSize(v int64) *DescribeAuditLogExportResponseBody
	GetFileSize() *int64
	SetProgress(v int32) *DescribeAuditLogExportResponseBody
	GetProgress() *int32
	SetRequestId(v string) *DescribeAuditLogExportResponseBody
	GetRequestId() *string
	SetStatus(v string) *DescribeAuditLogExportResponseBody
	GetStatus() *string
}

type DescribeAuditLogExportResponseBody struct {
	// The short-lived signed OSS download URL.
	//
	// example:
	//
	// example
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// The error code returned when the task fails.
	//
	// example:
	//
	// example
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when the task fails.
	//
	// example:
	//
	// example
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The expiration time of the exported file.
	//
	// example:
	//
	// 2026-12-01T00:00:00Z
	ExpireTime *string `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The ID of the export task.
	//
	// example:
	//
	// example
	ExportId *string `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// The number of exported records.
	//
	// example:
	//
	// 1
	ExportedRows *int64 `json:"ExportedRows,omitempty" xml:"ExportedRows,omitempty"`
	// The name of the exported file.
	//
	// example:
	//
	// example
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The size of the exported file. Unit: bytes.
	//
	// example:
	//
	// 1
	FileSize *int64 `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	// The progress of the task. Valid values: 0 to 100.
	//
	// example:
	//
	// 1
	Progress *int32 `json:"Progress,omitempty" xml:"Progress,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the task.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeAuditLogExportResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditLogExportResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAuditLogExportResponseBody) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *DescribeAuditLogExportResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DescribeAuditLogExportResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *DescribeAuditLogExportResponseBody) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *DescribeAuditLogExportResponseBody) GetExportId() *string {
	return s.ExportId
}

func (s *DescribeAuditLogExportResponseBody) GetExportedRows() *int64 {
	return s.ExportedRows
}

func (s *DescribeAuditLogExportResponseBody) GetFileName() *string {
	return s.FileName
}

func (s *DescribeAuditLogExportResponseBody) GetFileSize() *int64 {
	return s.FileSize
}

func (s *DescribeAuditLogExportResponseBody) GetProgress() *int32 {
	return s.Progress
}

func (s *DescribeAuditLogExportResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAuditLogExportResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeAuditLogExportResponseBody) SetDownloadUrl(v string) *DescribeAuditLogExportResponseBody {
	s.DownloadUrl = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetErrorCode(v string) *DescribeAuditLogExportResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetErrorMessage(v string) *DescribeAuditLogExportResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetExpireTime(v string) *DescribeAuditLogExportResponseBody {
	s.ExpireTime = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetExportId(v string) *DescribeAuditLogExportResponseBody {
	s.ExportId = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetExportedRows(v int64) *DescribeAuditLogExportResponseBody {
	s.ExportedRows = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetFileName(v string) *DescribeAuditLogExportResponseBody {
	s.FileName = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetFileSize(v int64) *DescribeAuditLogExportResponseBody {
	s.FileSize = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetProgress(v int32) *DescribeAuditLogExportResponseBody {
	s.Progress = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetRequestId(v string) *DescribeAuditLogExportResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) SetStatus(v string) *DescribeAuditLogExportResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeAuditLogExportResponseBody) Validate() error {
	return dara.Validate(s)
}
