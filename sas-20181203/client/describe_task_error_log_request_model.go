// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeTaskErrorLogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBuildTaskId(v string) *DescribeTaskErrorLogRequest
	GetBuildTaskId() *string
	SetResourceDirectoryAccountId(v int64) *DescribeTaskErrorLogRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeTaskErrorLogRequest struct {
	// The ID of the image fix task.
	//
	// > You can obtain the BuildTaskId by calling the [DescribeImageFixTask](~~DescribeImageFixTask~~) operation to query image vulnerability fix tasks.
	//
	// This parameter is required.
	//
	// example:
	//
	// ivf-6e520160-205d-4801-b8e9-9e7e****
	BuildTaskId *string `json:"BuildTaskId,omitempty" xml:"BuildTaskId,omitempty"`
	// The ID of the member account of the resource directory (Alibaba Cloud account).
	//
	// > Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeTaskErrorLogRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeTaskErrorLogRequest) GoString() string {
	return s.String()
}

func (s *DescribeTaskErrorLogRequest) GetBuildTaskId() *string {
	return s.BuildTaskId
}

func (s *DescribeTaskErrorLogRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeTaskErrorLogRequest) SetBuildTaskId(v string) *DescribeTaskErrorLogRequest {
	s.BuildTaskId = &v
	return s
}

func (s *DescribeTaskErrorLogRequest) SetResourceDirectoryAccountId(v int64) *DescribeTaskErrorLogRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeTaskErrorLogRequest) Validate() error {
	return dara.Validate(s)
}
