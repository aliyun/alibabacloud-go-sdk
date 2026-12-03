// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteRecoveryPlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRecoveryPlanId(v string) *DeleteRecoveryPlanRequest
	GetRecoveryPlanId() *string
}

type DeleteRecoveryPlanRequest struct {
	// The recovery plan ID.
	//
	// example:
	//
	// rp-xxxxxxxxxxxxxxxx
	RecoveryPlanId *string `json:"RecoveryPlanId,omitempty" xml:"RecoveryPlanId,omitempty"`
}

func (s DeleteRecoveryPlanRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteRecoveryPlanRequest) GoString() string {
	return s.String()
}

func (s *DeleteRecoveryPlanRequest) GetRecoveryPlanId() *string {
	return s.RecoveryPlanId
}

func (s *DeleteRecoveryPlanRequest) SetRecoveryPlanId(v string) *DeleteRecoveryPlanRequest {
	s.RecoveryPlanId = &v
	return s
}

func (s *DeleteRecoveryPlanRequest) Validate() error {
	return dara.Validate(s)
}
