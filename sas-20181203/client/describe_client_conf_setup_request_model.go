// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeClientConfSetupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeClientConfSetupRequest
	GetResourceDirectoryAccountId() *int64
	SetStrategyTag(v string) *DescribeClientConfSetupRequest
	GetStrategyTag() *string
	SetStrategyTagValue(v string) *DescribeClientConfSetupRequest
	GetStrategyTagValue() *string
}

type DescribeClientConfSetupRequest struct {
	// The ID of the member accounts (Alibaba Cloud account) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the client resource tag to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// machineResource
	StrategyTag *string `json:"StrategyTag,omitempty" xml:"StrategyTag,omitempty"`
	// The policy value. Valid values:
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

func (s DescribeClientConfSetupRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeClientConfSetupRequest) GoString() string {
	return s.String()
}

func (s *DescribeClientConfSetupRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeClientConfSetupRequest) GetStrategyTag() *string {
	return s.StrategyTag
}

func (s *DescribeClientConfSetupRequest) GetStrategyTagValue() *string {
	return s.StrategyTagValue
}

func (s *DescribeClientConfSetupRequest) SetResourceDirectoryAccountId(v int64) *DescribeClientConfSetupRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeClientConfSetupRequest) SetStrategyTag(v string) *DescribeClientConfSetupRequest {
	s.StrategyTag = &v
	return s
}

func (s *DescribeClientConfSetupRequest) SetStrategyTagValue(v string) *DescribeClientConfSetupRequest {
	s.StrategyTagValue = &v
	return s
}

func (s *DescribeClientConfSetupRequest) Validate() error {
	return dara.Validate(s)
}
