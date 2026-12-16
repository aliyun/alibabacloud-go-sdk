// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListParametersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIds(v []*int64) *ListParametersRequest
	GetIds() []*int64
	SetNames(v []*string) *ListParametersRequest
	GetNames() []*string
	SetOwner(v string) *ListParametersRequest
	GetOwner() *string
	SetPageNumber(v int32) *ListParametersRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListParametersRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListParametersRequest
	GetProjectId() *int64
	SetScope(v string) *ListParametersRequest
	GetScope() *string
	SetSortBy(v string) *ListParametersRequest
	GetSortBy() *string
	SetType(v string) *ListParametersRequest
	GetType() *string
}

type ListParametersRequest struct {
	// The list of parameter IDs.
	Ids []*int64 `json:"Ids,omitempty" xml:"Ids,omitempty" type:"Repeated"`
	// The list of full parameter names to query. Exact match by name.
	Names []*string `json:"Names,omitempty" xml:"Names,omitempty" type:"Repeated"`
	// The account ID of the owner.
	//
	// example:
	//
	// 123456789
	Owner *string `json:"Owner,omitempty" xml:"Owner,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the workspace to query. This parameter is required when Scope is set to Project. You can obtain the ID by calling the [ListProjects](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListProjects) operation.
	//
	// example:
	//
	// 1000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The scope of the parameter. Default value: Project. Other types are not currently supported.
	//
	// example:
	//
	// Project
	Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
	// The list of fields by which to sort the results. Fields such as modification time and creation time are supported. The format is SortField+SortOrder(Desc/Asc), where Asc can be omitted. Valid values for the sort field:
	//
	// - ModifyTime (Desc/Asc)
	//
	// - CreateTime (Desc/Asc)
	//
	// - Name (Desc/Asc)
	//
	// example:
	//
	// ModifyTime Desc
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The type of the parameter. Valid values:
	//
	// - PlainConstant: plaintext constant
	//
	// - SecretConstant: ciphertext constant
	//
	// - Variable: variable
	//
	// example:
	//
	// PlainConstant
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListParametersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListParametersRequest) GoString() string {
	return s.String()
}

func (s *ListParametersRequest) GetIds() []*int64 {
	return s.Ids
}

func (s *ListParametersRequest) GetNames() []*string {
	return s.Names
}

func (s *ListParametersRequest) GetOwner() *string {
	return s.Owner
}

func (s *ListParametersRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListParametersRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListParametersRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListParametersRequest) GetScope() *string {
	return s.Scope
}

func (s *ListParametersRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListParametersRequest) GetType() *string {
	return s.Type
}

func (s *ListParametersRequest) SetIds(v []*int64) *ListParametersRequest {
	s.Ids = v
	return s
}

func (s *ListParametersRequest) SetNames(v []*string) *ListParametersRequest {
	s.Names = v
	return s
}

func (s *ListParametersRequest) SetOwner(v string) *ListParametersRequest {
	s.Owner = &v
	return s
}

func (s *ListParametersRequest) SetPageNumber(v int32) *ListParametersRequest {
	s.PageNumber = &v
	return s
}

func (s *ListParametersRequest) SetPageSize(v int32) *ListParametersRequest {
	s.PageSize = &v
	return s
}

func (s *ListParametersRequest) SetProjectId(v int64) *ListParametersRequest {
	s.ProjectId = &v
	return s
}

func (s *ListParametersRequest) SetScope(v string) *ListParametersRequest {
	s.Scope = &v
	return s
}

func (s *ListParametersRequest) SetSortBy(v string) *ListParametersRequest {
	s.SortBy = &v
	return s
}

func (s *ListParametersRequest) SetType(v string) *ListParametersRequest {
	s.Type = &v
	return s
}

func (s *ListParametersRequest) Validate() error {
	return dara.Validate(s)
}
