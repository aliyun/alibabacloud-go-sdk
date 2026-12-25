// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListHoneypotAlarmEventsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListHoneypotAlarmEventsRequest
	GetCurrentPage() *int32
	SetDealed(v string) *ListHoneypotAlarmEventsRequest
	GetDealed() *string
	SetDstIp(v string) *ListHoneypotAlarmEventsRequest
	GetDstIp() *string
	SetPageSize(v int32) *ListHoneypotAlarmEventsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListHoneypotAlarmEventsRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskLevelList(v []*string) *ListHoneypotAlarmEventsRequest
	GetRiskLevelList() []*string
	SetSrcIp(v string) *ListHoneypotAlarmEventsRequest
	GetSrcIp() *string
}

type ListHoneypotAlarmEventsRequest struct {
	// Specifies the number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies whether the event is handled. Default value: **a**. Valid values:
	//
	// - **a**: All
	//
	// - **y**: Handled
	//
	// - **n**: Unhandled
	//
	// example:
	//
	// a
	Dealed *string `json:"Dealed,omitempty" xml:"Dealed,omitempty"`
	// The destination IP address.
	//
	// example:
	//
	// 183.224.XX.XX
	DstIp *string `json:"DstIp,omitempty" xml:"DstIp,omitempty"`
	// Specifies the maximum number of entries to return on each page when paging. The default number of entries per page is 100. If the PageSize parameter is left empty, 100 entries are returned by default.
	//
	// > Set PageSize to a value up to 100.
	//
	// example:
	//
	// 100
	PageSize                   *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of risk levels.
	RiskLevelList []*string `json:"RiskLevelList,omitempty" xml:"RiskLevelList,omitempty" type:"Repeated"`
	// The source IP address.
	//
	// example:
	//
	// 185.224.XX.XX
	SrcIp *string `json:"SrcIp,omitempty" xml:"SrcIp,omitempty"`
}

func (s ListHoneypotAlarmEventsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListHoneypotAlarmEventsRequest) GoString() string {
	return s.String()
}

func (s *ListHoneypotAlarmEventsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListHoneypotAlarmEventsRequest) GetDealed() *string {
	return s.Dealed
}

func (s *ListHoneypotAlarmEventsRequest) GetDstIp() *string {
	return s.DstIp
}

func (s *ListHoneypotAlarmEventsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListHoneypotAlarmEventsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListHoneypotAlarmEventsRequest) GetRiskLevelList() []*string {
	return s.RiskLevelList
}

func (s *ListHoneypotAlarmEventsRequest) GetSrcIp() *string {
	return s.SrcIp
}

func (s *ListHoneypotAlarmEventsRequest) SetCurrentPage(v int32) *ListHoneypotAlarmEventsRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListHoneypotAlarmEventsRequest) SetDealed(v string) *ListHoneypotAlarmEventsRequest {
	s.Dealed = &v
	return s
}

func (s *ListHoneypotAlarmEventsRequest) SetDstIp(v string) *ListHoneypotAlarmEventsRequest {
	s.DstIp = &v
	return s
}

func (s *ListHoneypotAlarmEventsRequest) SetPageSize(v int32) *ListHoneypotAlarmEventsRequest {
	s.PageSize = &v
	return s
}

func (s *ListHoneypotAlarmEventsRequest) SetResourceDirectoryAccountId(v int64) *ListHoneypotAlarmEventsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListHoneypotAlarmEventsRequest) SetRiskLevelList(v []*string) *ListHoneypotAlarmEventsRequest {
	s.RiskLevelList = v
	return s
}

func (s *ListHoneypotAlarmEventsRequest) SetSrcIp(v string) *ListHoneypotAlarmEventsRequest {
	s.SrcIp = &v
	return s
}

func (s *ListHoneypotAlarmEventsRequest) Validate() error {
	return dara.Validate(s)
}
