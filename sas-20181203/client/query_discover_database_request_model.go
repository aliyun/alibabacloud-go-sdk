// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryDiscoverDatabaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCreateMark(v string) *QueryDiscoverDatabaseRequest
	GetCreateMark() *string
	SetResourceDirectoryAccountId(v int64) *QueryDiscoverDatabaseRequest
	GetResourceDirectoryAccountId() *int64
}

type QueryDiscoverDatabaseRequest struct {
	// The identifier of the scan task.
	//
	// >You can call the [StartDiscoverDatabaseTask](~~StartDiscoverDatabaseTask~~) operation to obtain this parameter.
	//
	// If this parameter is not provided, the response returns only RequestId and does not return TaskProgress. To query the task progress, call StartDiscoverDatabaseTask to obtain CreateMark and then pass it in the request.
	//
	// example:
	//
	// 7f7b051f-7d1c-46da-b253-a03f3a27****
	CreateMark *string `json:"CreateMark,omitempty" xml:"CreateMark,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >Invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s QueryDiscoverDatabaseRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryDiscoverDatabaseRequest) GoString() string {
	return s.String()
}

func (s *QueryDiscoverDatabaseRequest) GetCreateMark() *string {
	return s.CreateMark
}

func (s *QueryDiscoverDatabaseRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *QueryDiscoverDatabaseRequest) SetCreateMark(v string) *QueryDiscoverDatabaseRequest {
	s.CreateMark = &v
	return s
}

func (s *QueryDiscoverDatabaseRequest) SetResourceDirectoryAccountId(v int64) *QueryDiscoverDatabaseRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *QueryDiscoverDatabaseRequest) Validate() error {
	return dara.Validate(s)
}
