// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRecoveryPlanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *CreateRecoveryPlanRequest
	GetContent() *string
	SetDirection(v string) *CreateRecoveryPlanRequest
	GetDirection() *string
	SetName(v string) *CreateRecoveryPlanRequest
	GetName() *string
	SetSitePairId(v string) *CreateRecoveryPlanRequest
	GetSitePairId() *string
}

type CreateRecoveryPlanRequest struct {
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
	// The name of the recovery plan.
	//
	// example:
	//
	// test1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The site pair ID.
	//
	// example:
	//
	// s-xxxxxxxxxxxxxxxxxx
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s CreateRecoveryPlanRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRecoveryPlanRequest) GoString() string {
	return s.String()
}

func (s *CreateRecoveryPlanRequest) GetContent() *string {
	return s.Content
}

func (s *CreateRecoveryPlanRequest) GetDirection() *string {
	return s.Direction
}

func (s *CreateRecoveryPlanRequest) GetName() *string {
	return s.Name
}

func (s *CreateRecoveryPlanRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *CreateRecoveryPlanRequest) SetContent(v string) *CreateRecoveryPlanRequest {
	s.Content = &v
	return s
}

func (s *CreateRecoveryPlanRequest) SetDirection(v string) *CreateRecoveryPlanRequest {
	s.Direction = &v
	return s
}

func (s *CreateRecoveryPlanRequest) SetName(v string) *CreateRecoveryPlanRequest {
	s.Name = &v
	return s
}

func (s *CreateRecoveryPlanRequest) SetSitePairId(v string) *CreateRecoveryPlanRequest {
	s.SitePairId = &v
	return s
}

func (s *CreateRecoveryPlanRequest) Validate() error {
	return dara.Validate(s)
}
