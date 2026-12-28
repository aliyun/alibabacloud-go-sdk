// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenSensitiveFileScanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *OpenSensitiveFileScanRequest
	GetResourceDirectoryAccountId() *int64
	SetSwitchOn(v string) *OpenSensitiveFileScanRequest
	GetSwitchOn() *string
}

type OpenSensitiveFileScanRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The switch operation. Valid values:
	//
	// - **on**: Enabled.
	//
	// - **off**: Disabled.
	//
	// example:
	//
	// on
	SwitchOn *string `json:"SwitchOn,omitempty" xml:"SwitchOn,omitempty"`
}

func (s OpenSensitiveFileScanRequest) String() string {
	return dara.Prettify(s)
}

func (s OpenSensitiveFileScanRequest) GoString() string {
	return s.String()
}

func (s *OpenSensitiveFileScanRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *OpenSensitiveFileScanRequest) GetSwitchOn() *string {
	return s.SwitchOn
}

func (s *OpenSensitiveFileScanRequest) SetResourceDirectoryAccountId(v int64) *OpenSensitiveFileScanRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *OpenSensitiveFileScanRequest) SetSwitchOn(v string) *OpenSensitiveFileScanRequest {
	s.SwitchOn = &v
	return s
}

func (s *OpenSensitiveFileScanRequest) Validate() error {
	return dara.Validate(s)
}
