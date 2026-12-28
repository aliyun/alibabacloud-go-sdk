// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iJoinWebLockProcessWhiteListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProcessPaths(v []*string) *JoinWebLockProcessWhiteListRequest
	GetProcessPaths() []*string
	SetResourceDirectoryAccountId(v int64) *JoinWebLockProcessWhiteListRequest
	GetResourceDirectoryAccountId() *int64
	SetUuids(v string) *JoinWebLockProcessWhiteListRequest
	GetUuids() *string
}

type JoinWebLockProcessWhiteListRequest struct {
	// The list of process paths.
	//
	// This parameter is required. If it is not provided, the service returns HTTP 400, error code -101, and the error message "illegal parameter, param is processPath".
	//
	// Note: The required flag in the schema is set to false, which is inconsistent with the actual behavior. You must provide this parameter when you call the operation.
	ProcessPaths []*string `json:"ProcessPaths,omitempty" xml:"ProcessPaths,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUIDs of the servers to be added to the tamper-proofing process whitelist. Separate multiple UUIDs with commas (,).
	//
	// This parameter is required. If it is not provided, the service returns HTTP 400, error code -101, and the error message "illegal parameter, param is uuids".
	//
	// Note: The required flag in the schema is set to false, which is inconsistent with the actual behavior. You must provide this parameter when you call the operation.
	//
	// example:
	//
	// 0c1714dc-f7a3-4265-8364-7aa3fce8****,1cc45e7d-7698-4b2c-89d8-e8cba407****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s JoinWebLockProcessWhiteListRequest) String() string {
	return dara.Prettify(s)
}

func (s JoinWebLockProcessWhiteListRequest) GoString() string {
	return s.String()
}

func (s *JoinWebLockProcessWhiteListRequest) GetProcessPaths() []*string {
	return s.ProcessPaths
}

func (s *JoinWebLockProcessWhiteListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *JoinWebLockProcessWhiteListRequest) GetUuids() *string {
	return s.Uuids
}

func (s *JoinWebLockProcessWhiteListRequest) SetProcessPaths(v []*string) *JoinWebLockProcessWhiteListRequest {
	s.ProcessPaths = v
	return s
}

func (s *JoinWebLockProcessWhiteListRequest) SetResourceDirectoryAccountId(v int64) *JoinWebLockProcessWhiteListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *JoinWebLockProcessWhiteListRequest) SetUuids(v string) *JoinWebLockProcessWhiteListRequest {
	s.Uuids = &v
	return s
}

func (s *JoinWebLockProcessWhiteListRequest) Validate() error {
	return dara.Validate(s)
}
