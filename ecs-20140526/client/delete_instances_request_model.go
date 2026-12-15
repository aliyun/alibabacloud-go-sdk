// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteInstancesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *DeleteInstancesRequest
	GetClientToken() *string
	SetDryRun(v bool) *DeleteInstancesRequest
	GetDryRun() *bool
	SetForce(v bool) *DeleteInstancesRequest
	GetForce() *bool
	SetForceStop(v bool) *DeleteInstancesRequest
	GetForceStop() *bool
	SetInstanceId(v []*string) *DeleteInstancesRequest
	GetInstanceId() []*string
	SetOwnerAccount(v string) *DeleteInstancesRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *DeleteInstancesRequest
	GetOwnerId() *int64
	SetRegionId(v string) *DeleteInstancesRequest
	GetRegionId() *string
	SetResourceOwnerAccount(v string) *DeleteInstancesRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *DeleteInstancesRequest
	GetResourceOwnerId() *int64
	SetTerminateSubscription(v bool) *DeleteInstancesRequest
	GetTerminateSubscription() *bool
}

type DeleteInstancesRequest struct {
	// Ensures the idempotence of the request. You can generate a value for this parameter on the client to ensure that the value is unique across different requests. The **ClientToken*	- value can contain only ASCII characters and cannot exceed 64 characters in length. For more information, see [How to ensure idempotence](https://help.aliyun.com/document_detail/25693.html).
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run for this request.
	//
	// - true: Sends a check request and does not query resource status. The check items include whether the AccessKey pair is valid, the authorization of the Resource Access Management (RAM) user, and whether the required parameters are specified. If the check fails, the corresponding error is returned. If the check succeeds, the error code DRYRUN.SUCCESS is returned.
	//
	// - false: Sends a normal request. If the check succeeds, a 2XX HTTP status code is returned and the resource status is directly queried.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies whether to forcibly release an Elastic Compute Service (ECS) instance that is in the **Running*	- (`Running`) state.
	//
	// - true: Forcibly releases ECS instance that is in the **Running*	- (`Running`) state.
	//
	// - false: Releases ECS instance normally. In this case, ECS instance must be in the **Stopped*	- (`Stopped`) state.
	//
	// Default value: false.
	//
	// 	Warning: A forced release is equivalent to a power outage. Temporary data in the memory and storage of ECS instance is erased and cannot be recovered.
	//
	// example:
	//
	// false
	Force *bool `json:"Force,omitempty" xml:"Force,omitempty"`
	// Specifies whether to forcibly shut down an instance that is in the **Running*	- (`Running`) state before releasing it. This parameter takes effect only when `Force` is set to `true`. Valid values:
	//
	// - true: Forcibly shuts down and releases the instance. This is equivalent to a typical power outage, and the instance directly enters the resource release process.
	//
	// 	Warning: A forced release is equivalent to a power outage. Temporary data in the memory and storage of the instance is erased and cannot be recovered.
	//
	// - false: The system preferentially performs a standard shutdown process before releasing the instance. This mode causes the instance release process to last for a few minutes. You can configure business draining operations during the operating system shutdown to reduce noise in the business system.
	//
	// Default value: true.
	//
	// example:
	//
	// true
	ForceStop *bool `json:"ForceStop,omitempty" xml:"ForceStop,omitempty"`
	// The instance ID array. Array length: 1 to 100.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["i-bp1g6zv0ce8oghu7****"]
	InstanceId   []*string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty" type:"Repeated"`
	OwnerAccount *string   `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64    `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The region ID of the instance. You can call [DescribeRegions](https://help.aliyun.com/document_detail/25609.html) to query the most recent region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId             *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// Specifies whether to release expired subscription instances.
	//
	// - true: Releases the instances.
	//
	// - false: Does not release the instances.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	TerminateSubscription *bool `json:"TerminateSubscription,omitempty" xml:"TerminateSubscription,omitempty"`
}

func (s DeleteInstancesRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteInstancesRequest) GoString() string {
	return s.String()
}

func (s *DeleteInstancesRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *DeleteInstancesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteInstancesRequest) GetForce() *bool {
	return s.Force
}

func (s *DeleteInstancesRequest) GetForceStop() *bool {
	return s.ForceStop
}

func (s *DeleteInstancesRequest) GetInstanceId() []*string {
	return s.InstanceId
}

func (s *DeleteInstancesRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *DeleteInstancesRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *DeleteInstancesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteInstancesRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *DeleteInstancesRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DeleteInstancesRequest) GetTerminateSubscription() *bool {
	return s.TerminateSubscription
}

func (s *DeleteInstancesRequest) SetClientToken(v string) *DeleteInstancesRequest {
	s.ClientToken = &v
	return s
}

func (s *DeleteInstancesRequest) SetDryRun(v bool) *DeleteInstancesRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteInstancesRequest) SetForce(v bool) *DeleteInstancesRequest {
	s.Force = &v
	return s
}

func (s *DeleteInstancesRequest) SetForceStop(v bool) *DeleteInstancesRequest {
	s.ForceStop = &v
	return s
}

func (s *DeleteInstancesRequest) SetInstanceId(v []*string) *DeleteInstancesRequest {
	s.InstanceId = v
	return s
}

func (s *DeleteInstancesRequest) SetOwnerAccount(v string) *DeleteInstancesRequest {
	s.OwnerAccount = &v
	return s
}

func (s *DeleteInstancesRequest) SetOwnerId(v int64) *DeleteInstancesRequest {
	s.OwnerId = &v
	return s
}

func (s *DeleteInstancesRequest) SetRegionId(v string) *DeleteInstancesRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteInstancesRequest) SetResourceOwnerAccount(v string) *DeleteInstancesRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *DeleteInstancesRequest) SetResourceOwnerId(v int64) *DeleteInstancesRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DeleteInstancesRequest) SetTerminateSubscription(v bool) *DeleteInstancesRequest {
	s.TerminateSubscription = &v
	return s
}

func (s *DeleteInstancesRequest) Validate() error {
	return dara.Validate(s)
}
