// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoveryPlanResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeRecoveryPlanResponseBody
	GetCode() *string
	SetContent(v string) *DescribeRecoveryPlanResponseBody
	GetContent() *string
	SetDirection(v string) *DescribeRecoveryPlanResponseBody
	GetDirection() *string
	SetMessage(v string) *DescribeRecoveryPlanResponseBody
	GetMessage() *string
	SetName(v string) *DescribeRecoveryPlanResponseBody
	GetName() *string
	SetRecoveryPlanId(v string) *DescribeRecoveryPlanResponseBody
	GetRecoveryPlanId() *string
	SetRequestId(v string) *DescribeRecoveryPlanResponseBody
	GetRequestId() *string
	SetStatus(v string) *DescribeRecoveryPlanResponseBody
	GetStatus() *string
	SetSuccess(v bool) *DescribeRecoveryPlanResponseBody
	GetSuccess() *bool
}

type DescribeRecoveryPlanResponseBody struct {
	// The return code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The details of the recovery plan.
	//
	// example:
	//
	// {
	//
	//     "groups": [
	//
	//         {
	//
	//             "name": "Group-1",
	//
	//             "id": "Group-1",
	//
	//             "servers": [
	//
	//                 {
	//
	//                     "name": "sr-xxxxxxxxxxxxxxxxxx",
	//
	//                     "serverId": "sr-xxxxxxxxxxxxxxxxxx",
	//
	//                     "testFailoverAction": {
	//
	//                         "eipAddressId": "",
	//
	//                         "recoveryPostScriptContent": "",
	//
	//                         "recoveryPostScriptType": "POWERSHELL",
	//
	//                         "recoveryInstanceName": "HDR_Recovery-sr-xxxxxxxxxxxxxxxxxx-tfo",
	//
	//                         "recoveryCpu": 2,
	//
	//                         "recoveryMemory": 4294967296,
	//
	//                         "recoveryUseEssd": false,
	//
	//                         "recoveryUseSsd": false,
	//
	//                         "recoveryReserveIp": false,
	//
	//                         "recoveryUseDhcp": true,
	//
	//                         "recoveryIpAddress": "",
	//
	//                         "recoveryNetwork": "vsw-xxxxxxxxxxxxxxxxxx"
	//
	//                     },
	//
	//                     "testCleanupAction": {},
	//
	//                     "changeRecoveryPointAction": {
	//
	//                         "eipAddressId": "",
	//
	//                         "recoveryPostScriptContent": "",
	//
	//                         "recoveryPostScriptType": "POWERSHELL",
	//
	//                         "recoveryInstanceName": "HDR_Recovery-sr-xxxxxxxxxxxxxxxxxx-cpr",
	//
	//                         "recoveryCpu": 2,
	//
	//                         "recoveryMemory": 4294967296,
	//
	//                         "recoveryUseEssd": false,
	//
	//                         "recoveryUseSsd": false,
	//
	//                         "recoveryReserveIp": false,
	//
	//                         "recoveryUseDhcp": true,
	//
	//                         "recoveryIpAddress": "",
	//
	//                         "recoveryNetwork": "vsw-xxxxxxxxxxxxxxxxxx"
	//
	//                     },
	//
	//                     "forcedFailoverAction": {
	//
	//                         "eipAddressId": "",
	//
	//                         "recoveryPostScriptContent": "",
	//
	//                         "recoveryPostScriptType": "POWERSHELL",
	//
	//                         "recoveryInstanceName": "HDR_Recovery-sr-xxxxxxxxxxxxxxxxxx-ffo",
	//
	//                         "recoveryCpu": 2,
	//
	//                         "recoveryMemory": 4294967296,
	//
	//                         "recoveryUseEssd": false,
	//
	//                         "recoveryUseSsd": false,
	//
	//                         "recoveryReserveIp": false,
	//
	//                         "recoveryUseDhcp": true,
	//
	//                         "recoveryIpAddress": "",
	//
	//                         "recoveryNetwork": "vsw-xxxxxxxxxxxxxxxxxx"
	//
	//                     }
	//
	//                 }
	//
	//             ]
	//
	//         }
	//
	//     ]
	//
	// }
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The direction of the recovery plan. Valid value: **forward**.
	//
	// example:
	//
	// forward
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The name of the recovery plan.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the recovery plan.
	//
	// example:
	//
	// rp-xxxxxxxxxxxxxxxxxx
	RecoveryPlanId *string `json:"RecoveryPlanId,omitempty" xml:"RecoveryPlanId,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 6F3884EC-AECB-52EF-AFE3-BC13A9688DEB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the recovery plan. Valid values:
	//
	// - **creating**: Creating.
	//
	// - **updating**: Updating.
	//
	// - **deleting**: Deleting.
	//
	// - **failed**: Failed.
	//
	// - **init**: Initialized.
	//
	// - **running**: Running.
	//
	// example:
	//
	// init
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeRecoveryPlanResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPlanResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPlanResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeRecoveryPlanResponseBody) GetContent() *string {
	return s.Content
}

func (s *DescribeRecoveryPlanResponseBody) GetDirection() *string {
	return s.Direction
}

func (s *DescribeRecoveryPlanResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeRecoveryPlanResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeRecoveryPlanResponseBody) GetRecoveryPlanId() *string {
	return s.RecoveryPlanId
}

func (s *DescribeRecoveryPlanResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeRecoveryPlanResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeRecoveryPlanResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeRecoveryPlanResponseBody) SetCode(v string) *DescribeRecoveryPlanResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeRecoveryPlanResponseBody) SetContent(v string) *DescribeRecoveryPlanResponseBody {
	s.Content = &v
	return s
}

func (s *DescribeRecoveryPlanResponseBody) SetDirection(v string) *DescribeRecoveryPlanResponseBody {
	s.Direction = &v
	return s
}

func (s *DescribeRecoveryPlanResponseBody) SetMessage(v string) *DescribeRecoveryPlanResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeRecoveryPlanResponseBody) SetName(v string) *DescribeRecoveryPlanResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeRecoveryPlanResponseBody) SetRecoveryPlanId(v string) *DescribeRecoveryPlanResponseBody {
	s.RecoveryPlanId = &v
	return s
}

func (s *DescribeRecoveryPlanResponseBody) SetRequestId(v string) *DescribeRecoveryPlanResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeRecoveryPlanResponseBody) SetStatus(v string) *DescribeRecoveryPlanResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeRecoveryPlanResponseBody) SetSuccess(v bool) *DescribeRecoveryPlanResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeRecoveryPlanResponseBody) Validate() error {
	return dara.Validate(s)
}
