// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditStorageUsageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *DescribeAuditStorageUsageRequest
	GetDBInstanceId() *string
}

type DescribeAuditStorageUsageRequest struct {
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-example
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
}

func (s DescribeAuditStorageUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditStorageUsageRequest) GoString() string {
	return s.String()
}

func (s *DescribeAuditStorageUsageRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeAuditStorageUsageRequest) SetDBInstanceId(v string) *DescribeAuditStorageUsageRequest {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeAuditStorageUsageRequest) Validate() error {
	return dara.Validate(s)
}
