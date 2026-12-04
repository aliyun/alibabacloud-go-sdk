// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckRamRoleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v bool) *CheckRamRoleResponseBody
	GetData() *bool
	SetRequestId(v string) *CheckRamRoleResponseBody
	GetRequestId() *string
}

type CheckRamRoleResponseBody struct {
	// The check result. A value of true indicates that MaxCompute can assume the specified role. A value of false indicates that MaxCompute cannot assume the role.
	Data *bool `json:"data,omitempty" xml:"data,omitempty"`
	// The ID of the request. You can use the request ID to query request logs and troubleshoot issues.
	//
	// example:
	//
	// A9E5C7F4-42AC-4FFA-9019-B6B2B57983EF
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CheckRamRoleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckRamRoleResponseBody) GoString() string {
	return s.String()
}

func (s *CheckRamRoleResponseBody) GetData() *bool {
	return s.Data
}

func (s *CheckRamRoleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckRamRoleResponseBody) SetData(v bool) *CheckRamRoleResponseBody {
	s.Data = &v
	return s
}

func (s *CheckRamRoleResponseBody) SetRequestId(v string) *CheckRamRoleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckRamRoleResponseBody) Validate() error {
	return dara.Validate(s)
}
