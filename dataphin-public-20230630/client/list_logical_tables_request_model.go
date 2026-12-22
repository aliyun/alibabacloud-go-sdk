// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLogicalTablesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *ListLogicalTablesRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListLogicalTablesRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListLogicalTablesRequest
	GetOpUserId() *string
	SetProjectId(v int64) *ListLogicalTablesRequest
	GetProjectId() *int64
	SetQuery(v *ListLogicalTablesRequestQuery) *ListLogicalTablesRequest
	GetQuery() *ListLogicalTablesRequestQuery
}

type ListLogicalTablesRequest struct {
	// Optional. Default value: PROD. In basic mode, only PROD (production environment) is used. In standard mode, you can select DEV (development environment) or PROD (production environment). Use the same environment for list and detail queries.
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
	// The operator ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The ID of the target project that you have view permissions for. Reuse this ID when querying details.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. Pass pagination and filter conditions as a JSON object. If omitted, the first page is queried with 20 entries per page. Example: {"TableType":"FACT","SubTypes":["TRANSACTION_FACT"],"Page":1,"PageSize":20}.
	Query *ListLogicalTablesRequestQuery `json:"Query,omitempty" xml:"Query,omitempty" type:"Struct"`
}

func (s ListLogicalTablesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLogicalTablesRequest) GoString() string {
	return s.String()
}

func (s *ListLogicalTablesRequest) GetEnv() *string {
	return s.Env
}

func (s *ListLogicalTablesRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListLogicalTablesRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListLogicalTablesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListLogicalTablesRequest) GetQuery() *ListLogicalTablesRequestQuery {
	return s.Query
}

func (s *ListLogicalTablesRequest) SetEnv(v string) *ListLogicalTablesRequest {
	s.Env = &v
	return s
}

func (s *ListLogicalTablesRequest) SetOpTenantId(v int64) *ListLogicalTablesRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListLogicalTablesRequest) SetOpUserId(v string) *ListLogicalTablesRequest {
	s.OpUserId = &v
	return s
}

func (s *ListLogicalTablesRequest) SetProjectId(v int64) *ListLogicalTablesRequest {
	s.ProjectId = &v
	return s
}

func (s *ListLogicalTablesRequest) SetQuery(v *ListLogicalTablesRequestQuery) *ListLogicalTablesRequest {
	s.Query = v
	return s
}

func (s *ListLogicalTablesRequest) Validate() error {
	if s.Query != nil {
		if err := s.Query.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListLogicalTablesRequestQuery struct {
	// Optional. Pass an array of positive integer IDs for data domains to retain only tables in the selected data domains. If omitted or set to [], no data domain filtering is applied.
	DataDomainIds []*int64 `json:"DataDomainIds,omitempty" xml:"DataDomainIds,omitempty" type:"Repeated"`
	// Optional. Pass an array of development statuses. Valid values: DRAFT (draft), DEVELOPING (developing), SUBMITTING (submitting), and SUBMITTED (submitted). Example: ["DRAFT","DEVELOPING"]. If omitted or set to [], no status restriction is applied.
	DevStatuses []*string `json:"DevStatuses,omitempty" xml:"DevStatuses,omitempty" type:"Repeated"`
	// Optional. Enter a part of the English or Chinese name for fuzzy match. If omitted or only blank spaces are passed, no name filtering is applied.
	//
	// example:
	//
	// c21c3ac0a
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// Optional. The page number, starting from 1. Default value: 1. Increment Page by 1 for each subsequent page while keeping other filter conditions unchanged.
	//
	// example:
	//
	// 1
	Page *int32 `json:"Page,omitempty" xml:"Page,omitempty"`
	// Optional. The number of entries per page. Default value: 20. Both Page and PageSize must be positive integers, and their product must not exceed 2147483647.
	//
	// example:
	//
	// 100
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Optional. Pass an array of period type strings. Valid values: DAY (day), HOUR (hour), and MINUTE (minute). Example: ["DAY","HOUR"]. If omitted or set to [], no period type filtering is applied.
	PeriodTypes []*string `json:"PeriodTypes,omitempty" xml:"PeriodTypes,omitempty" type:"Repeated"`
	// Optional. Pass an array of subtype strings. For DIM, valid values are NORMAL_DIM (normal), ENUM_DIM (enumeration), and VIRTUAL_DIM (virtual). For FACT, valid values are TRANSACTION_FACT (transaction), SNAPSHOT_FACT (snapshot), and ACCUMULATING_FACT (accumulating). If TableType is specified at the same time, all elements must belong to that type. If omitted or set to [], no subtype filtering is applied. Filtering by hierarchy dimension is not supported.
	SubTypes []*string `json:"SubTypes,omitempty" xml:"SubTypes,omitempty" type:"Repeated"`
	// Optional. Set to DIM to query dimension tables, or FACT to query fact tables. If omitted, both types of tables are returned. Pass enum names in uppercase.
	//
	// example:
	//
	// DIM
	TableType *string `json:"TableType,omitempty" xml:"TableType,omitempty"`
}

func (s ListLogicalTablesRequestQuery) String() string {
	return dara.Prettify(s)
}

func (s ListLogicalTablesRequestQuery) GoString() string {
	return s.String()
}

func (s *ListLogicalTablesRequestQuery) GetDataDomainIds() []*int64 {
	return s.DataDomainIds
}

func (s *ListLogicalTablesRequestQuery) GetDevStatuses() []*string {
	return s.DevStatuses
}

func (s *ListLogicalTablesRequestQuery) GetKeyword() *string {
	return s.Keyword
}

func (s *ListLogicalTablesRequestQuery) GetPage() *int32 {
	return s.Page
}

func (s *ListLogicalTablesRequestQuery) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListLogicalTablesRequestQuery) GetPeriodTypes() []*string {
	return s.PeriodTypes
}

func (s *ListLogicalTablesRequestQuery) GetSubTypes() []*string {
	return s.SubTypes
}

func (s *ListLogicalTablesRequestQuery) GetTableType() *string {
	return s.TableType
}

func (s *ListLogicalTablesRequestQuery) SetDataDomainIds(v []*int64) *ListLogicalTablesRequestQuery {
	s.DataDomainIds = v
	return s
}

func (s *ListLogicalTablesRequestQuery) SetDevStatuses(v []*string) *ListLogicalTablesRequestQuery {
	s.DevStatuses = v
	return s
}

func (s *ListLogicalTablesRequestQuery) SetKeyword(v string) *ListLogicalTablesRequestQuery {
	s.Keyword = &v
	return s
}

func (s *ListLogicalTablesRequestQuery) SetPage(v int32) *ListLogicalTablesRequestQuery {
	s.Page = &v
	return s
}

func (s *ListLogicalTablesRequestQuery) SetPageSize(v int32) *ListLogicalTablesRequestQuery {
	s.PageSize = &v
	return s
}

func (s *ListLogicalTablesRequestQuery) SetPeriodTypes(v []*string) *ListLogicalTablesRequestQuery {
	s.PeriodTypes = v
	return s
}

func (s *ListLogicalTablesRequestQuery) SetSubTypes(v []*string) *ListLogicalTablesRequestQuery {
	s.SubTypes = v
	return s
}

func (s *ListLogicalTablesRequestQuery) SetTableType(v string) *ListLogicalTablesRequestQuery {
	s.TableType = &v
	return s
}

func (s *ListLogicalTablesRequestQuery) Validate() error {
	return dara.Validate(s)
}
