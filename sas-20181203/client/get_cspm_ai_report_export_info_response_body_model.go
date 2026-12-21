// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCspmAiReportExportInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDownloadUrl(v string) *GetCspmAiReportExportInfoResponseBody
	GetDownloadUrl() *string
	SetExportDate(v string) *GetCspmAiReportExportInfoResponseBody
	GetExportDate() *string
	SetExportId(v string) *GetCspmAiReportExportInfoResponseBody
	GetExportId() *string
	SetExportStatus(v string) *GetCspmAiReportExportInfoResponseBody
	GetExportStatus() *string
	SetFileName(v string) *GetCspmAiReportExportInfoResponseBody
	GetFileName() *string
	SetMessage(v string) *GetCspmAiReportExportInfoResponseBody
	GetMessage() *string
	SetReportId(v string) *GetCspmAiReportExportInfoResponseBody
	GetReportId() *string
	SetRequestId(v string) *GetCspmAiReportExportInfoResponseBody
	GetRequestId() *string
	SetUrlExpiredTime(v int64) *GetCspmAiReportExportInfoResponseBody
	GetUrlExpiredTime() *int64
}

type GetCspmAiReportExportInfoResponseBody struct {
	// The signed OSS download URL of the report PDF file. This is the value saved in the export record and points to the cspm-ai-report/{aliUid}/{reportId}.pdf object. This parameter is available when ExportStatus is set to SUCCESS. If the export fails, an empty string is returned. This operation does not regenerate the URL. If the URL expires, you must call ExportCspmAiReport again.
	//
	// example:
	//
	// https://example-bucket.oss-cn-hangzhou.aliyuncs.com/cspm-ai-report/1234567890/e25d171bf21a487b819a96d607641e36.pdf?Expires=1779182000&OSSAccessKeyId=****&Signature=****
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// A reserved field. The server does not return this field in the current version. The value is always empty.
	//
	// example:
	//
	// 2026-05-19
	ExportDate *string `json:"ExportDate,omitempty" xml:"ExportDate,omitempty"`
	// The ID of the export task. The value is a 32-character hexadecimal string and echoes the ExportId in the request.
	//
	// example:
	//
	// a3f5c9d2e7b1486092d4f6a8c0e2b4d6
	ExportId *string `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// The export status. Valid values:
	//
	// - **PENDING**: Pending. This is a reserved value and is not returned in the current version.
	//
	// - **PROCESSING**: Processing. This is a reserved value and is not returned in the current version.
	//
	// - **SUCCESS**: The export succeeded and the report is available for download.
	//
	// - **FAILED**: The export failed.
	//
	// The current export process is synchronous. Only SUCCESS or FAILED is returned.
	//
	// example:
	//
	// SUCCESS
	ExportStatus *string `json:"ExportStatus,omitempty" xml:"ExportStatus,omitempty"`
	// The name of the exported file. This is a reserved field. The server does not return this field in the current version. The value is always empty. The actual name of the OSS object is {reportId}.pdf, which is not returned in this field.
	//
	// example:
	//
	// e25d171bf21a487b819a96d607641e36.pdf
	FileName *string `json:"FileName,omitempty" xml:"FileName,omitempty"`
	// The prompt message. This is a reserved field. The server does not return this field in the current version. The value is always empty. If a call fails, the error message is located in the top-level Message parameter of the response, not in this field.
	//
	// example:
	//
	// demo-message
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the associated report. The value is a 32-character hexadecimal string and is the same as the ReportId parameter returned by the SubmitCspmAiReport operation or included in the ListCspmAiReportHistory response.
	//
	// example:
	//
	// e25d171bf21a487b819a96d607641e36
	ReportId *string `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
	// **The request ID.**
	//
	// example:
	//
	// CB03A801-7A37-5686-8DC2-0B2A5E8B0011
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The expiration time of the download URL. The value is a UNIX timestamp in milliseconds. This corresponds to the url_expire_time field in the export record, which is calculated by adding the validity period in seconds multiplied by 1,000 to the time when the signature is generated. For example, the validity period can be configured as 3,600 seconds. If the URL expires, you must call ExportCspmAiReport again to refresh the download URL.
	//
	// example:
	//
	// 1779182000000
	UrlExpiredTime *int64 `json:"UrlExpiredTime,omitempty" xml:"UrlExpiredTime,omitempty"`
}

func (s GetCspmAiReportExportInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetCspmAiReportExportInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetCspmAiReportExportInfoResponseBody) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *GetCspmAiReportExportInfoResponseBody) GetExportDate() *string {
	return s.ExportDate
}

func (s *GetCspmAiReportExportInfoResponseBody) GetExportId() *string {
	return s.ExportId
}

func (s *GetCspmAiReportExportInfoResponseBody) GetExportStatus() *string {
	return s.ExportStatus
}

func (s *GetCspmAiReportExportInfoResponseBody) GetFileName() *string {
	return s.FileName
}

func (s *GetCspmAiReportExportInfoResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetCspmAiReportExportInfoResponseBody) GetReportId() *string {
	return s.ReportId
}

func (s *GetCspmAiReportExportInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetCspmAiReportExportInfoResponseBody) GetUrlExpiredTime() *int64 {
	return s.UrlExpiredTime
}

func (s *GetCspmAiReportExportInfoResponseBody) SetDownloadUrl(v string) *GetCspmAiReportExportInfoResponseBody {
	s.DownloadUrl = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponseBody) SetExportDate(v string) *GetCspmAiReportExportInfoResponseBody {
	s.ExportDate = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponseBody) SetExportId(v string) *GetCspmAiReportExportInfoResponseBody {
	s.ExportId = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponseBody) SetExportStatus(v string) *GetCspmAiReportExportInfoResponseBody {
	s.ExportStatus = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponseBody) SetFileName(v string) *GetCspmAiReportExportInfoResponseBody {
	s.FileName = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponseBody) SetMessage(v string) *GetCspmAiReportExportInfoResponseBody {
	s.Message = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponseBody) SetReportId(v string) *GetCspmAiReportExportInfoResponseBody {
	s.ReportId = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponseBody) SetRequestId(v string) *GetCspmAiReportExportInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponseBody) SetUrlExpiredTime(v int64) *GetCspmAiReportExportInfoResponseBody {
	s.UrlExpiredTime = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponseBody) Validate() error {
	return dara.Validate(s)
}
