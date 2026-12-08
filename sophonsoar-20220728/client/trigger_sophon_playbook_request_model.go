// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerSophonPlaybookRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *TriggerSophonPlaybookRequest
	GetClientToken() *string
	SetCommandName(v string) *TriggerSophonPlaybookRequest
	GetCommandName() *string
	SetInputParams(v string) *TriggerSophonPlaybookRequest
	GetInputParams() *string
	SetSophonTaskId(v string) *TriggerSophonPlaybookRequest
	GetSophonTaskId() *string
	SetTriggerType(v string) *TriggerSophonPlaybookRequest
	GetTriggerType() *string
	SetUuid(v string) *TriggerSophonPlaybookRequest
	GetUuid() *string
}

type TriggerSophonPlaybookRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426614174000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The name of the command to trigger.
	//
	// >You can call the [DescribeSophonCommands](~~DescribeSophonCommands~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// waf_process_command
	CommandName *string `json:"CommandName,omitempty" xml:"CommandName,omitempty"`
	// The input parameters for triggering the command or playbook.
	//
	// This parameter is required.
	//
	// example:
	//
	// {
	//
	//     "param1": "xx.xx.xx.xx",
	//
	//     "param2": "7d"
	//
	// }
	InputParams *string `json:"InputParams,omitempty" xml:"InputParams,omitempty"`
	// The custom ID of the business. If you do not specify this parameter when triggering a playbook, a random ID is generated for troubleshooting.
	//
	// example:
	//
	// f916b93e-e814-459f-9662-xxxxxxxxxx
	SophonTaskId *string `json:"SophonTaskId,omitempty" xml:"SophonTaskId,omitempty"`
	// The trigger type. Valid values:
	//
	// - **command**: Triggers a command task.
	//
	// - **playbook**: Triggers a playbook task.
	//
	// example:
	//
	// playbook
	TriggerType *string `json:"TriggerType,omitempty" xml:"TriggerType,omitempty"`
	// The UUID of the playbook.
	//
	// >You can call the [DescribePlaybooks](~~DescribePlaybooks~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// f916b93e-e814-459f-9662-xxxxxxxxxx
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s TriggerSophonPlaybookRequest) String() string {
	return dara.Prettify(s)
}

func (s TriggerSophonPlaybookRequest) GoString() string {
	return s.String()
}

func (s *TriggerSophonPlaybookRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *TriggerSophonPlaybookRequest) GetCommandName() *string {
	return s.CommandName
}

func (s *TriggerSophonPlaybookRequest) GetInputParams() *string {
	return s.InputParams
}

func (s *TriggerSophonPlaybookRequest) GetSophonTaskId() *string {
	return s.SophonTaskId
}

func (s *TriggerSophonPlaybookRequest) GetTriggerType() *string {
	return s.TriggerType
}

func (s *TriggerSophonPlaybookRequest) GetUuid() *string {
	return s.Uuid
}

func (s *TriggerSophonPlaybookRequest) SetClientToken(v string) *TriggerSophonPlaybookRequest {
	s.ClientToken = &v
	return s
}

func (s *TriggerSophonPlaybookRequest) SetCommandName(v string) *TriggerSophonPlaybookRequest {
	s.CommandName = &v
	return s
}

func (s *TriggerSophonPlaybookRequest) SetInputParams(v string) *TriggerSophonPlaybookRequest {
	s.InputParams = &v
	return s
}

func (s *TriggerSophonPlaybookRequest) SetSophonTaskId(v string) *TriggerSophonPlaybookRequest {
	s.SophonTaskId = &v
	return s
}

func (s *TriggerSophonPlaybookRequest) SetTriggerType(v string) *TriggerSophonPlaybookRequest {
	s.TriggerType = &v
	return s
}

func (s *TriggerSophonPlaybookRequest) SetUuid(v string) *TriggerSophonPlaybookRequest {
	s.Uuid = &v
	return s
}

func (s *TriggerSophonPlaybookRequest) Validate() error {
	return dara.Validate(s)
}
