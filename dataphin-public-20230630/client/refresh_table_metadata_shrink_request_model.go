// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshTableMetadataShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *RefreshTableMetadataShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *RefreshTableMetadataShrinkRequest
	GetOpUserId() *string
	SetRefreshCommandShrink(v string) *RefreshTableMetadataShrinkRequest
	GetRefreshCommandShrink() *string
}

type RefreshTableMetadataShrinkRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator user.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Refreshes a single table at a time, which can be used for source tables that are not yet recorded. Specify only one of ProjectName, CatalogName, or BizUnitName based on the table type. If the source table has been deleted, residual records in the asset inventory may be cleared and a response indicating that the table does not exist may be returned.
	//
	// This parameter is required.
	RefreshCommandShrink *string `json:"RefreshCommand,omitempty" xml:"RefreshCommand,omitempty"`
}

func (s RefreshTableMetadataShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshTableMetadataShrinkRequest) GoString() string {
	return s.String()
}

func (s *RefreshTableMetadataShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *RefreshTableMetadataShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *RefreshTableMetadataShrinkRequest) GetRefreshCommandShrink() *string {
	return s.RefreshCommandShrink
}

func (s *RefreshTableMetadataShrinkRequest) SetOpTenantId(v int64) *RefreshTableMetadataShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *RefreshTableMetadataShrinkRequest) SetOpUserId(v string) *RefreshTableMetadataShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *RefreshTableMetadataShrinkRequest) SetRefreshCommandShrink(v string) *RefreshTableMetadataShrinkRequest {
	s.RefreshCommandShrink = &v
	return s
}

func (s *RefreshTableMetadataShrinkRequest) Validate() error {
	return dara.Validate(s)
}
