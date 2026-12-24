// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageBaselineCheckResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteria(v string) *DescribeImageBaselineCheckResultRequest
	GetCriteria() *string
	SetCriteriaType(v string) *DescribeImageBaselineCheckResultRequest
	GetCriteriaType() *string
	SetCurrentPage(v int32) *DescribeImageBaselineCheckResultRequest
	GetCurrentPage() *int32
	SetImageUuid(v string) *DescribeImageBaselineCheckResultRequest
	GetImageUuid() *string
	SetLang(v string) *DescribeImageBaselineCheckResultRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeImageBaselineCheckResultRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeImageBaselineCheckResultRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskLevel(v string) *DescribeImageBaselineCheckResultRequest
	GetRiskLevel() *string
	SetScanRange(v []*string) *DescribeImageBaselineCheckResultRequest
	GetScanRange() []*string
}

type DescribeImageBaselineCheckResultRequest struct {
	// The query condition for the baseline.
	//
	// example:
	//
	// ak_leak
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The query type for the baseline to query. Valid values:
	//
	// - **BaselineNameAlias**: baseline name
	//
	// - **BaselineClassAlias**: baseline category
	//
	// example:
	//
	// BaselineNameAlias
	CriteriaType *string `json:"CriteriaType,omitempty" xml:"CriteriaType,omitempty"`
	// The page number of the current page during a paging query. Default value: 20, which indicates the first page.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The image UUID.
	//
	// This parameter is required.
	//
	// example:
	//
	// a910053dd4710173ecc9e9d8931f****
	ImageUuid *string `json:"ImageUuid,omitempty" xml:"ImageUuid,omitempty"`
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
	// The number of logon configuration entries to return on each page during a paging query. Default value: **20**, which indicates that 20 logon configuration entries are returned on each page.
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
	// The risk level of the baseline to query. Separate multiple levels with commas (,). By default, all levels are queried. Valid values:
	//
	// - **high**: high-risk
	//
	// - **medium**: medium-risk
	//
	// - **low**: low-risk
	//
	// example:
	//
	// high,medium,low
	RiskLevel *string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The scan ranges.
	ScanRange []*string `json:"ScanRange,omitempty" xml:"ScanRange,omitempty" type:"Repeated"`
}

func (s DescribeImageBaselineCheckResultRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageBaselineCheckResultRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageBaselineCheckResultRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *DescribeImageBaselineCheckResultRequest) GetCriteriaType() *string {
	return s.CriteriaType
}

func (s *DescribeImageBaselineCheckResultRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageBaselineCheckResultRequest) GetImageUuid() *string {
	return s.ImageUuid
}

func (s *DescribeImageBaselineCheckResultRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeImageBaselineCheckResultRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageBaselineCheckResultRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageBaselineCheckResultRequest) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *DescribeImageBaselineCheckResultRequest) GetScanRange() []*string {
	return s.ScanRange
}

func (s *DescribeImageBaselineCheckResultRequest) SetCriteria(v string) *DescribeImageBaselineCheckResultRequest {
	s.Criteria = &v
	return s
}

func (s *DescribeImageBaselineCheckResultRequest) SetCriteriaType(v string) *DescribeImageBaselineCheckResultRequest {
	s.CriteriaType = &v
	return s
}

func (s *DescribeImageBaselineCheckResultRequest) SetCurrentPage(v int32) *DescribeImageBaselineCheckResultRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageBaselineCheckResultRequest) SetImageUuid(v string) *DescribeImageBaselineCheckResultRequest {
	s.ImageUuid = &v
	return s
}

func (s *DescribeImageBaselineCheckResultRequest) SetLang(v string) *DescribeImageBaselineCheckResultRequest {
	s.Lang = &v
	return s
}

func (s *DescribeImageBaselineCheckResultRequest) SetPageSize(v int32) *DescribeImageBaselineCheckResultRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeImageBaselineCheckResultRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageBaselineCheckResultRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageBaselineCheckResultRequest) SetRiskLevel(v string) *DescribeImageBaselineCheckResultRequest {
	s.RiskLevel = &v
	return s
}

func (s *DescribeImageBaselineCheckResultRequest) SetScanRange(v []*string) *DescribeImageBaselineCheckResultRequest {
	s.ScanRange = v
	return s
}

func (s *DescribeImageBaselineCheckResultRequest) Validate() error {
	return dara.Validate(s)
}
