// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryJenkinsImageRegistryPersistenceDayRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *QueryJenkinsImageRegistryPersistenceDayRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *QueryJenkinsImageRegistryPersistenceDayRequest
	GetSourceIp() *string
}

type QueryJenkinsImageRegistryPersistenceDayRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 113.83.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s QueryJenkinsImageRegistryPersistenceDayRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryJenkinsImageRegistryPersistenceDayRequest) GoString() string {
	return s.String()
}

func (s *QueryJenkinsImageRegistryPersistenceDayRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *QueryJenkinsImageRegistryPersistenceDayRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *QueryJenkinsImageRegistryPersistenceDayRequest) SetResourceDirectoryAccountId(v int64) *QueryJenkinsImageRegistryPersistenceDayRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *QueryJenkinsImageRegistryPersistenceDayRequest) SetSourceIp(v string) *QueryJenkinsImageRegistryPersistenceDayRequest {
	s.SourceIp = &v
	return s
}

func (s *QueryJenkinsImageRegistryPersistenceDayRequest) Validate() error {
	return dara.Validate(s)
}
