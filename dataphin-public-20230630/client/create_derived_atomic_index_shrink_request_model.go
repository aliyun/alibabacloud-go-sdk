// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDerivedAtomicIndexShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *CreateDerivedAtomicIndexShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *CreateDerivedAtomicIndexShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *CreateDerivedAtomicIndexShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *CreateDerivedAtomicIndexShrinkRequest
	GetProjectId() *int64
}

type CreateDerivedAtomicIndexShrinkRequest struct {
	// Required. Pass a JSON object. Example: {"Name":"avg_payment","DisplayName":"Average payment amount","DataType":"DOUBLE","DataDomainId":401,"Expression":"pay_amount / pay_order_count"}. Replace the IDs, names, and expressions in the example with actual values.
	//
	// This parameter is required.
	CommandShrink *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The operator user ID.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// Required. The positive integer ID of the target project. In Basic mode, operations are performed in the production environment. In Standard mode, operations are performed in the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s CreateDerivedAtomicIndexShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDerivedAtomicIndexShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateDerivedAtomicIndexShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *CreateDerivedAtomicIndexShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *CreateDerivedAtomicIndexShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *CreateDerivedAtomicIndexShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *CreateDerivedAtomicIndexShrinkRequest) SetCommandShrink(v string) *CreateDerivedAtomicIndexShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *CreateDerivedAtomicIndexShrinkRequest) SetOpTenantId(v int64) *CreateDerivedAtomicIndexShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *CreateDerivedAtomicIndexShrinkRequest) SetOpUserId(v string) *CreateDerivedAtomicIndexShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *CreateDerivedAtomicIndexShrinkRequest) SetProjectId(v int64) *CreateDerivedAtomicIndexShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *CreateDerivedAtomicIndexShrinkRequest) Validate() error {
	return dara.Validate(s)
}
