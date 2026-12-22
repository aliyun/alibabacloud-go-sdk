// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchCreateDerivedIndexesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommandShrink(v string) *BatchCreateDerivedIndexesShrinkRequest
	GetCommandShrink() *string
	SetOpTenantId(v int64) *BatchCreateDerivedIndexesShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *BatchCreateDerivedIndexesShrinkRequest
	GetOpUserId() *string
	SetProjectId(v int64) *BatchCreateDerivedIndexesShrinkRequest
	GetProjectId() *int64
}

type BatchCreateDerivedIndexesShrinkRequest struct {
	// Required. The JSON object. The following example uses a common atomic metric and a business condition to calculate statistics across the entire table. Example: {"Items":[{"Name":"paid_amount_1d","DisplayName":"Payment amount in the last day","AtomicIndexId":501,"StatPeriodId":601,"Parents":[{"AtomicIndexId":501,"BizConditionId":701}]}]}. Replace the IDs, names, and expressions in the example with actual values.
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
	// The ID of the operator.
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

func (s BatchCreateDerivedIndexesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchCreateDerivedIndexesShrinkRequest) GoString() string {
	return s.String()
}

func (s *BatchCreateDerivedIndexesShrinkRequest) GetCommandShrink() *string {
	return s.CommandShrink
}

func (s *BatchCreateDerivedIndexesShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *BatchCreateDerivedIndexesShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *BatchCreateDerivedIndexesShrinkRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *BatchCreateDerivedIndexesShrinkRequest) SetCommandShrink(v string) *BatchCreateDerivedIndexesShrinkRequest {
	s.CommandShrink = &v
	return s
}

func (s *BatchCreateDerivedIndexesShrinkRequest) SetOpTenantId(v int64) *BatchCreateDerivedIndexesShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *BatchCreateDerivedIndexesShrinkRequest) SetOpUserId(v string) *BatchCreateDerivedIndexesShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *BatchCreateDerivedIndexesShrinkRequest) SetProjectId(v int64) *BatchCreateDerivedIndexesShrinkRequest {
	s.ProjectId = &v
	return s
}

func (s *BatchCreateDerivedIndexesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
