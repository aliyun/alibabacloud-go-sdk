// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckDcdSupportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *CheckDcdSupportRequest
	GetRegionId() *string
}

type CheckDcdSupportRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CheckDcdSupportRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckDcdSupportRequest) GoString() string {
	return s.String()
}

func (s *CheckDcdSupportRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CheckDcdSupportRequest) SetRegionId(v string) *CheckDcdSupportRequest {
	s.RegionId = &v
	return s
}

func (s *CheckDcdSupportRequest) Validate() error {
	return dara.Validate(s)
}
