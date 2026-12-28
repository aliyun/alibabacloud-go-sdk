// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUnknownThreatDetectEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzeResult(v string) *ListUnknownThreatDetectEventRequest
	GetAnalyzeResult() *string
	SetCurrentPage(v int32) *ListUnknownThreatDetectEventRequest
	GetCurrentPage() *int32
	SetHashKey(v string) *ListUnknownThreatDetectEventRequest
	GetHashKey() *string
	SetLang(v string) *ListUnknownThreatDetectEventRequest
	GetLang() *string
	SetPageSize(v int32) *ListUnknownThreatDetectEventRequest
	GetPageSize() *int32
	SetParentProcessPath(v string) *ListUnknownThreatDetectEventRequest
	GetParentProcessPath() *string
	SetProcessPath(v string) *ListUnknownThreatDetectEventRequest
	GetProcessPath() *string
	SetRemark(v string) *ListUnknownThreatDetectEventRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *ListUnknownThreatDetectEventRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v int32) *ListUnknownThreatDetectEventRequest
	GetStatus() *int32
	SetUuid(v string) *ListUnknownThreatDetectEventRequest
	GetUuid() *string
}

type ListUnknownThreatDetectEventRequest struct {
	// The analysis result. Valid values:
	//
	// - **black**: Abnormal process.
	//
	// - **white**: Normal process.
	//
	// example:
	//
	// white
	AnalyzeResult *string `json:"AnalyzeResult,omitempty" xml:"AnalyzeResult,omitempty"`
	// The page number of the current page for paging in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The unique identifier of the file.
	//
	// example:
	//
	// 0a212417e65c26ff133cfff28f6c****
	HashKey *string `json:"HashKey,omitempty" xml:"HashKey,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return on each page for paging in a paged query.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The path of the parent process.
	//
	// example:
	//
	// /bin/bash
	ParentProcessPath *string `json:"ParentProcessPath,omitempty" xml:"ParentProcessPath,omitempty"`
	// The path of the process.
	//
	// example:
	//
	// /test
	ProcessPath *string `json:"ProcessPath,omitempty" xml:"ProcessPath,omitempty"`
	// Filters alerts by instance name or IP address.
	//
	// example:
	//
	// 10.167.XX.XX
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The status of the event. Valid values:
	//
	// - **1**: Unhandled.
	//
	// - **2**: Blocked.
	//
	// - **3**: Ignored.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The UUID of the server to query.
	//
	// example:
	//
	// 18b7336e-d469-473b-af83-8e5420f9****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ListUnknownThreatDetectEventRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUnknownThreatDetectEventRequest) GoString() string {
	return s.String()
}

func (s *ListUnknownThreatDetectEventRequest) GetAnalyzeResult() *string {
	return s.AnalyzeResult
}

func (s *ListUnknownThreatDetectEventRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListUnknownThreatDetectEventRequest) GetHashKey() *string {
	return s.HashKey
}

func (s *ListUnknownThreatDetectEventRequest) GetLang() *string {
	return s.Lang
}

func (s *ListUnknownThreatDetectEventRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListUnknownThreatDetectEventRequest) GetParentProcessPath() *string {
	return s.ParentProcessPath
}

func (s *ListUnknownThreatDetectEventRequest) GetProcessPath() *string {
	return s.ProcessPath
}

func (s *ListUnknownThreatDetectEventRequest) GetRemark() *string {
	return s.Remark
}

func (s *ListUnknownThreatDetectEventRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListUnknownThreatDetectEventRequest) GetStatus() *int32 {
	return s.Status
}

func (s *ListUnknownThreatDetectEventRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ListUnknownThreatDetectEventRequest) SetAnalyzeResult(v string) *ListUnknownThreatDetectEventRequest {
	s.AnalyzeResult = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetCurrentPage(v int32) *ListUnknownThreatDetectEventRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetHashKey(v string) *ListUnknownThreatDetectEventRequest {
	s.HashKey = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetLang(v string) *ListUnknownThreatDetectEventRequest {
	s.Lang = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetPageSize(v int32) *ListUnknownThreatDetectEventRequest {
	s.PageSize = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetParentProcessPath(v string) *ListUnknownThreatDetectEventRequest {
	s.ParentProcessPath = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetProcessPath(v string) *ListUnknownThreatDetectEventRequest {
	s.ProcessPath = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetRemark(v string) *ListUnknownThreatDetectEventRequest {
	s.Remark = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetResourceDirectoryAccountId(v int64) *ListUnknownThreatDetectEventRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetStatus(v int32) *ListUnknownThreatDetectEventRequest {
	s.Status = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) SetUuid(v string) *ListUnknownThreatDetectEventRequest {
	s.Uuid = &v
	return s
}

func (s *ListUnknownThreatDetectEventRequest) Validate() error {
	return dara.Validate(s)
}
