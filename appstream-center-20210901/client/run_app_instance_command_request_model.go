// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunAppInstanceCommandRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppInstanceGroupId(v string) *RunAppInstanceCommandRequest
	GetAppInstanceGroupId() *string
	SetAppInstanceGroupIds(v []*string) *RunAppInstanceCommandRequest
	GetAppInstanceGroupIds() []*string
	SetAppInstancePersistentId(v string) *RunAppInstanceCommandRequest
	GetAppInstancePersistentId() *string
	SetAppInstancePersistentIds(v []*string) *RunAppInstanceCommandRequest
	GetAppInstancePersistentIds() []*string
	SetCommandContent(v string) *RunAppInstanceCommandRequest
	GetCommandContent() *string
	SetCommandParam(v string) *RunAppInstanceCommandRequest
	GetCommandParam() *string
	SetCommandType(v string) *RunAppInstanceCommandRequest
	GetCommandType() *string
	SetDescription(v string) *RunAppInstanceCommandRequest
	GetDescription() *string
	SetProductType(v string) *RunAppInstanceCommandRequest
	GetProductType() *string
	SetRunScriptType(v string) *RunAppInstanceCommandRequest
	GetRunScriptType() *string
	SetTimeout(v int64) *RunAppInstanceCommandRequest
	GetTimeout() *int64
}

type RunAppInstanceCommandRequest struct {
	// The ID of the delivery group, used to execute commands within a single delivery group. You can call [ListAppInstanceGroup](~~ListAppInstanceGroup~~) to obtain it. This parameter must be specified if AppInstanceGroupIds is not specified. Otherwise, a parameter error is returned. This parameter does not take effect if AppInstanceGroupIds is specified at the same time.
	//
	// example:
	//
	// aig-9ciijz60n4xsv****
	AppInstanceGroupId *string `json:"AppInstanceGroupId,omitempty" xml:"AppInstanceGroupId,omitempty"`
	// The list of delivery group IDs, used to issue commands in batches to multiple delivery groups in the same region. The command is executed on all persistent sessions in each delivery group in the list, and only one command execution ID is returned. A maximum of 100 delivery group IDs are supported, and duplicate IDs are deduplicated. All delivery groups must belong to the same region. Otherwise, InvalidRegion.NotMatch is returned. If any delivery group does not exist, InvalidAppInstanceGroup.NotFound is returned. When this parameter is specified, AppInstanceGroupId and AppInstancePersistentIds do not take effect.
	AppInstanceGroupIds []*string `json:"AppInstanceGroupIds,omitempty" xml:"AppInstanceGroupIds,omitempty" type:"Repeated"`
	// The ID of the persistent session, used to select a single persistent session in the delivery group specified by AppInstanceGroupId to execute the command. The session must belong to the specified delivery group. Otherwise, an error is returned.
	//
	// example:
	//
	// p-0cc7s3mw2fg4j****
	AppInstancePersistentId *string `json:"AppInstancePersistentId,omitempty" xml:"AppInstancePersistentId,omitempty"`
	// The list of persistent session IDs, used to select multiple persistent sessions in the delivery group specified by AppInstanceGroupId to execute commands. A maximum of 100 IDs are supported. This parameter does not take effect when AppInstanceGroupIds is specified, and the command is executed on all persistent sessions in each delivery group.
	AppInstancePersistentIds []*string `json:"AppInstancePersistentIds,omitempty" xml:"AppInstancePersistentIds,omitempty" type:"Repeated"`
	// The command content, which is the script content executed in the session. It must match the script type specified by RunScriptType.
	//
	// This parameter is required.
	//
	// example:
	//
	// echo hello
	CommandContent *string `json:"CommandContent,omitempty" xml:"CommandContent,omitempty"`
	// The command parameters, which are passed through to the session execution environment along with the command content. Whether to pass them and the specific format depend on the command content. You can leave it empty if it is not required.
	//
	// example:
	//
	// {"name":"value"}
	CommandParam *string `json:"CommandParam,omitempty" xml:"CommandParam,omitempty"`
	// The command type. Currently, only CloudAssistantCmd (Cloud Assistant command) is supported. Passing other values returns a parameter error.
	//
	// This parameter is required.
	//
	// example:
	//
	// CloudAssistantCmd
	CommandType *string `json:"CommandType,omitempty" xml:"CommandType,omitempty"`
	// The command description, used to describe the purpose of the issued command for subsequent identification.
	//
	// example:
	//
	// Clean up temporary files
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The product type. Currently, only WuyingServer (WUYING Workspace) is supported. Passing other values returns a parameter error.
	//
	// This parameter is required.
	//
	// example:
	//
	// WuyingServer
	ProductType *string `json:"ProductType,omitempty" xml:"ProductType,omitempty"`
	// The type of the script to execute. Valid values:
	//
	// - RunBatScript: bat script
	//
	// - RunPowerShellScript: PowerShell script
	//
	// - RunShellScript: Shell script
	//
	// - RunAIAgentScript: AI Agent script
	//
	// example:
	//
	// RunShellScript
	RunScriptType *string `json:"RunScriptType,omitempty" xml:"RunScriptType,omitempty"`
	// The timeout period for command execution, in seconds. If you do not specify this parameter, the default value is 60 seconds.
	//
	// example:
	//
	// 60
	Timeout *int64 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
}

func (s RunAppInstanceCommandRequest) String() string {
	return dara.Prettify(s)
}

func (s RunAppInstanceCommandRequest) GoString() string {
	return s.String()
}

func (s *RunAppInstanceCommandRequest) GetAppInstanceGroupId() *string {
	return s.AppInstanceGroupId
}

func (s *RunAppInstanceCommandRequest) GetAppInstanceGroupIds() []*string {
	return s.AppInstanceGroupIds
}

func (s *RunAppInstanceCommandRequest) GetAppInstancePersistentId() *string {
	return s.AppInstancePersistentId
}

func (s *RunAppInstanceCommandRequest) GetAppInstancePersistentIds() []*string {
	return s.AppInstancePersistentIds
}

func (s *RunAppInstanceCommandRequest) GetCommandContent() *string {
	return s.CommandContent
}

func (s *RunAppInstanceCommandRequest) GetCommandParam() *string {
	return s.CommandParam
}

func (s *RunAppInstanceCommandRequest) GetCommandType() *string {
	return s.CommandType
}

func (s *RunAppInstanceCommandRequest) GetDescription() *string {
	return s.Description
}

func (s *RunAppInstanceCommandRequest) GetProductType() *string {
	return s.ProductType
}

func (s *RunAppInstanceCommandRequest) GetRunScriptType() *string {
	return s.RunScriptType
}

func (s *RunAppInstanceCommandRequest) GetTimeout() *int64 {
	return s.Timeout
}

func (s *RunAppInstanceCommandRequest) SetAppInstanceGroupId(v string) *RunAppInstanceCommandRequest {
	s.AppInstanceGroupId = &v
	return s
}

func (s *RunAppInstanceCommandRequest) SetAppInstanceGroupIds(v []*string) *RunAppInstanceCommandRequest {
	s.AppInstanceGroupIds = v
	return s
}

func (s *RunAppInstanceCommandRequest) SetAppInstancePersistentId(v string) *RunAppInstanceCommandRequest {
	s.AppInstancePersistentId = &v
	return s
}

func (s *RunAppInstanceCommandRequest) SetAppInstancePersistentIds(v []*string) *RunAppInstanceCommandRequest {
	s.AppInstancePersistentIds = v
	return s
}

func (s *RunAppInstanceCommandRequest) SetCommandContent(v string) *RunAppInstanceCommandRequest {
	s.CommandContent = &v
	return s
}

func (s *RunAppInstanceCommandRequest) SetCommandParam(v string) *RunAppInstanceCommandRequest {
	s.CommandParam = &v
	return s
}

func (s *RunAppInstanceCommandRequest) SetCommandType(v string) *RunAppInstanceCommandRequest {
	s.CommandType = &v
	return s
}

func (s *RunAppInstanceCommandRequest) SetDescription(v string) *RunAppInstanceCommandRequest {
	s.Description = &v
	return s
}

func (s *RunAppInstanceCommandRequest) SetProductType(v string) *RunAppInstanceCommandRequest {
	s.ProductType = &v
	return s
}

func (s *RunAppInstanceCommandRequest) SetRunScriptType(v string) *RunAppInstanceCommandRequest {
	s.RunScriptType = &v
	return s
}

func (s *RunAppInstanceCommandRequest) SetTimeout(v int64) *RunAppInstanceCommandRequest {
	s.Timeout = &v
	return s
}

func (s *RunAppInstanceCommandRequest) Validate() error {
	return dara.Validate(s)
}
