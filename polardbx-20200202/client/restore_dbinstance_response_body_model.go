// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRestoreDBInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetConfigVersion(v int64) *RestoreDBInstanceResponseBody
	GetConfigVersion() *int64
	SetDBInstanceName(v string) *RestoreDBInstanceResponseBody
	GetDBInstanceName() *string
	SetOrderId(v string) *RestoreDBInstanceResponseBody
	GetOrderId() *string
	SetRequestId(v string) *RestoreDBInstanceResponseBody
	GetRequestId() *string
	SetStatus(v string) *RestoreDBInstanceResponseBody
	GetStatus() *string
}

type RestoreDBInstanceResponseBody struct {
	// The version number of the serverless configuration. The version number increments after the configuration is changed.
	//
	// example:
	//
	// 1
	ConfigVersion *int64 `json:"ConfigVersion,omitempty" xml:"ConfigVersion,omitempty"`
	// The name of the instance.
	//
	// example:
	//
	// pxc-*********
	DBInstanceName *string `json:"DBInstanceName,omitempty" xml:"DBInstanceName,omitempty"`
	// The order ID.
	//
	// example:
	//
	// 12345
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9B2F3840-XXXX-XXXX-XXXX-2D5C3A31797C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The current status of the serverless operation or configuration.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s RestoreDBInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RestoreDBInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *RestoreDBInstanceResponseBody) GetConfigVersion() *int64 {
	return s.ConfigVersion
}

func (s *RestoreDBInstanceResponseBody) GetDBInstanceName() *string {
	return s.DBInstanceName
}

func (s *RestoreDBInstanceResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *RestoreDBInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RestoreDBInstanceResponseBody) GetStatus() *string {
	return s.Status
}

func (s *RestoreDBInstanceResponseBody) SetConfigVersion(v int64) *RestoreDBInstanceResponseBody {
	s.ConfigVersion = &v
	return s
}

func (s *RestoreDBInstanceResponseBody) SetDBInstanceName(v string) *RestoreDBInstanceResponseBody {
	s.DBInstanceName = &v
	return s
}

func (s *RestoreDBInstanceResponseBody) SetOrderId(v string) *RestoreDBInstanceResponseBody {
	s.OrderId = &v
	return s
}

func (s *RestoreDBInstanceResponseBody) SetRequestId(v string) *RestoreDBInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *RestoreDBInstanceResponseBody) SetStatus(v string) *RestoreDBInstanceResponseBody {
	s.Status = &v
	return s
}

func (s *RestoreDBInstanceResponseBody) Validate() error {
	return dara.Validate(s)
}
