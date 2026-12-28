// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryPreCheckDatabaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceUuid(v string) *QueryPreCheckDatabaseRequest
	GetInstanceUuid() *string
	SetResourceDirectoryAccountId(v int64) *QueryPreCheckDatabaseRequest
	GetResourceDirectoryAccountId() *int64
	SetTaskId(v string) *QueryPreCheckDatabaseRequest
	GetTaskId() *string
	SetUniRegionId(v string) *QueryPreCheckDatabaseRequest
	GetUniRegionId() *string
}

type QueryPreCheckDatabaseRequest struct {
	// The unique identifier of the database backup client on the server.
	//
	// > You can call the [DescribeUniBackupDatabase](~~DescribeUniBackupDatabase~~) operation to obtain this parameter.
	//
	// You must specify at least one of TaskId and InstanceUuid. If neither is specified, the API returns HTTP 400 with the error code -106.
	//
	// example:
	//
	// ebc895506c6911ed800000163e0e****
	InstanceUuid *string `json:"InstanceUuid,omitempty" xml:"InstanceUuid,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The ID of the database precheck task.
	//
	// > You can call the [StartPreCheckDatabase](~~StartPreCheckDatabase~~) operation to obtain this parameter.
	//
	// You must specify at least one of TaskId and InstanceUuid. If neither is specified, the API returns HTTP 400 with the error code -106.
	//
	// Call DescribeUniBackupDatabase to obtain the InstanceUuid, and then pass it to StartPreCheckDatabase. The CreateMark returned by StartPreCheckDatabase is the TaskId required for this operation.
	//
	// example:
	//
	// t-000bc9nqwxsbyvod****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The region ID of the database server.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	UniRegionId *string `json:"UniRegionId,omitempty" xml:"UniRegionId,omitempty"`
}

func (s QueryPreCheckDatabaseRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryPreCheckDatabaseRequest) GoString() string {
	return s.String()
}

func (s *QueryPreCheckDatabaseRequest) GetInstanceUuid() *string {
	return s.InstanceUuid
}

func (s *QueryPreCheckDatabaseRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *QueryPreCheckDatabaseRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *QueryPreCheckDatabaseRequest) GetUniRegionId() *string {
	return s.UniRegionId
}

func (s *QueryPreCheckDatabaseRequest) SetInstanceUuid(v string) *QueryPreCheckDatabaseRequest {
	s.InstanceUuid = &v
	return s
}

func (s *QueryPreCheckDatabaseRequest) SetResourceDirectoryAccountId(v int64) *QueryPreCheckDatabaseRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *QueryPreCheckDatabaseRequest) SetTaskId(v string) *QueryPreCheckDatabaseRequest {
	s.TaskId = &v
	return s
}

func (s *QueryPreCheckDatabaseRequest) SetUniRegionId(v string) *QueryPreCheckDatabaseRequest {
	s.UniRegionId = &v
	return s
}

func (s *QueryPreCheckDatabaseRequest) Validate() error {
	return dara.Validate(s)
}
