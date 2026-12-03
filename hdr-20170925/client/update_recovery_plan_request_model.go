// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateRecoveryPlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *UpdateRecoveryPlanRequest
	GetContent() *string
	SetName(v string) *UpdateRecoveryPlanRequest
	GetName() *string
	SetRecoveryPlanId(v string) *UpdateRecoveryPlanRequest
	GetRecoveryPlanId() *string
}

type UpdateRecoveryPlanRequest struct {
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
	// The name of the recovery plan.
	//
	// example:
	//
	// test-1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the recovery plan.
	//
	// example:
	//
	// rp-xxxxxxxxxxxxxxxx
	RecoveryPlanId *string `json:"RecoveryPlanId,omitempty" xml:"RecoveryPlanId,omitempty"`
}

func (s UpdateRecoveryPlanRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateRecoveryPlanRequest) GoString() string {
	return s.String()
}

func (s *UpdateRecoveryPlanRequest) GetContent() *string {
	return s.Content
}

func (s *UpdateRecoveryPlanRequest) GetName() *string {
	return s.Name
}

func (s *UpdateRecoveryPlanRequest) GetRecoveryPlanId() *string {
	return s.RecoveryPlanId
}

func (s *UpdateRecoveryPlanRequest) SetContent(v string) *UpdateRecoveryPlanRequest {
	s.Content = &v
	return s
}

func (s *UpdateRecoveryPlanRequest) SetName(v string) *UpdateRecoveryPlanRequest {
	s.Name = &v
	return s
}

func (s *UpdateRecoveryPlanRequest) SetRecoveryPlanId(v string) *UpdateRecoveryPlanRequest {
	s.RecoveryPlanId = &v
	return s
}

func (s *UpdateRecoveryPlanRequest) Validate() error {
	return dara.Validate(s)
}
