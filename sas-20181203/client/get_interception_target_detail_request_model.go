// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInterceptionTargetDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *GetInterceptionTargetDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetTargetId(v int64) *GetInterceptionTargetDetailRequest
	GetTargetId() *int64
}

type GetInterceptionTargetDetailRequest struct {
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the network object.
	//
	// > You can call the [ListInterceptionTargetPage](~~ListInterceptionTargetPage~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 402008
	TargetId *int64 `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
}

func (s GetInterceptionTargetDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetInterceptionTargetDetailRequest) GoString() string {
	return s.String()
}

func (s *GetInterceptionTargetDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetInterceptionTargetDetailRequest) GetTargetId() *int64 {
	return s.TargetId
}

func (s *GetInterceptionTargetDetailRequest) SetResourceDirectoryAccountId(v int64) *GetInterceptionTargetDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetInterceptionTargetDetailRequest) SetTargetId(v int64) *GetInterceptionTargetDetailRequest {
	s.TargetId = &v
	return s
}

func (s *GetInterceptionTargetDetailRequest) Validate() error {
	return dara.Validate(s)
}
