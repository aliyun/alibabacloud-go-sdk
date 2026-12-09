// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCheckRiskStatisticsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *GetCheckRiskStatisticsRequest
	GetCurrentPage() *int32
	SetLang(v string) *GetCheckRiskStatisticsRequest
	GetLang() *string
	SetPageSize(v int32) *GetCheckRiskStatisticsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *GetCheckRiskStatisticsRequest
	GetResourceDirectoryAccountId() *int64
}

type GetCheckRiskStatisticsRequest struct {
	// Specifies the page number of the returned page. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Specifies the maximum number of entries to return on each page for a paged query. The default number of entries per page for paging is 20. If you leave this parameter empty, 20 entries are returned.
	//
	// > Specify a value for PageSize.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetCheckRiskStatisticsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCheckRiskStatisticsRequest) GoString() string {
	return s.String()
}

func (s *GetCheckRiskStatisticsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *GetCheckRiskStatisticsRequest) GetLang() *string {
	return s.Lang
}

func (s *GetCheckRiskStatisticsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetCheckRiskStatisticsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetCheckRiskStatisticsRequest) SetCurrentPage(v int32) *GetCheckRiskStatisticsRequest {
	s.CurrentPage = &v
	return s
}

func (s *GetCheckRiskStatisticsRequest) SetLang(v string) *GetCheckRiskStatisticsRequest {
	s.Lang = &v
	return s
}

func (s *GetCheckRiskStatisticsRequest) SetPageSize(v int32) *GetCheckRiskStatisticsRequest {
	s.PageSize = &v
	return s
}

func (s *GetCheckRiskStatisticsRequest) SetResourceDirectoryAccountId(v int64) *GetCheckRiskStatisticsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetCheckRiskStatisticsRequest) Validate() error {
	return dara.Validate(s)
}
