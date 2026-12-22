// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeProtectionModuleModeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMode(v int32) *DescribeProtectionModuleModeResponseBody
	GetMode() *int32
	SetRequestId(v string) *DescribeProtectionModuleModeResponseBody
	GetRequestId() *string
}

type DescribeProtectionModuleModeResponseBody struct {
	// The current protection pattern used by the protection module. The valid values and meanings of this parameter vary based on the **DefenseType*	- request parameter.
	//
	// - If **DefenseType*	- is set to **waf*	- (the rule protection engine), valid values of **Mode**:
	//
	//     - **0**: Block Mode.
	//
	//     - **1**: alert mode.
	//
	// - If **DefenseType*	- is set to **dld*	- (the deep learning engine), valid values of **Mode**:
	//
	//     - **0**: alert mode.
	//
	//     - **1**: Block Mode.
	//
	// - If **DefenseType*	- is set to **ac_cc*	- (HTTP flood protection), valid values of **Mode**:
	//
	//     - **0**: protection mode.
	//
	//     - **1**: protection-emergency mode.
	//
	// - If **DefenseType*	- is set to **antifraud*	- (data risk control), valid values of **Mode**:
	//
	//     - **0**: alert mode.
	//
	//     - **1**: Block Mode.
	//
	//     - **2**: strict Block Mode.
	//
	// - If **DefenseType*	- is set to **normalized*	- (proactive defense), valid values of **Mode**:
	//
	//     - **0**: alert mode.
	//
	//     - **1**: Block Mode.
	//
	// example:
	//
	// 0
	Mode *int32 `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// DE14845A-F46F-59BE-B8F7-6ED7A787D213
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeProtectionModuleModeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeProtectionModuleModeResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeProtectionModuleModeResponseBody) GetMode() *int32 {
	return s.Mode
}

func (s *DescribeProtectionModuleModeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeProtectionModuleModeResponseBody) SetMode(v int32) *DescribeProtectionModuleModeResponseBody {
	s.Mode = &v
	return s
}

func (s *DescribeProtectionModuleModeResponseBody) SetRequestId(v string) *DescribeProtectionModuleModeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeProtectionModuleModeResponseBody) Validate() error {
	return dara.Validate(s)
}
