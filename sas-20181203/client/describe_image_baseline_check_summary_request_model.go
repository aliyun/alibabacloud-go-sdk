// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageBaselineCheckSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DescribeImageBaselineCheckSummaryRequest
	GetClusterId() *string
	SetCriteria(v string) *DescribeImageBaselineCheckSummaryRequest
	GetCriteria() *string
	SetCriteriaType(v string) *DescribeImageBaselineCheckSummaryRequest
	GetCriteriaType() *string
	SetCurrentPage(v int32) *DescribeImageBaselineCheckSummaryRequest
	GetCurrentPage() *int32
	SetLang(v string) *DescribeImageBaselineCheckSummaryRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeImageBaselineCheckSummaryRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeImageBaselineCheckSummaryRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskLevel(v string) *DescribeImageBaselineCheckSummaryRequest
	GetRiskLevel() *string
	SetScanRange(v []*string) *DescribeImageBaselineCheckSummaryRequest
	GetScanRange() []*string
}

type DescribeImageBaselineCheckSummaryRequest struct {
	// The ID of the container cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// c60b77fe62093480db6164a3c2fa5****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The query condition for baselines.
	//
	// example:
	//
	// Unauthorized access
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The query type for the baselines to query. Valid values:
	//
	// - **BaselineNameAlias**: baseline name
	//
	// - **BaselineClassAlias**: baseline category
	//
	// example:
	//
	// BaselineNameAlias
	CriteriaType *string `json:"CriteriaType,omitempty" xml:"CriteriaType,omitempty"`
	// The page number of the page to return. Pages start from page **1**. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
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
	// The maximum number of entries to return on each page during paging in a paged query. Default value: **20**.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The risk level of the baselines to query. Separate multiple levels with commas (,). Valid values:
	//
	// - **high**: high risk
	//
	// - **medium**: medium risk
	//
	// - **low**: low risk
	//
	// example:
	//
	// high
	RiskLevel *string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The scan ranges.
	ScanRange []*string `json:"ScanRange,omitempty" xml:"ScanRange,omitempty" type:"Repeated"`
}

func (s DescribeImageBaselineCheckSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageBaselineCheckSummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageBaselineCheckSummaryRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeImageBaselineCheckSummaryRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *DescribeImageBaselineCheckSummaryRequest) GetCriteriaType() *string {
	return s.CriteriaType
}

func (s *DescribeImageBaselineCheckSummaryRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageBaselineCheckSummaryRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeImageBaselineCheckSummaryRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageBaselineCheckSummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageBaselineCheckSummaryRequest) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *DescribeImageBaselineCheckSummaryRequest) GetScanRange() []*string {
	return s.ScanRange
}

func (s *DescribeImageBaselineCheckSummaryRequest) SetClusterId(v string) *DescribeImageBaselineCheckSummaryRequest {
	s.ClusterId = &v
	return s
}

func (s *DescribeImageBaselineCheckSummaryRequest) SetCriteria(v string) *DescribeImageBaselineCheckSummaryRequest {
	s.Criteria = &v
	return s
}

func (s *DescribeImageBaselineCheckSummaryRequest) SetCriteriaType(v string) *DescribeImageBaselineCheckSummaryRequest {
	s.CriteriaType = &v
	return s
}

func (s *DescribeImageBaselineCheckSummaryRequest) SetCurrentPage(v int32) *DescribeImageBaselineCheckSummaryRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageBaselineCheckSummaryRequest) SetLang(v string) *DescribeImageBaselineCheckSummaryRequest {
	s.Lang = &v
	return s
}

func (s *DescribeImageBaselineCheckSummaryRequest) SetPageSize(v int32) *DescribeImageBaselineCheckSummaryRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeImageBaselineCheckSummaryRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageBaselineCheckSummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageBaselineCheckSummaryRequest) SetRiskLevel(v string) *DescribeImageBaselineCheckSummaryRequest {
	s.RiskLevel = &v
	return s
}

func (s *DescribeImageBaselineCheckSummaryRequest) SetScanRange(v []*string) *DescribeImageBaselineCheckSummaryRequest {
	s.ScanRange = v
	return s
}

func (s *DescribeImageBaselineCheckSummaryRequest) Validate() error {
	return dara.Validate(s)
}
