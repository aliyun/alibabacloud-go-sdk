// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetModuleStatus(v int32) *DescribeProtectionModuleStatusResponseBody
	GetModuleStatus() *int32
	SetRequestId(v string) *DescribeProtectionModuleStatusResponseBody
	GetRequestId() *string
}

type DescribeProtectionModuleStatusResponseBody struct {
	// The enabling status of the protection feature module. Valid values:
	//
	// - **0**: The feature module is disabled.
	//
	// - **1**: The feature module is enabled.
	//
	// example:
	//
	// 1
	ModuleStatus *int32 `json:"ModuleStatus,omitempty" xml:"ModuleStatus,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19160D5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeProtectionModuleStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleStatusResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleStatusResponseBody) GetModuleStatus() *int32 {
	return s.ModuleStatus
}

func (s *DescribeProtectionModuleStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeProtectionModuleStatusResponseBody) SetModuleStatus(v int32) *DescribeProtectionModuleStatusResponseBody {
	s.ModuleStatus = &v
	return s
}

func (s *DescribeProtectionModuleStatusResponseBody) SetRequestId(v string) *DescribeProtectionModuleStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeProtectionModuleStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
