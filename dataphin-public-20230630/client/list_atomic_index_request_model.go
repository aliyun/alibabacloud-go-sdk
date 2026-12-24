// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAtomicIndexRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexFilterCriteria(v *ListAtomicIndexRequestAtomicIndexFilterCriteria) *ListAtomicIndexRequest
	GetAtomicIndexFilterCriteria() *ListAtomicIndexRequestAtomicIndexFilterCriteria
	SetBizUnitId(v int64) *ListAtomicIndexRequest
	GetBizUnitId() *int64
	SetEnv(v string) *ListAtomicIndexRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListAtomicIndexRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListAtomicIndexRequest
	GetOpUserId() *string
	SetPaginationCriteria(v *ListAtomicIndexRequestPaginationCriteria) *ListAtomicIndexRequest
	GetPaginationCriteria() *ListAtomicIndexRequestPaginationCriteria
	SetProjectId(v int64) *ListAtomicIndexRequest
	GetProjectId() *int64
	SetSearchCriteria(v *ListAtomicIndexRequestSearchCriteria) *ListAtomicIndexRequest
	GetSearchCriteria() *ListAtomicIndexRequestSearchCriteria
}

type ListAtomicIndexRequest struct {
	// Optional. A JSON object that specifies the atomic metric type, business entity, and development status. Specify only the fields that you want to filter by.
	AtomicIndexFilterCriteria *ListAtomicIndexRequestAtomicIndexFilterCriteria `json:"AtomicIndexFilterCriteria,omitempty" xml:"AtomicIndexFilterCriteria,omitempty" type:"Struct"`
	// Required. The business unit to query. If ProjectId is also specified, the project must belong to this business unit.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7306990012783552
	BizUnitId *int64 `json:"BizUnitId,omitempty" xml:"BizUnitId,omitempty"`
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
	// The operator ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Optional. A JSON object. To query by page, use Page and PageSize. To query by offset, use Offset and PageSize. By default, 10 records are retrieved starting from the first record.
	PaginationCriteria *ListAtomicIndexRequestPaginationCriteria `json:"PaginationCriteria,omitempty" xml:"PaginationCriteria,omitempty" type:"Struct"`
	// Optional. If specified, the project must belong to the business unit specified by BizUnitId and you must have view permissions. If omitted, only the projects that the current user can view within the business unit are queried.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. A JSON object that provides name keywords or a range of owners. If both are specified, the query matches by name or owner.
	SearchCriteria *ListAtomicIndexRequestSearchCriteria `json:"SearchCriteria,omitempty" xml:"SearchCriteria,omitempty" type:"Struct"`
}

func (s ListAtomicIndexRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexRequest) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexRequest) GetAtomicIndexFilterCriteria() *ListAtomicIndexRequestAtomicIndexFilterCriteria {
	return s.AtomicIndexFilterCriteria
}

func (s *ListAtomicIndexRequest) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListAtomicIndexRequest) GetEnv() *string {
	return s.Env
}

func (s *ListAtomicIndexRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListAtomicIndexRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListAtomicIndexRequest) GetPaginationCriteria() *ListAtomicIndexRequestPaginationCriteria {
	return s.PaginationCriteria
}

func (s *ListAtomicIndexRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListAtomicIndexRequest) GetSearchCriteria() *ListAtomicIndexRequestSearchCriteria {
	return s.SearchCriteria
}

func (s *ListAtomicIndexRequest) SetAtomicIndexFilterCriteria(v *ListAtomicIndexRequestAtomicIndexFilterCriteria) *ListAtomicIndexRequest {
	s.AtomicIndexFilterCriteria = v
	return s
}

func (s *ListAtomicIndexRequest) SetBizUnitId(v int64) *ListAtomicIndexRequest {
	s.BizUnitId = &v
	return s
}

func (s *ListAtomicIndexRequest) SetEnv(v string) *ListAtomicIndexRequest {
	s.Env = &v
	return s
}

func (s *ListAtomicIndexRequest) SetOpTenantId(v int64) *ListAtomicIndexRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListAtomicIndexRequest) SetOpUserId(v string) *ListAtomicIndexRequest {
	s.OpUserId = &v
	return s
}

func (s *ListAtomicIndexRequest) SetPaginationCriteria(v *ListAtomicIndexRequestPaginationCriteria) *ListAtomicIndexRequest {
	s.PaginationCriteria = v
	return s
}

func (s *ListAtomicIndexRequest) SetProjectId(v int64) *ListAtomicIndexRequest {
	s.ProjectId = &v
	return s
}

func (s *ListAtomicIndexRequest) SetSearchCriteria(v *ListAtomicIndexRequestSearchCriteria) *ListAtomicIndexRequest {
	s.SearchCriteria = v
	return s
}

func (s *ListAtomicIndexRequest) Validate() error {
	if s.AtomicIndexFilterCriteria != nil {
		if err := s.AtomicIndexFilterCriteria.Validate(); err != nil {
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

type ListAtomicIndexRequestAtomicIndexFilterCriteria struct {
	// Set this parameter to the string "0" to filter regular atomic metrics, or "1" to filter derived atomic metrics. If omitted, all types are queried. The return values are PROTO and DERIVED, respectively.
	//
	// example:
	//
	// 0
	AtomIndexType *string `json:"AtomIndexType,omitempty" xml:"AtomIndexType,omitempty"`
	// An array of strings that represent business entity IDs. Use the ID of a business object or business activity. Specify one entity at a time, such as ["223386"].
	BizEntityIdList []*string `json:"BizEntityIdList,omitempty" xml:"BizEntityIdList,omitempty" type:"Repeated"`
	// An array of strings that represent development status codes. Valid values: "0" for Draft, "1" for Submitting, "2" for Submitted, and "100" for Developing. For example, set this parameter to ["0","100"] to find working versions that are pending submission.
	StatusList []*string `json:"StatusList,omitempty" xml:"StatusList,omitempty" type:"Repeated"`
}

func (s ListAtomicIndexRequestAtomicIndexFilterCriteria) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexRequestAtomicIndexFilterCriteria) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexRequestAtomicIndexFilterCriteria) GetAtomIndexType() *string {
	return s.AtomIndexType
}

func (s *ListAtomicIndexRequestAtomicIndexFilterCriteria) GetBizEntityIdList() []*string {
	return s.BizEntityIdList
}

func (s *ListAtomicIndexRequestAtomicIndexFilterCriteria) GetStatusList() []*string {
	return s.StatusList
}

func (s *ListAtomicIndexRequestAtomicIndexFilterCriteria) SetAtomIndexType(v string) *ListAtomicIndexRequestAtomicIndexFilterCriteria {
	s.AtomIndexType = &v
	return s
}

func (s *ListAtomicIndexRequestAtomicIndexFilterCriteria) SetBizEntityIdList(v []*string) *ListAtomicIndexRequestAtomicIndexFilterCriteria {
	s.BizEntityIdList = v
	return s
}

func (s *ListAtomicIndexRequestAtomicIndexFilterCriteria) SetStatusList(v []*string) *ListAtomicIndexRequestAtomicIndexFilterCriteria {
	s.StatusList = v
	return s
}

func (s *ListAtomicIndexRequestAtomicIndexFilterCriteria) Validate() error {
	return dara.Validate(s)
}

type ListAtomicIndexRequestPaginationCriteria struct {
	// Specifies whether to skip counting the total number of records. If omitted or set to false, the total count is queried. Set this parameter to true to reduce counting overhead. When paginating, the pagination ends when the number of returned records is less than PageSize.
	//
	// example:
	//
	// false
	DoNotCount *bool `json:"DoNotCount,omitempty" xml:"DoNotCount,omitempty"`
	// Starts counting from 0. If a non-negative value is passed, it takes precedence over Page. Omit this parameter when querying by page number.
	//
	// example:
	//
	// 0
	Offset *int32 `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// Starts from 1. When paginating by page number, specify a positive PageSize and omit Offset. If neither the page number nor the offset is specified, the query starts from the first record.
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

func (s ListAtomicIndexRequestPaginationCriteria) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexRequestPaginationCriteria) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexRequestPaginationCriteria) GetDoNotCount() *bool {
	return s.DoNotCount
}

func (s *ListAtomicIndexRequestPaginationCriteria) GetOffset() *int32 {
	return s.Offset
}

func (s *ListAtomicIndexRequestPaginationCriteria) GetPage() *int32 {
	return s.Page
}

func (s *ListAtomicIndexRequestPaginationCriteria) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListAtomicIndexRequestPaginationCriteria) SetDoNotCount(v bool) *ListAtomicIndexRequestPaginationCriteria {
	s.DoNotCount = &v
	return s
}

func (s *ListAtomicIndexRequestPaginationCriteria) SetOffset(v int32) *ListAtomicIndexRequestPaginationCriteria {
	s.Offset = &v
	return s
}

func (s *ListAtomicIndexRequestPaginationCriteria) SetPage(v int32) *ListAtomicIndexRequestPaginationCriteria {
	s.Page = &v
	return s
}

func (s *ListAtomicIndexRequestPaginationCriteria) SetPageSize(v int32) *ListAtomicIndexRequestPaginationCriteria {
	s.PageSize = &v
	return s
}

func (s *ListAtomicIndexRequestPaginationCriteria) Validate() error {
	return dara.Validate(s)
}

type ListAtomicIndexRequestSearchCriteria struct {
	// Performs a fuzzy search by English or Chinese name. If omitted, no name filter is applied.
	//
	// example:
	//
	// c21c3ac0a
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// An array of strings that represent owner user IDs. Used to match by owner. Pass user IDs instead of display names.
	OwnerIdList []*string `json:"OwnerIdList,omitempty" xml:"OwnerIdList,omitempty" type:"Repeated"`
}

func (s ListAtomicIndexRequestSearchCriteria) String() string {
	return dara.Prettify(s)
}

func (s ListAtomicIndexRequestSearchCriteria) GoString() string {
	return s.String()
}

func (s *ListAtomicIndexRequestSearchCriteria) GetKeyword() *string {
	return s.Keyword
}

func (s *ListAtomicIndexRequestSearchCriteria) GetOwnerIdList() []*string {
	return s.OwnerIdList
}

func (s *ListAtomicIndexRequestSearchCriteria) SetKeyword(v string) *ListAtomicIndexRequestSearchCriteria {
	s.Keyword = &v
	return s
}

func (s *ListAtomicIndexRequestSearchCriteria) SetOwnerIdList(v []*string) *ListAtomicIndexRequestSearchCriteria {
	s.OwnerIdList = v
	return s
}

func (s *ListAtomicIndexRequestSearchCriteria) Validate() error {
	return dara.Validate(s)
}
