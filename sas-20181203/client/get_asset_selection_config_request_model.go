// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAssetSelectionConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessType(v string) *GetAssetSelectionConfigRequest
	GetBusinessType() *string
	SetResourceDirectoryAccountId(v int64) *GetAssetSelectionConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type GetAssetSelectionConfigRequest struct {
	// The business type for asset selection. Valid values:
	//
	// - **VIRUS_SCAN_CYCLE_CONFIG**: Virus scan configuration.
	//
	// - **VIRUS_SCAN_ONCE_TASK**: One-time virus scan task.
	//
	// - **AGENTLESS_MALICIOUS_WHITE_LIST_[ID]**: Alert whitelist rule for agentless detection.
	//
	// - **AGENTLESS_VUL_WHITE_LIST_[ID]**: Vulnerability whitelist rule for agentless detection.
	//
	// - **FILE_PROTECT_RULE_SWITCH_TYPE_[ID]**: Core file protection.
	//
	// This parameter is required.
	//
	// example:
	//
	// VIRUS_SCAN_CYCLE_CONFIG
	BusinessType *string `json:"BusinessType,omitempty" xml:"BusinessType,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetAssetSelectionConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAssetSelectionConfigRequest) GoString() string {
	return s.String()
}

func (s *GetAssetSelectionConfigRequest) GetBusinessType() *string {
	return s.BusinessType
}

func (s *GetAssetSelectionConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAssetSelectionConfigRequest) SetBusinessType(v string) *GetAssetSelectionConfigRequest {
	s.BusinessType = &v
	return s
}

func (s *GetAssetSelectionConfigRequest) SetResourceDirectoryAccountId(v int64) *GetAssetSelectionConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAssetSelectionConfigRequest) Validate() error {
	return dara.Validate(s)
}
