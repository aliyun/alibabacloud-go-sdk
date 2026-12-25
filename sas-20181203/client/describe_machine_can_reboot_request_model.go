// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMachineCanRebootRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *DescribeMachineCanRebootRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v string) *DescribeMachineCanRebootRequest
	GetType() *string
	SetUuid(v string) *DescribeMachineCanRebootRequest
	GetUuid() *string
}

type DescribeMachineCanRebootRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of vulnerability that requires a restart to take effect. Valid values:
	//
	// - cve: Linux system vulnerability
	//
	// - sys: Windows system vulnerability
	//
	// This parameter is required. If you do not specify this parameter, the service returns an HTTP 400 fault with the error message "illegal parameter, param is type".
	//
	// example:
	//
	// sys
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The UUID of the machine to be restarted.
	//
	// This parameter is required. If you do not specify this parameter, the service returns an HTTP 400 fault with the error message "illegal parameter, param is uuid".
	//
	// example:
	//
	// 5b268326-273e-44fc-a0e3-9482435c****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DescribeMachineCanRebootRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMachineCanRebootRequest) GoString() string {
	return s.String()
}

func (s *DescribeMachineCanRebootRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeMachineCanRebootRequest) GetType() *string {
	return s.Type
}

func (s *DescribeMachineCanRebootRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribeMachineCanRebootRequest) SetResourceDirectoryAccountId(v int64) *DescribeMachineCanRebootRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeMachineCanRebootRequest) SetType(v string) *DescribeMachineCanRebootRequest {
	s.Type = &v
	return s
}

func (s *DescribeMachineCanRebootRequest) SetUuid(v string) *DescribeMachineCanRebootRequest {
	s.Uuid = &v
	return s
}

func (s *DescribeMachineCanRebootRequest) Validate() error {
	return dara.Validate(s)
}
