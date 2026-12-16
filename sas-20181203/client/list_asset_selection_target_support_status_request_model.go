// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetSelectionTargetSupportStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessType(v string) *ListAssetSelectionTargetSupportStatusRequest
	GetBusinessType() *string
	SetLang(v string) *ListAssetSelectionTargetSupportStatusRequest
	GetLang() *string
	SetTargetList(v []*string) *ListAssetSelectionTargetSupportStatusRequest
	GetTargetList() []*string
}

type ListAssetSelectionTargetSupportStatusRequest struct {
	// The business type of asset selection. Valid values:
	//
	// - **TEST**: Testing.
	//
	// - **AGENTLESS_CYCLE_CONFIG**: Agentless periodic scan configuration.
	//
	// - **VIRUS_SCAN_CYCLE_CONFIG**: Periodic virus scan configuration.
	//
	// - **VIRUS_SCAN_CYCLE_SYSTEM_CONFIG**: Periodic virus scan configuration for system paths.
	//
	// - **VIRUS_SCAN_CYCLE_CUSTOM_CONFIG**: Periodic virus scan configuration for custom paths.
	//
	// - **VIRUS_SCAN_ONCE_TASK**: One-time virus scan task.
	//
	// - **COMMON_GT_BASIC_ONCE_SELECTION**: General paid asset selection.
	//
	// - **FILE_PROTECT_RULE_SWITCH_TYPE_[ID]**: Core file monitoring.
	//
	// - **AGENTLESS_SCAN_CYCLE_CONFIG_INSTANCE**: Agentless detection configuration.
	//
	// - **CSPM_CHECK_SCOPE_CONFIG**: Cloud Security Posture Management (CSPM) check scope configuration.
	//
	// - **AGENTLESS_SCAN_ONCE_TASK_[ID]**: One-time agentless detection task.
	//
	// - **UNKNOWN_THREAT_DETECT_CONFIG_[ID]**: Unknown threat detection (EDR) configuration.
	//
	// For values with [ID], append the specific configuration ID. Currently, support verification applies only to the UNKNOWN_THREAT_DETECT_CONFIG_ prefix. All other types are supported by default.
	//
	// example:
	//
	// VIRUS_SCAN_CYCLE_CONFIG
	BusinessType *string `json:"BusinessType,omitempty" xml:"BusinessType,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The list of assets to query. You can specify up to 100 assets. If this parameter is empty, an empty list is returned. The assets must belong to the current account.
	TargetList []*string `json:"TargetList,omitempty" xml:"TargetList,omitempty" type:"Repeated"`
}

func (s ListAssetSelectionTargetSupportStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAssetSelectionTargetSupportStatusRequest) GoString() string {
	return s.String()
}

func (s *ListAssetSelectionTargetSupportStatusRequest) GetBusinessType() *string {
	return s.BusinessType
}

func (s *ListAssetSelectionTargetSupportStatusRequest) GetLang() *string {
	return s.Lang
}

func (s *ListAssetSelectionTargetSupportStatusRequest) GetTargetList() []*string {
	return s.TargetList
}

func (s *ListAssetSelectionTargetSupportStatusRequest) SetBusinessType(v string) *ListAssetSelectionTargetSupportStatusRequest {
	s.BusinessType = &v
	return s
}

func (s *ListAssetSelectionTargetSupportStatusRequest) SetLang(v string) *ListAssetSelectionTargetSupportStatusRequest {
	s.Lang = &v
	return s
}

func (s *ListAssetSelectionTargetSupportStatusRequest) SetTargetList(v []*string) *ListAssetSelectionTargetSupportStatusRequest {
	s.TargetList = v
	return s
}

func (s *ListAssetSelectionTargetSupportStatusRequest) Validate() error {
	return dara.Validate(s)
}
