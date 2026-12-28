// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppNetworkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *GetAppNetworkRequest
	GetClusterId() *string
	SetEndTime(v int64) *GetAppNetworkRequest
	GetEndTime() *int64
	SetResourceDirectoryAccountId(v int64) *GetAppNetworkRequest
	GetResourceDirectoryAccountId() *int64
	SetStartTime(v int64) *GetAppNetworkRequest
	GetStartTime() *int64
}

type GetAppNetworkRequest struct {
	// The ID of the container cluster to query.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain this parameter.
	//
	// This parameter is required. If it is not provided, the API returns HTTP 400 with error code -101.
	//
	// example:
	//
	// cf77xxx
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The timestamp of the end time. Unit: milliseconds.
	//
	// > Both **StartTime*	- and **EndTime*	- are required. **StartTime*	- must be earlier than **EndTime**, and the interval between them cannot exceed 7 days. If either parameter is missing or the requirements are not met, the API returns HTTP 400 with error code -101.
	//
	// example:
	//
	// 1650470399999
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The timestamp of the start time. Unit: milliseconds.
	//
	// > Both **StartTime*	- and **EndTime*	- are required. **StartTime*	- must be earlier than **EndTime**, and the interval between them cannot exceed 7 days. If either parameter is missing or the requirements are not met, the API returns HTTP 400 with error code -101.
	//
	// example:
	//
	// 1649260800000
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s GetAppNetworkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAppNetworkRequest) GoString() string {
	return s.String()
}

func (s *GetAppNetworkRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *GetAppNetworkRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *GetAppNetworkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetAppNetworkRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *GetAppNetworkRequest) SetClusterId(v string) *GetAppNetworkRequest {
	s.ClusterId = &v
	return s
}

func (s *GetAppNetworkRequest) SetEndTime(v int64) *GetAppNetworkRequest {
	s.EndTime = &v
	return s
}

func (s *GetAppNetworkRequest) SetResourceDirectoryAccountId(v int64) *GetAppNetworkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetAppNetworkRequest) SetStartTime(v int64) *GetAppNetworkRequest {
	s.StartTime = &v
	return s
}

func (s *GetAppNetworkRequest) Validate() error {
	return dara.Validate(s)
}
