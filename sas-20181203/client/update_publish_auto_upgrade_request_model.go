// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePublishAutoUpgradeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoUpgrade(v int32) *UpdatePublishAutoUpgradeRequest
	GetAutoUpgrade() *int32
	SetResourceDirectoryAccountId(v int64) *UpdatePublishAutoUpgradeRequest
	GetResourceDirectoryAccountId() *int64
}

type UpdatePublishAutoUpgradeRequest struct {
	// Specifies whether to enable automatic upgrades. Valid values:
	//
	// - **1**: Enabled.
	//
	// - **0**: Disabled.
	//
	// example:
	//
	// 1
	AutoUpgrade *int32 `json:"AutoUpgrade,omitempty" xml:"AutoUpgrade,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s UpdatePublishAutoUpgradeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePublishAutoUpgradeRequest) GoString() string {
	return s.String()
}

func (s *UpdatePublishAutoUpgradeRequest) GetAutoUpgrade() *int32 {
	return s.AutoUpgrade
}

func (s *UpdatePublishAutoUpgradeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdatePublishAutoUpgradeRequest) SetAutoUpgrade(v int32) *UpdatePublishAutoUpgradeRequest {
	s.AutoUpgrade = &v
	return s
}

func (s *UpdatePublishAutoUpgradeRequest) SetResourceDirectoryAccountId(v int64) *UpdatePublishAutoUpgradeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdatePublishAutoUpgradeRequest) Validate() error {
	return dara.Validate(s)
}
