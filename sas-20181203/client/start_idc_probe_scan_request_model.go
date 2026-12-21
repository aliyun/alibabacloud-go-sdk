// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartIdcProbeScanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *StartIdcProbeScanRequest
	GetResourceDirectoryAccountId() *int64
}

type StartIdcProbeScanRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s StartIdcProbeScanRequest) String() string {
	return dara.Prettify(s)
}

func (s StartIdcProbeScanRequest) GoString() string {
	return s.String()
}

func (s *StartIdcProbeScanRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *StartIdcProbeScanRequest) SetResourceDirectoryAccountId(v int64) *StartIdcProbeScanRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *StartIdcProbeScanRequest) Validate() error {
	return dara.Validate(s)
}
