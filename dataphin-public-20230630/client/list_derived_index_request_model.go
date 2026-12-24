// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDerivedIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizUnitId(v int64) *ListDerivedIndexRequest
	GetBizUnitId() *int64
	SetDerivedIndexFilterCriteria(v *ListDerivedIndexRequestDerivedIndexFilterCriteria) *ListDerivedIndexRequest
	GetDerivedIndexFilterCriteria() *ListDerivedIndexRequestDerivedIndexFilterCriteria
	SetEnv(v string) *ListDerivedIndexRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListDerivedIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListDerivedIndexRequest
	GetOpUserId() *string
	SetPaginationCriteria(v *ListDerivedIndexRequestPaginationCriteria) *ListDerivedIndexRequest
	GetPaginationCriteria() *ListDerivedIndexRequestPaginationCriteria
	SetProjectId(v int64) *ListDerivedIndexRequest
	GetProjectId() *int64
	SetSearchCriteria(v *ListDerivedIndexRequestSearchCriteria) *ListDerivedIndexRequest
	GetSearchCriteria() *ListDerivedIndexRequestSearchCriteria
}

type ListDerivedIndexRequest struct {
	// Required. The ID of the business unit to query. If ProjectId is also specified, the project must belong to this business unit.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
	// Optional. A JSON object used to filter derived metrics by parent atomic metric, business condition, statistical granularity, and other attributes. Each sub-item is an array of strings. Numeric IDs must also be enclosed in double quotation marks. We recommend that you omit SummaryIds for now.
	DerivedIndexFilterCriteria *ListDerivedIndexRequestDerivedIndexFilterCriteria `json:"DerivedIndexFilterCriteria,omitempty" xml:"DerivedIndexFilterCriteria,omitempty" type:"Struct"`
	// For dual-environment projects, set this parameter to DEV to query the development environment or PROD to query the production environment. For basic projects, only PROD is supported. If omitted, the default value is PROD.
	//
	// example:
	//
	// DEV
	Env *string `json:"Env,omitempty" xml:"Env,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Optional. A JSON object. To query by page, use Page and PageSize. To query by offset, use Offset and PageSize. By default, 10 records are retrieved starting from the first record.
	PaginationCriteria *ListDerivedIndexRequestPaginationCriteria `json:"PaginationCriteria,omitempty" xml:"PaginationCriteria,omitempty" type:"Struct"`
	// Optional. If specified, the project must belong to the business unit specified by BizUnitId and you must have view permissions on the project. If omitted, only projects in the business unit that the current user can view are queried.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. A JSON object used to perform fuzzy search on names by using the Keyword field. To filter by owner, use DerivedIndexFilterCriteria.Creator.
	SearchCriteria *ListDerivedIndexRequestSearchCriteria `json:"SearchCriteria,omitempty" xml:"SearchCriteria,omitempty" type:"Struct"`
}

func (s ListDerivedIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexRequest) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexRequest) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListDerivedIndexRequest) GetDerivedIndexFilterCriteria() *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	return s.DerivedIndexFilterCriteria
}

func (s *ListDerivedIndexRequest) GetEnv() *string {
	return s.Env
}

func (s *ListDerivedIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListDerivedIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListDerivedIndexRequest) GetPaginationCriteria() *ListDerivedIndexRequestPaginationCriteria {
	return s.PaginationCriteria
}

func (s *ListDerivedIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListDerivedIndexRequest) GetSearchCriteria() *ListDerivedIndexRequestSearchCriteria {
	return s.SearchCriteria
}

func (s *ListDerivedIndexRequest) SetBizUnitId(v int64) *ListDerivedIndexRequest {
	s.BizUnitId = &v
	return s
}

func (s *ListDerivedIndexRequest) SetDerivedIndexFilterCriteria(v *ListDerivedIndexRequestDerivedIndexFilterCriteria) *ListDerivedIndexRequest {
	s.DerivedIndexFilterCriteria = v
	return s
}

func (s *ListDerivedIndexRequest) SetEnv(v string) *ListDerivedIndexRequest {
	s.Env = &v
	return s
}

func (s *ListDerivedIndexRequest) SetOpTenantId(v int64) *ListDerivedIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListDerivedIndexRequest) SetOpUserId(v string) *ListDerivedIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *ListDerivedIndexRequest) SetPaginationCriteria(v *ListDerivedIndexRequestPaginationCriteria) *ListDerivedIndexRequest {
	s.PaginationCriteria = v
	return s
}

func (s *ListDerivedIndexRequest) SetProjectId(v int64) *ListDerivedIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *ListDerivedIndexRequest) SetSearchCriteria(v *ListDerivedIndexRequestSearchCriteria) *ListDerivedIndexRequest {
	s.SearchCriteria = v
	return s
}

func (s *ListDerivedIndexRequest) Validate() error {
	if s.DerivedIndexFilterCriteria != nil {
		if err := s.DerivedIndexFilterCriteria.Validate(); err != nil {
			return err
		}
	}
	if s.PaginationCriteria != nil {
		if err := s.PaginationCriteria.Validate(); err != nil {
			return err
		}
	}
	if s.SearchCriteria != nil {
		if err := s.SearchCriteria.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListDerivedIndexRequestDerivedIndexFilterCriteria struct {
	// An array of strings representing the IDs of parent atomic metrics. You can obtain the IDs from the Id field of the objects returned by ListAtomicIndex. Example: ["223528"].
	AtomicIndexId []*string `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty" type:"Repeated"`
	// An array of strings representing the IDs of directly associated business conditions. You can obtain the IDs from the Id field of the objects returned by ListBizCondition. This parameter does not expand the sub-conditions of combined conditions.
	BizConditionId []*string `json:"BizConditionId,omitempty" xml:"BizConditionId,omitempty" type:"Repeated"`
	// An array of strings representing the user IDs of business owners. This is different from the owner specified by Creator.
	BizOwnerId []*string `json:"BizOwnerId,omitempty" xml:"BizOwnerId,omitempty" type:"Repeated"`
	// An array of strings representing the computing methods. Valid values: "1" for automatic coding, "2" for expert coding, "3" for external table registration, and "4" for derived metric specific. This parameter is used to filter existing records.
	ComputeType []*string `json:"ComputeType,omitempty" xml:"ComputeType,omitempty" type:"Repeated"`
	// An array of strings representing the user IDs of owners. The system actually matches the current owner. After the owner is changed, the owner may be different from the creator.
	Creator []*string `json:"Creator,omitempty" xml:"Creator,omitempty" type:"Repeated"`
	// An array of strings representing the IDs of statistical granularities. Example: ["223551"]. Specify the identifier of the granularity itself, not the dimension ID within the granularity.
	GranularityId []*string `json:"GranularityId,omitempty" xml:"GranularityId,omitempty" type:"Repeated"`
	// An array of strings representing the IDs of metric catalogs. Obtain the Id field from CatalogDTOS in the list result and convert it to a string.
	IndexCatalog []*string `json:"IndexCatalog,omitempty" xml:"IndexCatalog,omitempty" type:"Repeated"`
	// An array of strings representing the types of computing periods. Valid values: "1" for day, "2" for hour, and "3" for minute. For example, ["1"] indicates a daily period. Use StatPeriod to filter by statistical window.
	PeriodType []*string `json:"PeriodType,omitempty" xml:"PeriodType,omitempty" type:"Repeated"`
	// An array of strings representing the IDs of statistical periods. You can obtain the IDs from the StatPeriodId field returned by ListStatPeriods. Example: ["120023"]. Do not pass values like 1d directly.
	StatPeriod []*string `json:"StatPeriod,omitempty" xml:"StatPeriod,omitempty" type:"Repeated"`
	// An array of strings representing the codes of development statuses. Valid values: "0" for draft, "1" for submitting, "2" for submitted, and "100" for developing. For example, ["0","100"] is used to find working versions to be submitted.
	StatusList []*string `json:"StatusList,omitempty" xml:"StatusList,omitempty" type:"Repeated"`
	// An array of strings representing the IDs of aggregate tables. The current implementation may misread IndexCatalog. Passing this parameter alone may cause an error, so we recommend that you omit it. To filter by the aggregate table of a business unit, you can check the UnitSummaryId field in the results page by page.
	SummaryIds []*string `json:"SummaryIds,omitempty" xml:"SummaryIds,omitempty" type:"Repeated"`
	// An array of strings representing the IDs of data domains. This corresponds to DataDomainId. You cannot use the business unit ID.
	ThemeDomainId []*string `json:"ThemeDomainId,omitempty" xml:"ThemeDomainId,omitempty" type:"Repeated"`
}

func (s ListDerivedIndexRequestDerivedIndexFilterCriteria) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexRequestDerivedIndexFilterCriteria) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetAtomicIndexId() []*string {
	return s.AtomicIndexId
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetBizConditionId() []*string {
	return s.BizConditionId
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetBizOwnerId() []*string {
	return s.BizOwnerId
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetComputeType() []*string {
	return s.ComputeType
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetCreator() []*string {
	return s.Creator
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetGranularityId() []*string {
	return s.GranularityId
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetIndexCatalog() []*string {
	return s.IndexCatalog
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetPeriodType() []*string {
	return s.PeriodType
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetStatPeriod() []*string {
	return s.StatPeriod
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetStatusList() []*string {
	return s.StatusList
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetSummaryIds() []*string {
	return s.SummaryIds
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) GetThemeDomainId() []*string {
	return s.ThemeDomainId
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetAtomicIndexId(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.AtomicIndexId = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetBizConditionId(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.BizConditionId = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetBizOwnerId(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.BizOwnerId = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetComputeType(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.ComputeType = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetCreator(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.Creator = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetGranularityId(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.GranularityId = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetIndexCatalog(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.IndexCatalog = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetPeriodType(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.PeriodType = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetStatPeriod(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.StatPeriod = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetStatusList(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.StatusList = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetSummaryIds(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.SummaryIds = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) SetThemeDomainId(v []*string) *ListDerivedIndexRequestDerivedIndexFilterCriteria {
	s.ThemeDomainId = v
	return s
}

func (s *ListDerivedIndexRequestDerivedIndexFilterCriteria) Validate() error {
	return dara.Validate(s)
}

type ListDerivedIndexRequestPaginationCriteria struct {
	// If omitted or set to false, the total count is queried. Set this parameter to true to reduce the counting overhead. When paging, the pagination ends when the number of returned records is less than PageSize.
	//
	// example:
	//
	// false
	DoNotCount *bool `json:"DoNotCount,omitempty" xml:"DoNotCount,omitempty"`
	// The offset starts from 0. If a non-negative value is passed, it takes precedence over Page. Omit this parameter when querying by page number.
	//
	// example:
	//
	// 0
	Offset *int32 `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// The page number starts from 1. When paging by page number, specify a positive PageSize and omit Offset. If neither the page number nor the offset is specified, the query starts from the first record.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// The maximum number of records to read at a time. If omitted or set to a value less than or equal to 0, the default value 10 is used.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListDerivedIndexRequestPaginationCriteria) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexRequestPaginationCriteria) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexRequestPaginationCriteria) GetDoNotCount() *bool {
	return s.DoNotCount
}

func (s *ListDerivedIndexRequestPaginationCriteria) GetOffset() *int32 {
	return s.Offset
}

func (s *ListDerivedIndexRequestPaginationCriteria) GetPage() *int32 {
	return s.Page
}

func (s *ListDerivedIndexRequestPaginationCriteria) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDerivedIndexRequestPaginationCriteria) SetDoNotCount(v bool) *ListDerivedIndexRequestPaginationCriteria {
	s.DoNotCount = &v
	return s
}

func (s *ListDerivedIndexRequestPaginationCriteria) SetOffset(v int32) *ListDerivedIndexRequestPaginationCriteria {
	s.Offset = &v
	return s
}

func (s *ListDerivedIndexRequestPaginationCriteria) SetPage(v int32) *ListDerivedIndexRequestPaginationCriteria {
	s.Page = &v
	return s
}

func (s *ListDerivedIndexRequestPaginationCriteria) SetPageSize(v int32) *ListDerivedIndexRequestPaginationCriteria {
	s.PageSize = &v
	return s
}

func (s *ListDerivedIndexRequestPaginationCriteria) Validate() error {
	return dara.Validate(s)
}

type ListDerivedIndexRequestSearchCriteria struct {
	// Performs a fuzzy search by English or Chinese name. If omitted, no restriction is applied to the name.
	//
	// example:
	//
	// c21c3ac0a
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// This field is not used for the current derived metric name search. We recommend that you omit it. To query by owner, pass DerivedIndexFilterCriteria.Creator.
	OwnerIdList []*string `json:"OwnerIdList,omitempty" xml:"OwnerIdList,omitempty" type:"Repeated"`
}

func (s ListDerivedIndexRequestSearchCriteria) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexRequestSearchCriteria) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexRequestSearchCriteria) GetKeyword() *string {
	return s.Keyword
}

func (s *ListDerivedIndexRequestSearchCriteria) GetOwnerIdList() []*string {
	return s.OwnerIdList
}

func (s *ListDerivedIndexRequestSearchCriteria) SetKeyword(v string) *ListDerivedIndexRequestSearchCriteria {
	s.Keyword = &v
	return s
}

func (s *ListDerivedIndexRequestSearchCriteria) SetOwnerIdList(v []*string) *ListDerivedIndexRequestSearchCriteria {
	s.OwnerIdList = v
	return s
}

func (s *ListDerivedIndexRequestSearchCriteria) Validate() error {
	return dara.Validate(s)
}
