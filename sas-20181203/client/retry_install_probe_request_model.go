// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetryInstallProbeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProbeId(v string) *RetryInstallProbeRequest
	GetProbeId() *string
	SetResourceDirectoryAccountId(v int64) *RetryInstallProbeRequest
	GetResourceDirectoryAccountId() *int64
}

type RetryInstallProbeRequest struct {
	// The ID of the probe.
	//
	// > You can call the [ListHoneypotProbe](~~ListHoneypotProbe~~) operation to obtain this parameter.
	//
	// example:
	//
	// c4c47cc1-f60a-4b2f-bcdb-9aed6644****
	ProbeId *string `json:"ProbeId,omitempty" xml:"ProbeId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s RetryInstallProbeRequest) String() string {
	return dara.Prettify(s)
}

func (s RetryInstallProbeRequest) GoString() string {
	return s.String()
}

func (s *RetryInstallProbeRequest) GetProbeId() *string {
	return s.ProbeId
}

func (s *RetryInstallProbeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *RetryInstallProbeRequest) SetProbeId(v string) *RetryInstallProbeRequest {
	s.ProbeId = &v
	return s
}

func (s *RetryInstallProbeRequest) SetResourceDirectoryAccountId(v int64) *RetryInstallProbeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *RetryInstallProbeRequest) Validate() error {
	return dara.Validate(s)
}
