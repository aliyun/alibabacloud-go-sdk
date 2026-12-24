// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateClientAlertModeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMode(v string) *UpdateClientAlertModeRequest
	GetMode() *string
	SetResourceDirectoryAccountId(v int64) *UpdateClientAlertModeRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v []*string) *UpdateClientAlertModeRequest
	GetUuids() []*string
}

type UpdateClientAlertModeRequest struct {
	// Specifies the protection mode. Valid values:
	//
	// - **strict**: Strict mode. Defense mode has a certain risk of false positives and is recommended during critical event protection.
	//
	// - **balance**: Balance mode. Defense mode detects more suspicious risks while reducing false positives.
	//
	// example:
	//
	// balance
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The list of server UUIDs.
	Uuids []*string `json:"Uuids,omitempty" xml:"Uuids,omitempty" type:"Repeated"`
}

func (s UpdateClientAlertModeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateClientAlertModeRequest) GoString() string {
	return s.String()
}

func (s *UpdateClientAlertModeRequest) GetMode() *string {
	return s.Mode
}

func (s *UpdateClientAlertModeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateClientAlertModeRequest) GetUuids() []*string {
	return s.Uuids
}

func (s *UpdateClientAlertModeRequest) SetMode(v string) *UpdateClientAlertModeRequest {
	s.Mode = &v
	return s
}

func (s *UpdateClientAlertModeRequest) SetResourceDirectoryAccountId(v int64) *UpdateClientAlertModeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateClientAlertModeRequest) SetUuids(v []*string) *UpdateClientAlertModeRequest {
	s.Uuids = v
	return s
}

func (s *UpdateClientAlertModeRequest) Validate() error {
	return dara.Validate(s)
}
