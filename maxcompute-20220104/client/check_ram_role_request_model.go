// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckRamRoleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheck(v string) *CheckRamRoleRequest
	GetCheck() *string
}

type CheckRamRoleRequest struct {
	// The check mode flag. Pass this query parameter to select the role check operation.
	//
	// example:
	//
	// NoUse
	Check *string `json:"check,omitempty" xml:"check,omitempty"`
}

func (s CheckRamRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckRamRoleRequest) GoString() string {
	return s.String()
}

func (s *CheckRamRoleRequest) GetCheck() *string {
	return s.Check
}

func (s *CheckRamRoleRequest) SetCheck(v string) *CheckRamRoleRequest {
	s.Check = &v
	return s
}

func (s *CheckRamRoleRequest) Validate() error {
	return dara.Validate(s)
}
