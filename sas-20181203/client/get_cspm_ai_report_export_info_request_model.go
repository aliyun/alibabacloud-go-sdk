// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCspmAiReportExportInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExportId(v string) *GetCspmAiReportExportInfoRequest
	GetExportId() *string
}

type GetCspmAiReportExportInfoRequest struct {
	// The ID of the export task. Obtain the value from the ExportId parameter returned by the ExportCspmAiReport operation. The value is a 32-character hexadecimal string. This parameter is required. If the value is empty, does not exist, or does not belong to the current account, the InvalidParam error is returned.
	//
	// example:
	//
	// a3f5c9d2e7b1486092d4f6a8c0e2b4d6
	ExportId *string `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
}

func (s GetCspmAiReportExportInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCspmAiReportExportInfoRequest) GoString() string {
	return s.String()
}

func (s *GetCspmAiReportExportInfoRequest) GetExportId() *string {
	return s.ExportId
}

func (s *GetCspmAiReportExportInfoRequest) SetExportId(v string) *GetCspmAiReportExportInfoRequest {
	s.ExportId = &v
	return s
}

func (s *GetCspmAiReportExportInfoRequest) Validate() error {
	return dara.Validate(s)
}
