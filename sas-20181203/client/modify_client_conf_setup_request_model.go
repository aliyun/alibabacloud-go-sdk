// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyClientConfSetupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ModifyClientConfSetupRequest
	GetResourceDirectoryAccountId() *int64
	SetStrategyConfig(v string) *ModifyClientConfSetupRequest
	GetStrategyConfig() *string
	SetStrategyTag(v string) *ModifyClientConfSetupRequest
	GetStrategyTag() *string
	SetStrategyTagValue(v string) *ModifyClientConfSetupRequest
	GetStrategyTagValue() *string
}

type ModifyClientConfSetupRequest struct {
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The client policy configuration specified by the user.
	//
	// - cpu: the maximum CPU percentage of host resources occupied by the client.
	//
	// - mem: the maximum memory size of host resources occupied by the client.
	//
	// example:
	//
	// {
	//
	//       "cpu": "20"
	//
	// }
	StrategyConfig *string `json:"StrategyConfig,omitempty" xml:"StrategyConfig,omitempty"`
	// The policy tag type.
	//
	// This parameter is required.
	//
	// example:
	//
	// machineResource
	StrategyTag *string `json:"StrategyTag,omitempty" xml:"StrategyTag,omitempty"`
	// The client policy tag value. Valid values:
	//
	// - major
	//
	// - advanced
	//
	// - basic
	//
	// This parameter is required.
	//
	// example:
	//
	// major
	StrategyTagValue *string `json:"StrategyTagValue,omitempty" xml:"StrategyTagValue,omitempty"`
}

func (s ModifyClientConfSetupRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyClientConfSetupRequest) GoString() string {
	return s.String()
}

func (s *ModifyClientConfSetupRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyClientConfSetupRequest) GetStrategyConfig() *string {
	return s.StrategyConfig
}

func (s *ModifyClientConfSetupRequest) GetStrategyTag() *string {
	return s.StrategyTag
}

func (s *ModifyClientConfSetupRequest) GetStrategyTagValue() *string {
	return s.StrategyTagValue
}

func (s *ModifyClientConfSetupRequest) SetResourceDirectoryAccountId(v int64) *ModifyClientConfSetupRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyClientConfSetupRequest) SetStrategyConfig(v string) *ModifyClientConfSetupRequest {
	s.StrategyConfig = &v
	return s
}

func (s *ModifyClientConfSetupRequest) SetStrategyTag(v string) *ModifyClientConfSetupRequest {
	s.StrategyTag = &v
	return s
}

func (s *ModifyClientConfSetupRequest) SetStrategyTagValue(v string) *ModifyClientConfSetupRequest {
	s.StrategyTagValue = &v
	return s
}

func (s *ModifyClientConfSetupRequest) Validate() error {
	return dara.Validate(s)
}
