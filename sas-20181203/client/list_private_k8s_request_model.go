// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPrivateK8sRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *ListPrivateK8sRequest
	GetResourceDirectoryAccountId() *int64
}

type ListPrivateK8sRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListPrivateK8sRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPrivateK8sRequest) GoString() string {
	return s.String()
}

func (s *ListPrivateK8sRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListPrivateK8sRequest) SetResourceDirectoryAccountId(v int64) *ListPrivateK8sRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListPrivateK8sRequest) Validate() error {
	return dara.Validate(s)
}
