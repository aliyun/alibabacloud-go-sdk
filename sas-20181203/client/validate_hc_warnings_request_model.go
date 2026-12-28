// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidateHcWarningsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckIds(v string) *ValidateHcWarningsRequest
	GetCheckIds() *string
	SetResourceDirectoryAccountId(v int64) *ValidateHcWarningsRequest
	GetResourceDirectoryAccountId() *int64
	SetRiskIds(v string) *ValidateHcWarningsRequest
	GetRiskIds() *string
	SetStatus(v int32) *ValidateHcWarningsRequest
	GetStatus() *int32
	SetUuids(v string) *ValidateHcWarningsRequest
	GetUuids() *string
}

type ValidateHcWarningsRequest struct {
	// The IDs of the check items. Separate multiple IDs with commas (,).
	//
	// > You can call the [DescribeCheckWarningSummary](https://help.aliyun.com/document_detail/116179.html) operation to obtain the check item IDs.
	//
	// Note: You must specify at least one of RiskIds and CheckIds. Otherwise, the API returns an HcIllegalParameter error.
	//
	// example:
	//
	// 695,234
	CheckIds *string `json:"CheckIds,omitempty" xml:"CheckIds,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The IDs of the risk items to be verified. Separate multiple IDs with commas (,).
	//
	// > You can call the [DescribeCheckWarnings](~~DescribeCheckWarnings~~) operation to obtain this parameter.
	//
	// Note: You must specify at least one of RiskIds and CheckIds. Otherwise, the API returns an HcIllegalParameter error.
	//
	// example:
	//
	// 43
	RiskIds *string `json:"RiskIds,omitempty" xml:"RiskIds,omitempty"`
	// The status of the verified check item. Valid values:
	//
	// - 1: Failed.
	//
	// - 3: Passed.
	//
	// - 5: Invalid.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The UUIDs of the servers to be verified. Separate multiple UUIDs with commas (,).
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain the UUIDs of the servers.
	//
	// example:
	//
	// 78645c8e-2e89-441b-8eb***,a9622a6b-adb5-4dd3-929e,0136460a-1cb5-44e8-****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s ValidateHcWarningsRequest) String() string {
	return dara.Prettify(s)
}

func (s ValidateHcWarningsRequest) GoString() string {
	return s.String()
}

func (s *ValidateHcWarningsRequest) GetCheckIds() *string {
	return s.CheckIds
}

func (s *ValidateHcWarningsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ValidateHcWarningsRequest) GetRiskIds() *string {
	return s.RiskIds
}

func (s *ValidateHcWarningsRequest) GetStatus() *int32 {
	return s.Status
}

func (s *ValidateHcWarningsRequest) GetUuids() *string {
	return s.Uuids
}

func (s *ValidateHcWarningsRequest) SetCheckIds(v string) *ValidateHcWarningsRequest {
	s.CheckIds = &v
	return s
}

func (s *ValidateHcWarningsRequest) SetResourceDirectoryAccountId(v int64) *ValidateHcWarningsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ValidateHcWarningsRequest) SetRiskIds(v string) *ValidateHcWarningsRequest {
	s.RiskIds = &v
	return s
}

func (s *ValidateHcWarningsRequest) SetStatus(v int32) *ValidateHcWarningsRequest {
	s.Status = &v
	return s
}

func (s *ValidateHcWarningsRequest) SetUuids(v string) *ValidateHcWarningsRequest {
	s.Uuids = &v
	return s
}

func (s *ValidateHcWarningsRequest) Validate() error {
	return dara.Validate(s)
}
