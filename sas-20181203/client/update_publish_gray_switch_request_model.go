// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePublishGraySwitchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGraySwitchStatus(v int32) *UpdatePublishGraySwitchRequest
	GetGraySwitchStatus() *int32
	SetResourceDirectoryAccountId(v int64) *UpdatePublishGraySwitchRequest
	GetResourceDirectoryAccountId() *int64
}

type UpdatePublishGraySwitchRequest struct {
	// Specifies whether to enable the feature. Valid values:
	//
	// - **1**: Enabled.
	//
	// - **0**: Disabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	GraySwitchStatus *int32 `json:"GraySwitchStatus,omitempty" xml:"GraySwitchStatus,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s UpdatePublishGraySwitchRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePublishGraySwitchRequest) GoString() string {
	return s.String()
}

func (s *UpdatePublishGraySwitchRequest) GetGraySwitchStatus() *int32 {
	return s.GraySwitchStatus
}

func (s *UpdatePublishGraySwitchRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdatePublishGraySwitchRequest) SetGraySwitchStatus(v int32) *UpdatePublishGraySwitchRequest {
	s.GraySwitchStatus = &v
	return s
}

func (s *UpdatePublishGraySwitchRequest) SetResourceDirectoryAccountId(v int64) *UpdatePublishGraySwitchRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdatePublishGraySwitchRequest) Validate() error {
	return dara.Validate(s)
}
