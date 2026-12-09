// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCheckScopeConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoConfig(v string) *UpdateCheckScopeConfigRequest
	GetAutoConfig() *string
	SetAutoType(v int32) *UpdateCheckScopeConfigRequest
	GetAutoType() *int32
	SetConfigId(v string) *UpdateCheckScopeConfigRequest
	GetConfigId() *string
	SetResourceDirectoryAccountId(v int64) *UpdateCheckScopeConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v int32) *UpdateCheckScopeConfigRequest
	GetType() *int32
}

type UpdateCheckScopeConfigRequest struct {
	// The JSON string for the automatic scan configuration. Fields:
	//
	// - **autoInclude**: specifies whether to enable automatic scanning. Valid values: **true*	- (enabled) and **false*	- (disabled).
	//
	// - **autoRule**: the enablement configuration.
	//
	// - **ruleOperator**: the enablement configuration rule. Valid value: **include**.
	//
	// - **operator**: the logical operator. Valid value: **or**.
	//
	// - **rule**: the rule.
	//
	// - **condition**: the rule condition. Valid values: **vendor*	- (vendor), **assetType*	- (primary asset type), and **assetSubType*	- (secondary asset type).
	//
	// > For more information about the specific meanings, refer to the [GetCloudAssetCriteria](~~GetCloudAssetCriteria~~) operation.
	//
	// If AutoType is set to 1 (enable automatic scanning), this parameter is required and must be a valid JSON configuration string. If AutoType is set to 0, this parameter is optional.
	//
	// example:
	//
	// "{\"autoInclude\":true,\"autoRule\":{\"ruleOperator\":\"include\",\"operator\":\"or\",\"rule\":[{\"condition\":\"assetSubType\",\"ruleOperator\":\"include\",\"value\":[{\"vendor\":\"0\",\"assetType\":\"0\",\"assetSubType\":\"100\"}]}]}}"
	AutoConfig *string `json:"AutoConfig,omitempty" xml:"AutoConfig,omitempty"`
	// The type of the automatic scan configuration. Valid values:
	//
	// - **0**: disable automatic scanning
	//
	// - **1**: automatically scan new cloud assets
	//
	// example:
	//
	// 1
	AutoType *int32 `json:"AutoType,omitempty" xml:"AutoType,omitempty"`
	// The configuration ID. You can call the [GetCheckScopeConfig](~~GetCheckScopeConfig~~) operation to query this parameter.
	//
	// example:
	//
	// 00cfa8161da093089e6804ba6a33****
	ConfigId *string `json:"ConfigId,omitempty" xml:"ConfigId,omitempty"`
	// The ID of the Alibaba Cloud account that is the primary account of the member accounts of the resource folder. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of the scan scope configuration. Valid values:
	//
	// - **1**: scan by instance
	//
	// - **3**: scan all
	//
	// example:
	//
	// 1
	Type *int32 `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateCheckScopeConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCheckScopeConfigRequest) GoString() string {
	return s.String()
}

func (s *UpdateCheckScopeConfigRequest) GetAutoConfig() *string {
	return s.AutoConfig
}

func (s *UpdateCheckScopeConfigRequest) GetAutoType() *int32 {
	return s.AutoType
}

func (s *UpdateCheckScopeConfigRequest) GetConfigId() *string {
	return s.ConfigId
}

func (s *UpdateCheckScopeConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateCheckScopeConfigRequest) GetType() *int32 {
	return s.Type
}

func (s *UpdateCheckScopeConfigRequest) SetAutoConfig(v string) *UpdateCheckScopeConfigRequest {
	s.AutoConfig = &v
	return s
}

func (s *UpdateCheckScopeConfigRequest) SetAutoType(v int32) *UpdateCheckScopeConfigRequest {
	s.AutoType = &v
	return s
}

func (s *UpdateCheckScopeConfigRequest) SetConfigId(v string) *UpdateCheckScopeConfigRequest {
	s.ConfigId = &v
	return s
}

func (s *UpdateCheckScopeConfigRequest) SetResourceDirectoryAccountId(v int64) *UpdateCheckScopeConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateCheckScopeConfigRequest) SetType(v int32) *UpdateCheckScopeConfigRequest {
	s.Type = &v
	return s
}

func (s *UpdateCheckScopeConfigRequest) Validate() error {
	return dara.Validate(s)
}
