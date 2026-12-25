// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListHoneypotAttackerSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListHoneypotAttackerSourceRequest
	GetCurrentPage() *int32
	SetEndTimeStamp(v int64) *ListHoneypotAttackerSourceRequest
	GetEndTimeStamp() *int64
	SetLang(v string) *ListHoneypotAttackerSourceRequest
	GetLang() *string
	SetPageSize(v int32) *ListHoneypotAttackerSourceRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListHoneypotAttackerSourceRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskLevelList(v []*string) *ListHoneypotAttackerSourceRequest
	GetRiskLevelList() []*string
	SetSrcIp(v string) *ListHoneypotAttackerSourceRequest
	GetSrcIp() *string
	SetStartTimeStamp(v int64) *ListHoneypotAttackerSourceRequest
	GetStartTimeStamp() *int64
}

type ListHoneypotAttackerSourceRequest struct {
	// The page number of the current page for paging in a paged query.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end time in timestamp format.
	//
	// example:
	//
	// 1676945366221
	EndTimeStamp *int64 `json:"EndTimeStamp,omitempty" xml:"EndTimeStamp,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return on each page for paging in a paged query.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of risk levels.
	RiskLevelList []*string `json:"RiskLevelList,omitempty" xml:"RiskLevelList,omitempty" type:"Repeated"`
	// The source IP address of the attack.
	//
	// example:
	//
	// 175.136.230.***
	SrcIp *string `json:"SrcIp,omitempty" xml:"SrcIp,omitempty"`
	// The start time in timestamp format.
	//
	// example:
	//
	// 1674007632124
	StartTimeStamp *int64 `json:"StartTimeStamp,omitempty" xml:"StartTimeStamp,omitempty"`
}

func (s ListHoneypotAttackerSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s ListHoneypotAttackerSourceRequest) GoString() string {
	return s.String()
}

func (s *ListHoneypotAttackerSourceRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListHoneypotAttackerSourceRequest) GetEndTimeStamp() *int64 {
	return s.EndTimeStamp
}

func (s *ListHoneypotAttackerSourceRequest) GetLang() *string {
	return s.Lang
}

func (s *ListHoneypotAttackerSourceRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListHoneypotAttackerSourceRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListHoneypotAttackerSourceRequest) GetRiskLevelList() []*string {
	return s.RiskLevelList
}

func (s *ListHoneypotAttackerSourceRequest) GetSrcIp() *string {
	return s.SrcIp
}

func (s *ListHoneypotAttackerSourceRequest) GetStartTimeStamp() *int64 {
	return s.StartTimeStamp
}

func (s *ListHoneypotAttackerSourceRequest) SetCurrentPage(v int32) *ListHoneypotAttackerSourceRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListHoneypotAttackerSourceRequest) SetEndTimeStamp(v int64) *ListHoneypotAttackerSourceRequest {
	s.EndTimeStamp = &v
	return s
}

func (s *ListHoneypotAttackerSourceRequest) SetLang(v string) *ListHoneypotAttackerSourceRequest {
	s.Lang = &v
	return s
}

func (s *ListHoneypotAttackerSourceRequest) SetPageSize(v int32) *ListHoneypotAttackerSourceRequest {
	s.PageSize = &v
	return s
}

func (s *ListHoneypotAttackerSourceRequest) SetResourceDirectoryAccountId(v int64) *ListHoneypotAttackerSourceRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListHoneypotAttackerSourceRequest) SetRiskLevelList(v []*string) *ListHoneypotAttackerSourceRequest {
	s.RiskLevelList = v
	return s
}

func (s *ListHoneypotAttackerSourceRequest) SetSrcIp(v string) *ListHoneypotAttackerSourceRequest {
	s.SrcIp = &v
	return s
}

func (s *ListHoneypotAttackerSourceRequest) SetStartTimeStamp(v int64) *ListHoneypotAttackerSourceRequest {
	s.StartTimeStamp = &v
	return s
}

func (s *ListHoneypotAttackerSourceRequest) Validate() error {
	return dara.Validate(s)
}
