// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyLoginSwitchConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetItem(v string) *ModifyLoginSwitchConfigRequest
	GetItem() *string
	SetResourceDirectoryAccountId(v int64) *ModifyLoginSwitchConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v int32) *ModifyLoginSwitchConfigRequest
	GetStatus() *int32
}

type ModifyLoginSwitchConfigRequest struct {
	// Specifies the type of the switch to enable or disable. Valid values:
	//
	// - **login_common_ip**: Unusual logon IP address alerts.
	//
	// - **login_common_time**: Unusual logon time alerts.
	//
	// - **login_common_account**: Unusual logon account alerts.
	//
	// This parameter is required.
	//
	// example:
	//
	// login_common_account
	Item *string `json:"Item,omitempty" xml:"Item,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the status of the switch to configure. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ModifyLoginSwitchConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyLoginSwitchConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyLoginSwitchConfigRequest) GetItem() *string {
	return s.Item
}

func (s *ModifyLoginSwitchConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyLoginSwitchConfigRequest) GetStatus() *int32 {
	return s.Status
}

func (s *ModifyLoginSwitchConfigRequest) SetItem(v string) *ModifyLoginSwitchConfigRequest {
	s.Item = &v
	return s
}

func (s *ModifyLoginSwitchConfigRequest) SetResourceDirectoryAccountId(v int64) *ModifyLoginSwitchConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyLoginSwitchConfigRequest) SetStatus(v int32) *ModifyLoginSwitchConfigRequest {
	s.Status = &v
	return s
}

func (s *ModifyLoginSwitchConfigRequest) Validate() error {
	return dara.Validate(s)
}
