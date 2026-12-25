// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeImageListByBuildRiskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCriteria(v string) *DescribeImageListByBuildRiskRequest
	GetCriteria() *string
	SetCriteriaType(v string) *DescribeImageListByBuildRiskRequest
	GetCriteriaType() *string
	SetCurrentPage(v int32) *DescribeImageListByBuildRiskRequest
	GetCurrentPage() *int32
	SetLang(v string) *DescribeImageListByBuildRiskRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeImageListByBuildRiskRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeImageListByBuildRiskRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskKey(v string) *DescribeImageListByBuildRiskRequest
	GetRiskKey() *string
	SetRiskLevel(v string) *DescribeImageListByBuildRiskRequest
	GetRiskLevel() *string
	SetStatus(v int32) *DescribeImageListByBuildRiskRequest
	GetStatus() *int32
}

type DescribeImageListByBuildRiskRequest struct {
	// The attribute value of the condition parameter.
	//
	// example:
	//
	// sas
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// The attribute name of the condition parameter. Valid values:
	//
	// - **RepoNamespace**: namespace
	//
	// - **RepoName**: repository name
	//
	// example:
	//
	// RepoNamespace
	CriteriaType *string `json:"CriteriaType,omitempty" xml:"CriteriaType,omitempty"`
	// The page number Settings for the current page during a paged query with paging. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The maximum number of entries to return on each page during a paged query with paging. Default value: 20. If this parameter is left empty, 20 entries are returned by default.
	//
	// > Specify a value for this parameter.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The key of the build risk rule. You can call the [DescribeImageBuildRiskList](~~~~) operation to obtain the risk key.
	//
	// example:
	//
	// no_user
	RiskKey *string `json:"RiskKey,omitempty" xml:"RiskKey,omitempty"`
	// The risk level. Valid values:
	//
	// - **high**: high risk
	//
	// - **medium**: medium risk
	//
	// - **low**: low risk
	//
	// example:
	//
	// medium
	RiskLevel *string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The status of the alert event to query. Valid values:
	//
	// - **0**: unhandled
	//
	// - **1**: ignored
	//
	// - **2**: false positive
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeImageListByBuildRiskRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeImageListByBuildRiskRequest) GoString() string {
	return s.String()
}

func (s *DescribeImageListByBuildRiskRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *DescribeImageListByBuildRiskRequest) GetCriteriaType() *string {
	return s.CriteriaType
}

func (s *DescribeImageListByBuildRiskRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeImageListByBuildRiskRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeImageListByBuildRiskRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeImageListByBuildRiskRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeImageListByBuildRiskRequest) GetRiskKey() *string {
	return s.RiskKey
}

func (s *DescribeImageListByBuildRiskRequest) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *DescribeImageListByBuildRiskRequest) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeImageListByBuildRiskRequest) SetCriteria(v string) *DescribeImageListByBuildRiskRequest {
	s.Criteria = &v
	return s
}

func (s *DescribeImageListByBuildRiskRequest) SetCriteriaType(v string) *DescribeImageListByBuildRiskRequest {
	s.CriteriaType = &v
	return s
}

func (s *DescribeImageListByBuildRiskRequest) SetCurrentPage(v int32) *DescribeImageListByBuildRiskRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeImageListByBuildRiskRequest) SetLang(v string) *DescribeImageListByBuildRiskRequest {
	s.Lang = &v
	return s
}

func (s *DescribeImageListByBuildRiskRequest) SetPageSize(v int32) *DescribeImageListByBuildRiskRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeImageListByBuildRiskRequest) SetResourceDirectoryAccountId(v int64) *DescribeImageListByBuildRiskRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeImageListByBuildRiskRequest) SetRiskKey(v string) *DescribeImageListByBuildRiskRequest {
	s.RiskKey = &v
	return s
}

func (s *DescribeImageListByBuildRiskRequest) SetRiskLevel(v string) *DescribeImageListByBuildRiskRequest {
	s.RiskLevel = &v
	return s
}

func (s *DescribeImageListByBuildRiskRequest) SetStatus(v int32) *DescribeImageListByBuildRiskRequest {
	s.Status = &v
	return s
}

func (s *DescribeImageListByBuildRiskRequest) Validate() error {
	return dara.Validate(s)
}
