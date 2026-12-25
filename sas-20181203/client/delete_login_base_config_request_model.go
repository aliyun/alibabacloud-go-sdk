// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLoginBaseConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v string) *DeleteLoginBaseConfigRequest
	GetConfig() *string
	SetResourceDirectoryAccountId(v int64) *DeleteLoginBaseConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetTarget(v string) *DeleteLoginBaseConfigRequest
	GetTarget() *string
	SetType(v string) *DeleteLoginBaseConfigRequest
	GetType() *string
}

type DeleteLoginBaseConfigRequest struct {
	// Specifies the detailed content of the configuration to delete. Different configuration types correspond to different configuration information. Valid values:
	//
	// - **login_common_ip**: common logon IP address.
	//
	// Example: {"ip":"10.23.23.23"}
	//
	// - **login_common_time**: common logon time.
	//
	// Example: {"startTime":"06:00:00","endTime":"16:00:00"}
	//
	// - **login_common_account**: common logon account.
	//
	// Example: {"account":"test_account_001"}
	//
	// - **login_common_location**: common logon location.
	//
	// Example: {"location":"Shanghai"}
	//
	// This parameter is required.
	//
	// example:
	//
	// {"startTime":"06:00:00","endTime":"16:00:00"}
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >To retrieve this parameter, invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the UUID of the server for which you want to delete the configuration.
	//
	// > You can call the [DescribeCloudCenterInstances](~~DescribeCloudCenterInstances~~) operation to obtain the UUID of the server.
	//
	// example:
	//
	// 4fe8e1cd-3c37-4851-b9de-124da32c****
	Target *string `json:"Target,omitempty" xml:"Target,omitempty"`
	// Specifies the type of the common logon configuration to delete. Valid values:
	//
	// - **login_common_ip**: common logon IP address
	//
	// - **login_common_time**: common logon time
	//
	// - **login_common_account**: common logon account
	//
	// - **login_common_location**: common logon location
	//
	// This parameter is required.
	//
	// example:
	//
	// login_common_time
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DeleteLoginBaseConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteLoginBaseConfigRequest) GoString() string {
	return s.String()
}

func (s *DeleteLoginBaseConfigRequest) GetConfig() *string {
	return s.Config
}

func (s *DeleteLoginBaseConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteLoginBaseConfigRequest) GetTarget() *string {
	return s.Target
}

func (s *DeleteLoginBaseConfigRequest) GetType() *string {
	return s.Type
}

func (s *DeleteLoginBaseConfigRequest) SetConfig(v string) *DeleteLoginBaseConfigRequest {
	s.Config = &v
	return s
}

func (s *DeleteLoginBaseConfigRequest) SetResourceDirectoryAccountId(v int64) *DeleteLoginBaseConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteLoginBaseConfigRequest) SetTarget(v string) *DeleteLoginBaseConfigRequest {
	s.Target = &v
	return s
}

func (s *DeleteLoginBaseConfigRequest) SetType(v string) *DeleteLoginBaseConfigRequest {
	s.Type = &v
	return s
}

func (s *DeleteLoginBaseConfigRequest) Validate() error {
	return dara.Validate(s)
}
