// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoveryPlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRecoveryPlanId(v string) *DescribeRecoveryPlanRequest
	GetRecoveryPlanId() *string
}

type DescribeRecoveryPlanRequest struct {
	// The ID of the recovery plan.
	//
	// example:
	//
	// rp-xxxxxxxxxxxxxxxxxx
	RecoveryPlanId *string `json:"RecoveryPlanId,omitempty" xml:"RecoveryPlanId,omitempty"`
}

func (s DescribeRecoveryPlanRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPlanRequest) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPlanRequest) GetRecoveryPlanId() *string {
	return s.RecoveryPlanId
}

func (s *DescribeRecoveryPlanRequest) SetRecoveryPlanId(v string) *DescribeRecoveryPlanRequest {
	s.RecoveryPlanId = &v
	return s
}

func (s *DescribeRecoveryPlanRequest) Validate() error {
	return dara.Validate(s)
}
