// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUnknownThreatDetectProcessRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzeResult(v string) *ListUnknownThreatDetectProcessRequest
	GetAnalyzeResult() *string
	SetCurrentPage(v int32) *ListUnknownThreatDetectProcessRequest
	GetCurrentPage() *int32
	SetFirstTimeEnd(v int64) *ListUnknownThreatDetectProcessRequest
	GetFirstTimeEnd() *int64
	SetFirstTimeStart(v int64) *ListUnknownThreatDetectProcessRequest
	GetFirstTimeStart() *int64
	SetMd5(v string) *ListUnknownThreatDetectProcessRequest
	GetMd5() *string
	SetPageSize(v int32) *ListUnknownThreatDetectProcessRequest
	GetPageSize() *int32
	SetPath(v string) *ListUnknownThreatDetectProcessRequest
	GetPath() *string
	SetProcessPath(v string) *ListUnknownThreatDetectProcessRequest
	GetProcessPath() *string
	SetRemark(v string) *ListUnknownThreatDetectProcessRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *ListUnknownThreatDetectProcessRequest
	GetResourceDirectoryAccountId() *int64
	SetSha256(v string) *ListUnknownThreatDetectProcessRequest
	GetSha256() *string
	SetTag(v string) *ListUnknownThreatDetectProcessRequest
	GetTag() *string
	SetUuid(v string) *ListUnknownThreatDetectProcessRequest
	GetUuid() *string
}

type ListUnknownThreatDetectProcessRequest struct {
	// The analysis result. Valid values:
	//
	// - **black**: abnormal process
	//
	// - **white**: normal process
	//
	// example:
	//
	// white
	AnalyzeResult *string `json:"AnalyzeResult,omitempty" xml:"AnalyzeResult,omitempty"`
	// The page number of the current page in a paging query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end time of the time range for the first detection. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1768891966345
	FirstTimeEnd *int64 `json:"FirstTimeEnd,omitempty" xml:"FirstTimeEnd,omitempty"`
	// The start time of the time range for the first detection. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1768891966344
	FirstTimeStart *int64 `json:"FirstTimeStart,omitempty" xml:"FirstTimeStart,omitempty"`
	// The MD5 hash of the file.
	//
	// example:
	//
	// 0552c44e243abdea1729d4507bce****
	Md5 *string `json:"Md5,omitempty" xml:"Md5,omitempty"`
	// The maximum number of entries to return on each page in a paging query.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The file path.
	//
	// example:
	//
	// /etc/test
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The process path.
	//
	// example:
	//
	// /bin/rm
	ProcessPath *string `json:"ProcessPath,omitempty" xml:"ProcessPath,omitempty"`
	// The server name or IP address.
	//
	// example:
	//
	// 172.20.XX.XX
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member account (Alibaba Cloud account) in the resource directory.
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The SHA-256 hash of the file.
	//
	// example:
	//
	// f204693a7d2ce99d6c4434e550d985ee1c7be7cb5dd9a76094369af0d2******
	Sha256 *string `json:"Sha256,omitempty" xml:"Sha256,omitempty"`
	// The tag.
	//
	// example:
	//
	// Process Tag
	Tag *string `json:"Tag,omitempty" xml:"Tag,omitempty"`
	// The UUID of the server to be queried.
	//
	// This parameter is required. If you do not specify this parameter, the service returns an InvalidUuid error (HTTP 400) with the error message "Invalid Uuid! uuid must not be null!".
	//
	// example:
	//
	// 50d213b4-3a35-427a-b8a5-04b0c7e1****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ListUnknownThreatDetectProcessRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUnknownThreatDetectProcessRequest) GoString() string {
	return s.String()
}

func (s *ListUnknownThreatDetectProcessRequest) GetAnalyzeResult() *string {
	return s.AnalyzeResult
}

func (s *ListUnknownThreatDetectProcessRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListUnknownThreatDetectProcessRequest) GetFirstTimeEnd() *int64 {
	return s.FirstTimeEnd
}

func (s *ListUnknownThreatDetectProcessRequest) GetFirstTimeStart() *int64 {
	return s.FirstTimeStart
}

func (s *ListUnknownThreatDetectProcessRequest) GetMd5() *string {
	return s.Md5
}

func (s *ListUnknownThreatDetectProcessRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListUnknownThreatDetectProcessRequest) GetPath() *string {
	return s.Path
}

func (s *ListUnknownThreatDetectProcessRequest) GetProcessPath() *string {
	return s.ProcessPath
}

func (s *ListUnknownThreatDetectProcessRequest) GetRemark() *string {
	return s.Remark
}

func (s *ListUnknownThreatDetectProcessRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListUnknownThreatDetectProcessRequest) GetSha256() *string {
	return s.Sha256
}

func (s *ListUnknownThreatDetectProcessRequest) GetTag() *string {
	return s.Tag
}

func (s *ListUnknownThreatDetectProcessRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ListUnknownThreatDetectProcessRequest) SetAnalyzeResult(v string) *ListUnknownThreatDetectProcessRequest {
	s.AnalyzeResult = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetCurrentPage(v int32) *ListUnknownThreatDetectProcessRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetFirstTimeEnd(v int64) *ListUnknownThreatDetectProcessRequest {
	s.FirstTimeEnd = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetFirstTimeStart(v int64) *ListUnknownThreatDetectProcessRequest {
	s.FirstTimeStart = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetMd5(v string) *ListUnknownThreatDetectProcessRequest {
	s.Md5 = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetPageSize(v int32) *ListUnknownThreatDetectProcessRequest {
	s.PageSize = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetPath(v string) *ListUnknownThreatDetectProcessRequest {
	s.Path = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetProcessPath(v string) *ListUnknownThreatDetectProcessRequest {
	s.ProcessPath = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetRemark(v string) *ListUnknownThreatDetectProcessRequest {
	s.Remark = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetResourceDirectoryAccountId(v int64) *ListUnknownThreatDetectProcessRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetSha256(v string) *ListUnknownThreatDetectProcessRequest {
	s.Sha256 = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetTag(v string) *ListUnknownThreatDetectProcessRequest {
	s.Tag = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) SetUuid(v string) *ListUnknownThreatDetectProcessRequest {
	s.Uuid = &v
	return s
}

func (s *ListUnknownThreatDetectProcessRequest) Validate() error {
	return dara.Validate(s)
}
