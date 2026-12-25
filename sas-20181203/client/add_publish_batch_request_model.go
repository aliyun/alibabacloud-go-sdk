// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddPublishBatchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBatchName(v string) *AddPublishBatchRequest
	GetBatchName() *string
	SetInterval(v int32) *AddPublishBatchRequest
	GetInterval() *int32
	SetOperationBase(v int32) *AddPublishBatchRequest
	GetOperationBase() *int32
	SetResourceDirectoryAccountId(v int64) *AddPublishBatchRequest
	GetResourceDirectoryAccountId() *int64
	SetUpgradeVersion(v string) *AddPublishBatchRequest
	GetUpgradeVersion() *string
}

type AddPublishBatchRequest struct {
	// The name of the rollout batch.
	//
	// This parameter is required.
	//
	// example:
	//
	// Batch 1
	BatchName *string `json:"BatchName,omitempty" xml:"BatchName,omitempty"`
	// The interval between rollout batches.
	//
	// This parameter is required.
	//
	// example:
	//
	// 60
	Interval *int32 `json:"Interval,omitempty" xml:"Interval,omitempty"`
	// The dimension for asset selection. Valid values:
	//
	// - **0**: instance
	//
	// - **1**: server group
	//
	// - **2**: VPC-connected instance ID
	//
	// example:
	//
	// 0
	OperationBase *int32 `json:"OperationBase,omitempty" xml:"OperationBase,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The target version to upgrade to.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0.0.9
	UpgradeVersion *string `json:"UpgradeVersion,omitempty" xml:"UpgradeVersion,omitempty"`
}

func (s AddPublishBatchRequest) String() string {
	return dara.Prettify(s)
}

func (s AddPublishBatchRequest) GoString() string {
	return s.String()
}

func (s *AddPublishBatchRequest) GetBatchName() *string {
	return s.BatchName
}

func (s *AddPublishBatchRequest) GetInterval() *int32 {
	return s.Interval
}

func (s *AddPublishBatchRequest) GetOperationBase() *int32 {
	return s.OperationBase
}

func (s *AddPublishBatchRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *AddPublishBatchRequest) GetUpgradeVersion() *string {
	return s.UpgradeVersion
}

func (s *AddPublishBatchRequest) SetBatchName(v string) *AddPublishBatchRequest {
	s.BatchName = &v
	return s
}

func (s *AddPublishBatchRequest) SetInterval(v int32) *AddPublishBatchRequest {
	s.Interval = &v
	return s
}

func (s *AddPublishBatchRequest) SetOperationBase(v int32) *AddPublishBatchRequest {
	s.OperationBase = &v
	return s
}

func (s *AddPublishBatchRequest) SetResourceDirectoryAccountId(v int64) *AddPublishBatchRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *AddPublishBatchRequest) SetUpgradeVersion(v string) *AddPublishBatchRequest {
	s.UpgradeVersion = &v
	return s
}

func (s *AddPublishBatchRequest) Validate() error {
	return dara.Validate(s)
}
