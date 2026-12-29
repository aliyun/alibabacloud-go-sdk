// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAppVulScanCycleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCycle(v string) *ModifyAppVulScanCycleRequest
	GetCycle() *string
	SetResourceDirectoryAccountId(v string) *ModifyAppVulScanCycleRequest
	GetResourceDirectoryAccountId() *string
}

type ModifyAppVulScanCycleRequest struct {
	// The application vulnerability scanning epoch. Valid values:
	//
	// - 1week
	//
	// - 2weeks
	//
	// - 3days
	//
	// example:
	//
	// 1week
	Cycle *string `json:"Cycle,omitempty" xml:"Cycle,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *string `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ModifyAppVulScanCycleRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAppVulScanCycleRequest) GoString() string {
	return s.String()
}

func (s *ModifyAppVulScanCycleRequest) GetCycle() *string {
	return s.Cycle
}

func (s *ModifyAppVulScanCycleRequest) GetResourceDirectoryAccountId() *string {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyAppVulScanCycleRequest) SetCycle(v string) *ModifyAppVulScanCycleRequest {
	s.Cycle = &v
	return s
}

func (s *ModifyAppVulScanCycleRequest) SetResourceDirectoryAccountId(v string) *ModifyAppVulScanCycleRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyAppVulScanCycleRequest) Validate() error {
	return dara.Validate(s)
}
