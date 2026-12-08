// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBackupJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackupMode(v string) *ListBackupJobsRequest
	GetBackupMode() *string
	SetDBInstanceId(v string) *ListBackupJobsRequest
	GetDBInstanceId() *string
}

type ListBackupJobsRequest struct {
	// The backup mode. Valid values:
	//
	// - Automated: automatic backup
	//
	// - Manual: manual backup
	//
	// If this parameter is not specified, all backup tasks are returned.
	//
	// example:
	//
	// Automated
	BackupMode *string `json:"BackupMode,omitempty" xml:"BackupMode,omitempty"`
	// The ID of the instance.
	//
	// > You can call the [DescribeDBInstances](https://help.aliyun.com/document_detail/86911.html) operation to query the details of all AnalyticDB for PostgreSQL instances in the specified region, including the instance IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// gp-xxxxxxxxx
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
}

func (s ListBackupJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListBackupJobsRequest) GoString() string {
	return s.String()
}

func (s *ListBackupJobsRequest) GetBackupMode() *string {
	return s.BackupMode
}

func (s *ListBackupJobsRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ListBackupJobsRequest) SetBackupMode(v string) *ListBackupJobsRequest {
	s.BackupMode = &v
	return s
}

func (s *ListBackupJobsRequest) SetDBInstanceId(v string) *ListBackupJobsRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ListBackupJobsRequest) Validate() error {
	return dara.Validate(s)
}
