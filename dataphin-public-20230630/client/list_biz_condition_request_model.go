// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBizConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizConditionFilterCriteria(v *ListBizConditionRequestBizConditionFilterCriteria) *ListBizConditionRequest
	GetBizConditionFilterCriteria() *ListBizConditionRequestBizConditionFilterCriteria
	SetBizUnitId(v int64) *ListBizConditionRequest
	GetBizUnitId() *int64
	SetEnv(v string) *ListBizConditionRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListBizConditionRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListBizConditionRequest
	GetOpUserId() *string
	SetPaginationCriteria(v *ListBizConditionRequestPaginationCriteria) *ListBizConditionRequest
	GetPaginationCriteria() *ListBizConditionRequestPaginationCriteria
	SetProjectId(v int64) *ListBizConditionRequest
	GetProjectId() *int64
	SetSearchCriteria(v *ListBizConditionRequestSearchCriteria) *ListBizConditionRequest
	GetSearchCriteria() *ListBizConditionRequestSearchCriteria
}

type ListBizConditionRequest struct {
	// Optional. A JSON object used to filter business conditions by business entity and development status. If omitted, no restrictions are applied to these two items.
	BizConditionFilterCriteria *ListBizConditionRequestBizConditionFilterCriteria `json:"BizConditionFilterCriteria,omitempty" xml:"BizConditionFilterCriteria,omitempty" type:"Struct"`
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
	PaginationCriteria *ListBizConditionRequestPaginationCriteria `json:"PaginationCriteria,omitempty" xml:"PaginationCriteria,omitempty" type:"Struct"`
	// Optional. If specified, the project must belong to the business unit specified by BizUnitId and you must have view permissions on the project. If omitted, only projects in the business unit that the current user can view are queried.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Optional. A JSON object used to provide name keywords or a range of owners. If both are specified, the system matches by name or owner.
	SearchCriteria *ListBizConditionRequestSearchCriteria `json:"SearchCriteria,omitempty" xml:"SearchCriteria,omitempty" type:"Struct"`
}

func (s ListBizConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionRequest) GoString() string {
	return s.String()
}

func (s *ListBizConditionRequest) GetBizConditionFilterCriteria() *ListBizConditionRequestBizConditionFilterCriteria {
	return s.BizConditionFilterCriteria
}

func (s *ListBizConditionRequest) GetBizUnitId() *int64 {
	return s.BizUnitId
}

func (s *ListBizConditionRequest) GetEnv() *string {
	return s.Env
}

func (s *ListBizConditionRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListBizConditionRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListBizConditionRequest) GetPaginationCriteria() *ListBizConditionRequestPaginationCriteria {
	return s.PaginationCriteria
}

func (s *ListBizConditionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListBizConditionRequest) GetSearchCriteria() *ListBizConditionRequestSearchCriteria {
	return s.SearchCriteria
}

func (s *ListBizConditionRequest) SetBizConditionFilterCriteria(v *ListBizConditionRequestBizConditionFilterCriteria) *ListBizConditionRequest {
	s.BizConditionFilterCriteria = v
	return s
}

func (s *ListBizConditionRequest) SetBizUnitId(v int64) *ListBizConditionRequest {
	s.BizUnitId = &v
	return s
}

func (s *ListBizConditionRequest) SetEnv(v string) *ListBizConditionRequest {
	s.Env = &v
	return s
}

func (s *ListBizConditionRequest) SetOpTenantId(v int64) *ListBizConditionRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListBizConditionRequest) SetOpUserId(v string) *ListBizConditionRequest {
	s.OpUserId = &v
	return s
}

func (s *ListBizConditionRequest) SetPaginationCriteria(v *ListBizConditionRequestPaginationCriteria) *ListBizConditionRequest {
	s.PaginationCriteria = v
	return s
}

func (s *ListBizConditionRequest) SetProjectId(v int64) *ListBizConditionRequest {
	s.ProjectId = &v
	return s
}

func (s *ListBizConditionRequest) SetSearchCriteria(v *ListBizConditionRequestSearchCriteria) *ListBizConditionRequest {
	s.SearchCriteria = v
	return s
}

func (s *ListBizConditionRequest) Validate() error {
	if s.BizConditionFilterCriteria != nil {
		if err := s.BizConditionFilterCriteria.Validate(); err != nil {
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

type ListBizConditionRequestBizConditionFilterCriteria struct {
	// An array of strings that represent business entity IDs. The IDs are those of business objects or business activities. We recommend that you specify one entity at a time, such as ["223386"].
	BizEntityIdList []*string `json:"BizEntityIdList,omitempty" xml:"BizEntityIdList,omitempty" type:"Repeated"`
	// An array of strings that represent development status codes. Valid values: "0" for Draft, "1" for Submitting, "2" for Submitted, and "100" for Developing. For example, set this parameter to ["0","100"] to find working versions to be submitted.
	StatusList []*string `json:"StatusList,omitempty" xml:"StatusList,omitempty" type:"Repeated"`
}

func (s ListBizConditionRequestBizConditionFilterCriteria) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionRequestBizConditionFilterCriteria) GoString() string {
	return s.String()
}

func (s *ListBizConditionRequestBizConditionFilterCriteria) GetBizEntityIdList() []*string {
	return s.BizEntityIdList
}

func (s *ListBizConditionRequestBizConditionFilterCriteria) GetStatusList() []*string {
	return s.StatusList
}

func (s *ListBizConditionRequestBizConditionFilterCriteria) SetBizEntityIdList(v []*string) *ListBizConditionRequestBizConditionFilterCriteria {
	s.BizEntityIdList = v
	return s
}

func (s *ListBizConditionRequestBizConditionFilterCriteria) SetStatusList(v []*string) *ListBizConditionRequestBizConditionFilterCriteria {
	s.StatusList = v
	return s
}

func (s *ListBizConditionRequestBizConditionFilterCriteria) Validate() error {
	return dara.Validate(s)
}

type ListBizConditionRequestPaginationCriteria struct {
	// If omitted or set to false, the total count is queried. Set this parameter to true to reduce the overhead of counting. When you turn pages, the pagination ends when the number of returned records is less than the value of PageSize.
	//
	// example:
	//
	// false
	DoNotCount *bool `json:"DoNotCount,omitempty" xml:"DoNotCount,omitempty"`
	// The offset starts from 0. If a non-negative value is specified, this parameter takes precedence over Page. Omit this parameter when you query by page number.
	//
	// example:
	//
	// 0
	Offset *int32 `json:"Offset,omitempty" xml:"Offset,omitempty"`
	// The page number starts from 1. When you paginate by page number, specify a positive value for PageSize and omit Offset. If neither the page number nor the offset is specified, the query starts from the first record.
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

func (s ListBizConditionRequestPaginationCriteria) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionRequestPaginationCriteria) GoString() string {
	return s.String()
}

func (s *ListBizConditionRequestPaginationCriteria) GetDoNotCount() *bool {
	return s.DoNotCount
}

func (s *ListBizConditionRequestPaginationCriteria) GetOffset() *int32 {
	return s.Offset
}

func (s *ListBizConditionRequestPaginationCriteria) GetPage() *int32 {
	return s.Page
}

func (s *ListBizConditionRequestPaginationCriteria) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListBizConditionRequestPaginationCriteria) SetDoNotCount(v bool) *ListBizConditionRequestPaginationCriteria {
	s.DoNotCount = &v
	return s
}

func (s *ListBizConditionRequestPaginationCriteria) SetOffset(v int32) *ListBizConditionRequestPaginationCriteria {
	s.Offset = &v
	return s
}

func (s *ListBizConditionRequestPaginationCriteria) SetPage(v int32) *ListBizConditionRequestPaginationCriteria {
	s.Page = &v
	return s
}

func (s *ListBizConditionRequestPaginationCriteria) SetPageSize(v int32) *ListBizConditionRequestPaginationCriteria {
	s.PageSize = &v
	return s
}

func (s *ListBizConditionRequestPaginationCriteria) Validate() error {
	return dara.Validate(s)
}

type ListBizConditionRequestSearchCriteria struct {
	// Performs a fuzzy search by English or Chinese name. If omitted, no restriction is applied to the name.
	//
	// example:
	//
	// c21c3ac0a
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// An array of strings that represent the user IDs of owners. The system matches by owner. Specify user IDs instead of display names.
	OwnerIdList []*string `json:"OwnerIdList,omitempty" xml:"OwnerIdList,omitempty" type:"Repeated"`
}

func (s ListBizConditionRequestSearchCriteria) String() string {
	return dara.Prettify(s)
}

func (s ListBizConditionRequestSearchCriteria) GoString() string {
	return s.String()
}

func (s *ListBizConditionRequestSearchCriteria) GetKeyword() *string {
	return s.Keyword
}

func (s *ListBizConditionRequestSearchCriteria) GetOwnerIdList() []*string {
	return s.OwnerIdList
}

func (s *ListBizConditionRequestSearchCriteria) SetKeyword(v string) *ListBizConditionRequestSearchCriteria {
	s.Keyword = &v
	return s
}

func (s *ListBizConditionRequestSearchCriteria) SetOwnerIdList(v []*string) *ListBizConditionRequestSearchCriteria {
	s.OwnerIdList = v
	return s
}

func (s *ListBizConditionRequestSearchCriteria) Validate() error {
	return dara.Validate(s)
}
