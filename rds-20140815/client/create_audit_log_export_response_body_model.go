// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAuditLogExportResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetExportId(v string) *CreateAuditLogExportResponseBody
	GetExportId() *string
	SetRequestId(v string) *CreateAuditLogExportResponseBody
	GetRequestId() *string
	SetStatus(v string) *CreateAuditLogExportResponseBody
	GetStatus() *string
}

type CreateAuditLogExportResponseBody struct {
	// The ID of the export task.
	//
	// example:
	//
	// example
	ExportId *string `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the task. After creation, the status is typically PENDING.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s CreateAuditLogExportResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditLogExportResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAuditLogExportResponseBody) GetExportId() *string {
	return s.ExportId
}

func (s *CreateAuditLogExportResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAuditLogExportResponseBody) GetStatus() *string {
	return s.Status
}

func (s *CreateAuditLogExportResponseBody) SetExportId(v string) *CreateAuditLogExportResponseBody {
	s.ExportId = &v
	return s
}

func (s *CreateAuditLogExportResponseBody) SetRequestId(v string) *CreateAuditLogExportResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAuditLogExportResponseBody) SetStatus(v string) *CreateAuditLogExportResponseBody {
	s.Status = &v
	return s
}

func (s *CreateAuditLogExportResponseBody) Validate() error {
	return dara.Validate(s)
}
