// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstanceDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *GetInstanceDetailRequest
	GetInstanceId() *string
	SetOwnerUserId(v int64) *GetInstanceDetailRequest
	GetOwnerUserId() *int64
}

type GetInstanceDetailRequest struct {
	// The ID of the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// cas_dv-cn-123
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The Alibaba Cloud account ID of the instance owner. When you query a shared instance, you can specify the account ID of the sharer. If this parameter is not specified, the server identifies the instance ownership based on the instance ID and the current identity.
	//
	// example:
	//
	// 1234567890123456
	OwnerUserId *int64 `json:"OwnerUserId,omitempty" xml:"OwnerUserId,omitempty"`
}

func (s GetInstanceDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceDetailRequest) GoString() string {
	return s.String()
}

func (s *GetInstanceDetailRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetInstanceDetailRequest) GetOwnerUserId() *int64 {
	return s.OwnerUserId
}

func (s *GetInstanceDetailRequest) SetInstanceId(v string) *GetInstanceDetailRequest {
	s.InstanceId = &v
	return s
}

func (s *GetInstanceDetailRequest) SetOwnerUserId(v int64) *GetInstanceDetailRequest {
	s.OwnerUserId = &v
	return s
}

func (s *GetInstanceDetailRequest) Validate() error {
	return dara.Validate(s)
}
