// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSelectionKeyByTypeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessType(v string) *UpdateSelectionKeyByTypeRequest
	GetBusinessType() *string
	SetClientToken(v string) *UpdateSelectionKeyByTypeRequest
	GetClientToken() *string
	SetDryRun(v bool) *UpdateSelectionKeyByTypeRequest
	GetDryRun() *bool
	SetResourceDirectoryAccountId(v int64) *UpdateSelectionKeyByTypeRequest
	GetResourceDirectoryAccountId() *int64
	SetSelectionKey(v string) *UpdateSelectionKeyByTypeRequest
	GetSelectionKey() *string
}

type UpdateSelectionKeyByTypeRequest struct {
	// The business type for asset selection. Valid values:
	//
	// - **VIRUS_SCAN_CYCLE_CONFIG**: Virus scan configuration.
	//
	// - **VIRUS_SCAN_ONCE_TASK**: One-time virus scan task.
	//
	// - **AGENTLESS_MALICIOUS_WHITE_LIST_[ID]**: Agentless detection alert whitelist rule.
	//
	// - **AGENTLESS_VUL_WHITE_LIST_[ID]**: Agentless detection vulnerability whitelist rule.
	//
	// - **FILE_PROTECT_RULE_SWITCH_TYPE_[ID]**: Core file protection.
	//
	// example:
	//
	// VIRUS_SCAN_CYCLE_CONFIG
	BusinessType *string `json:"BusinessType,omitempty" xml:"BusinessType,omitempty"`
	// The client token used to ensure request idempotence. Different requests must use different tokens. The token supports only ASCII characters and can be up to 64 characters in length.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run. Valid values:
	//
	// - true: Performs a dry run without executing the actual operation.
	//
	// - false: Executes the actual operation.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The unique identifier for the current asset selection.
	//
	// example:
	//
	// 614d179e-4776-4939-a04a-d842ce64****
	SelectionKey *string `json:"SelectionKey,omitempty" xml:"SelectionKey,omitempty"`
}

func (s UpdateSelectionKeyByTypeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSelectionKeyByTypeRequest) GoString() string {
	return s.String()
}

func (s *UpdateSelectionKeyByTypeRequest) GetBusinessType() *string {
	return s.BusinessType
}

func (s *UpdateSelectionKeyByTypeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateSelectionKeyByTypeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateSelectionKeyByTypeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateSelectionKeyByTypeRequest) GetSelectionKey() *string {
	return s.SelectionKey
}

func (s *UpdateSelectionKeyByTypeRequest) SetBusinessType(v string) *UpdateSelectionKeyByTypeRequest {
	s.BusinessType = &v
	return s
}

func (s *UpdateSelectionKeyByTypeRequest) SetClientToken(v string) *UpdateSelectionKeyByTypeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateSelectionKeyByTypeRequest) SetDryRun(v bool) *UpdateSelectionKeyByTypeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateSelectionKeyByTypeRequest) SetResourceDirectoryAccountId(v int64) *UpdateSelectionKeyByTypeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateSelectionKeyByTypeRequest) SetSelectionKey(v string) *UpdateSelectionKeyByTypeRequest {
	s.SelectionKey = &v
	return s
}

func (s *UpdateSelectionKeyByTypeRequest) Validate() error {
	return dara.Validate(s)
}
