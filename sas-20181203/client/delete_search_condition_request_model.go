// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSearchConditionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *DeleteSearchConditionRequest
	GetName() *string
	SetResourceDirectoryAccountId(v int64) *DeleteSearchConditionRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DeleteSearchConditionRequest
	GetSourceIp() *string
	SetType(v string) *DeleteSearchConditionRequest
	GetType() *string
}

type DeleteSearchConditionRequest struct {
	// The name of the frequently used filter condition.
	//
	// > Call the [DescribeSearchCondition](~~DescribeSearchCondition~~) operation to obtain the value.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the member accounts in the resource folder. The ID is an Alibaba Cloud account ID.
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 19.12.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The asset type. Default value: ecs. Valid values:
	//
	// -  **ecs**: host asset
	//
	// -  **cloud_product**: cloud service
	//
	// example:
	//
	// ecs
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DeleteSearchConditionRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSearchConditionRequest) GoString() string {
	return s.String()
}

func (s *DeleteSearchConditionRequest) GetName() *string {
	return s.Name
}

func (s *DeleteSearchConditionRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteSearchConditionRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DeleteSearchConditionRequest) GetType() *string {
	return s.Type
}

func (s *DeleteSearchConditionRequest) SetName(v string) *DeleteSearchConditionRequest {
	s.Name = &v
	return s
}

func (s *DeleteSearchConditionRequest) SetResourceDirectoryAccountId(v int64) *DeleteSearchConditionRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteSearchConditionRequest) SetSourceIp(v string) *DeleteSearchConditionRequest {
	s.SourceIp = &v
	return s
}

func (s *DeleteSearchConditionRequest) SetType(v string) *DeleteSearchConditionRequest {
	s.Type = &v
	return s
}

func (s *DeleteSearchConditionRequest) Validate() error {
	return dara.Validate(s)
}
