// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateAxgGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v int64) *OperateAxgGroupRequest
	GetGroupId() *int64
	SetNumbers(v string) *OperateAxgGroupRequest
	GetNumbers() *string
	SetOperateType(v string) *OperateAxgGroupRequest
	GetOperateType() *string
	SetOwnerId(v int64) *OperateAxgGroupRequest
	GetOwnerId() *int64
	SetPoolKey(v string) *OperateAxgGroupRequest
	GetPoolKey() *string
	SetResourceOwnerAccount(v string) *OperateAxgGroupRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *OperateAxgGroupRequest
	GetResourceOwnerId() *int64
}

type OperateAxgGroupRequest struct {
	// The ID of the G group in AXG, which is the GID.
	//
	// You can view the GID by using one of the following methods:
	//
	// - To view the GID, log on to the Phone Number Privacy Protection console, go to the [Number Pool Management](https://dyplsnext.console.aliyun.com/number-pool) page, filter for **AXG Private Number**, and then click **G Number Group Management*	- to view the GIDs of all G number groups.
	//
	// - If the G number group was created by calling the [CreateAxgGroup](https://help.aliyun.com/document_detail/110250.html) operation, the **GroupID*	- response parameter of the operation is the **GroupID*	- request parameter here.
	//
	// > A G number group must contain at least one phone number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 200001234****
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The phone numbers to be operated on.
	//
	// Separate multiple phone numbers with commas (,). You can specify up to 200 phone numbers at a time.
	//
	// > - If you set the **OperateType*	- parameter to **addNumbers**, the phone numbers specified by the **Numbers*	- parameter are **added*	- to the G number group.
	//
	// > - If you set the **OperateType*	- parameter to **deleteNumbers**, the phone numbers specified by the **Numbers*	- parameter are **deleted*	- from the G number group.
	//
	// > - If you set the **OperateType*	- parameter to **overwriteNumbers**, the existing phone numbers in the G number group are **fully replaced*	- with the phone numbers specified by the **Numbers*	- parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1390000****,1380000****
	Numbers *string `json:"Numbers,omitempty" xml:"Numbers,omitempty"`
	// The type of operation to perform on the G number group. Valid values:
	//
	// - **addNumbers**: adds phone numbers.
	//
	// - **deleteNumbers**: deletes phone numbers.
	//
	// - **overwriteNumbers**: fully replaces phone numbers. All existing phone numbers in the G number group are deleted and new phone numbers are added.
	//
	// > - You can add up to 200 phone numbers at a time.
	//
	// > - When you fully replace phone numbers, the G number group can contain a maximum of 200 existing phone numbers.
	//
	// This parameter is required.
	//
	// example:
	//
	// addNumbers
	OperateType *string `json:"OperateType,omitempty" xml:"OperateType,omitempty"`
	OwnerId     *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The key of the number pool.
	//
	// You can obtain the **number pool key*	- on the [Number Pool Management](https://dyplsnext.console.aliyun.com/number-pool) page in the Phone Number Privacy Protection console.
	//
	// This parameter is required.
	//
	// example:
	//
	// FC10000012345****
	PoolKey              *string `json:"PoolKey,omitempty" xml:"PoolKey,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s OperateAxgGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s OperateAxgGroupRequest) GoString() string {
	return s.String()
}

func (s *OperateAxgGroupRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *OperateAxgGroupRequest) GetNumbers() *string {
	return s.Numbers
}

func (s *OperateAxgGroupRequest) GetOperateType() *string {
	return s.OperateType
}

func (s *OperateAxgGroupRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *OperateAxgGroupRequest) GetPoolKey() *string {
	return s.PoolKey
}

func (s *OperateAxgGroupRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *OperateAxgGroupRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *OperateAxgGroupRequest) SetGroupId(v int64) *OperateAxgGroupRequest {
	s.GroupId = &v
	return s
}

func (s *OperateAxgGroupRequest) SetNumbers(v string) *OperateAxgGroupRequest {
	s.Numbers = &v
	return s
}

func (s *OperateAxgGroupRequest) SetOperateType(v string) *OperateAxgGroupRequest {
	s.OperateType = &v
	return s
}

func (s *OperateAxgGroupRequest) SetOwnerId(v int64) *OperateAxgGroupRequest {
	s.OwnerId = &v
	return s
}

func (s *OperateAxgGroupRequest) SetPoolKey(v string) *OperateAxgGroupRequest {
	s.PoolKey = &v
	return s
}

func (s *OperateAxgGroupRequest) SetResourceOwnerAccount(v string) *OperateAxgGroupRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *OperateAxgGroupRequest) SetResourceOwnerId(v int64) *OperateAxgGroupRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *OperateAxgGroupRequest) Validate() error {
	return dara.Validate(s)
}
