// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDerivedIndexOptionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAtomicIndexId(v int64) *GetDerivedIndexOptionsRequest
	GetAtomicIndexId() *int64
	SetOpTenantId(v int64) *GetDerivedIndexOptionsRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *GetDerivedIndexOptionsRequest
	GetOpUserId() *string
	SetProjectId(v int64) *GetDerivedIndexOptionsRequest
	GetProjectId() *int64
	SetStatPeriodId(v int64) *GetDerivedIndexOptionsRequest
	GetStatPeriodId() *int64
}

type GetDerivedIndexOptionsRequest struct {
	// Required. The ID of a native or derived atomic metric that has been submitted and to which you have view permissions. Use the same AtomicIndexId as the one used for creating the derived metric.
	//
	// This parameter is required.
	//
	// example:
	//
	// 223528
	AtomicIndexId *int64 `json:"AtomicIndexId,omitempty" xml:"AtomicIndexId,omitempty"`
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
	// Required. The positive integer ID of the target project. In basic mode, operations are performed in the production environment. In standard mode, operations are performed in the development environment. You do not need to pass the Env parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 7308813864180736
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// Required. The statistical period ID obtained from Data.Items[].StatPeriodId in the ListStatPeriods response. Select a daily, hourly, or minute-level period. Do not pass the period name or timeliness code.
	//
	// This parameter is required.
	//
	// example:
	//
	// 120024
	StatPeriodId *int64 `json:"StatPeriodId,omitempty" xml:"StatPeriodId,omitempty"`
}

func (s GetDerivedIndexOptionsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDerivedIndexOptionsRequest) GoString() string {
	return s.String()
}

func (s *GetDerivedIndexOptionsRequest) GetAtomicIndexId() *int64 {
	return s.AtomicIndexId
}

func (s *GetDerivedIndexOptionsRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *GetDerivedIndexOptionsRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *GetDerivedIndexOptionsRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *GetDerivedIndexOptionsRequest) GetStatPeriodId() *int64 {
	return s.StatPeriodId
}

func (s *GetDerivedIndexOptionsRequest) SetAtomicIndexId(v int64) *GetDerivedIndexOptionsRequest {
	s.AtomicIndexId = &v
	return s
}

func (s *GetDerivedIndexOptionsRequest) SetOpTenantId(v int64) *GetDerivedIndexOptionsRequest {
	s.OpTenantId = &v
	return s
}

func (s *GetDerivedIndexOptionsRequest) SetOpUserId(v string) *GetDerivedIndexOptionsRequest {
	s.OpUserId = &v
	return s
}

func (s *GetDerivedIndexOptionsRequest) SetProjectId(v int64) *GetDerivedIndexOptionsRequest {
	s.ProjectId = &v
	return s
}

func (s *GetDerivedIndexOptionsRequest) SetStatPeriodId(v int64) *GetDerivedIndexOptionsRequest {
	s.StatPeriodId = &v
	return s
}

func (s *GetDerivedIndexOptionsRequest) Validate() error {
	return dara.Validate(s)
}
