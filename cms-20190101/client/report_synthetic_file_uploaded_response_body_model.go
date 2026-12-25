// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReportSyntheticFileUploadedResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFileReportResult(v bool) *ReportSyntheticFileUploadedResponseBody
	GetFileReportResult() *bool
	SetRequestId(v string) *ReportSyntheticFileUploadedResponseBody
	GetRequestId() *string
}

type ReportSyntheticFileUploadedResponseBody struct {
	// The report result of the site monitoring CA certificate file. A value of `true` indicates that the uploaded file passed the check and was transferred and registered. A value of `false` indicates that the file check, transfer, or registration failed.
	FileReportResult *bool `json:"FileReportResult,omitempty" xml:"FileReportResult,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 5C772A91-3F6E-4D2B-8AE7-49C196027F33
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ReportSyntheticFileUploadedResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ReportSyntheticFileUploadedResponseBody) GoString() string {
	return s.String()
}

func (s *ReportSyntheticFileUploadedResponseBody) GetFileReportResult() *bool {
	return s.FileReportResult
}

func (s *ReportSyntheticFileUploadedResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ReportSyntheticFileUploadedResponseBody) SetFileReportResult(v bool) *ReportSyntheticFileUploadedResponseBody {
	s.FileReportResult = &v
	return s
}

func (s *ReportSyntheticFileUploadedResponseBody) SetRequestId(v string) *ReportSyntheticFileUploadedResponseBody {
	s.RequestId = &v
	return s
}

func (s *ReportSyntheticFileUploadedResponseBody) Validate() error {
	return dara.Validate(s)
}
