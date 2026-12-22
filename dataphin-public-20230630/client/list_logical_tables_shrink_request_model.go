// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLogicalTablesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *ListLogicalTablesShrinkRequest
	GetEnv() *string
	SetOpTenantId(v int64) *ListLogicalTablesShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *ListLogicalTablesShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *ListLogicalTablesShrinkRequest
	GetProjectId() *int64
	SetQueryShrink(v string) *ListLogicalTablesShrinkRequest
	GetQueryShrink() *string
}

type ListLogicalTablesShrinkRequest struct {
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
	QueryShrink *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s ListLogicalTablesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLogicalTablesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListLogicalTablesShrinkRequest) GetEnv() *string {
	return s.Env
}

func (s *ListLogicalTablesShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *ListLogicalTablesShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *ListLogicalTablesShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListLogicalTablesShrinkRequest) GetQueryShrink() *string {
	return s.QueryShrink
}

func (s *ListLogicalTablesShrinkRequest) SetEnv(v string) *ListLogicalTablesShrinkRequest {
	s.Env = &v
	return s
}

func (s *ListLogicalTablesShrinkRequest) SetOpTenantId(v int64) *ListLogicalTablesShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *ListLogicalTablesShrinkRequest) SetOpUserId(v string) *ListLogicalTablesShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *ListLogicalTablesShrinkRequest) SetProjectId(v int64) *ListLogicalTablesShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *ListLogicalTablesShrinkRequest) SetQueryShrink(v string) *ListLogicalTablesShrinkRequest {
	s.QueryShrink = &v
	return s
}

func (s *ListLogicalTablesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
