// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDisasterRecoveryAzRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegion(v string) *ListDisasterRecoveryAzRequest
	GetRegion() *string
}

type ListDisasterRecoveryAzRequest struct {
	// The region ID used when querying the compute quotas of the project. If omitted, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
}

func (s ListDisasterRecoveryAzRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDisasterRecoveryAzRequest) GoString() string {
	return s.String()
}

func (s *ListDisasterRecoveryAzRequest) GetRegion() *string {
	return s.Region
}

func (s *ListDisasterRecoveryAzRequest) SetRegion(v string) *ListDisasterRecoveryAzRequest {
	s.Region = &v
	return s
}

func (s *ListDisasterRecoveryAzRequest) Validate() error {
	return dara.Validate(s)
}
