// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDBInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetConfigVersion(v int64) *CreateDBInstanceResponseBody
	GetConfigVersion() *int64
	SetDBInstanceName(v string) *CreateDBInstanceResponseBody
	GetDBInstanceName() *string
	SetOrderId(v string) *CreateDBInstanceResponseBody
	GetOrderId() *string
	SetRequestId(v string) *CreateDBInstanceResponseBody
	GetRequestId() *string
	SetStatus(v string) *CreateDBInstanceResponseBody
	GetStatus() *string
}

type CreateDBInstanceResponseBody struct {
	// The Serverless configuration version number. The value increments after the configuration is changed.
	//
	// example:
	//
	// 1
	ConfigVersion *int64 `json:"ConfigVersion,omitempty" xml:"ConfigVersion,omitempty"`
	// The name of the created instance.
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
	// 9B2F3840-5C98-475C-B269-2D5C3A31797C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The current status of the Serverless operation or configuration.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s CreateDBInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDBInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDBInstanceResponseBody) GetConfigVersion() *int64 {
	return s.ConfigVersion
}

func (s *CreateDBInstanceResponseBody) GetDBInstanceName() *string {
	return s.DBInstanceName
}

func (s *CreateDBInstanceResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *CreateDBInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDBInstanceResponseBody) GetStatus() *string {
	return s.Status
}

func (s *CreateDBInstanceResponseBody) SetConfigVersion(v int64) *CreateDBInstanceResponseBody {
	s.ConfigVersion = &v
	return s
}

func (s *CreateDBInstanceResponseBody) SetDBInstanceName(v string) *CreateDBInstanceResponseBody {
	s.DBInstanceName = &v
	return s
}

func (s *CreateDBInstanceResponseBody) SetOrderId(v string) *CreateDBInstanceResponseBody {
	s.OrderId = &v
	return s
}

func (s *CreateDBInstanceResponseBody) SetRequestId(v string) *CreateDBInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDBInstanceResponseBody) SetStatus(v string) *CreateDBInstanceResponseBody {
	s.Status = &v
	return s
}

func (s *CreateDBInstanceResponseBody) Validate() error {
	return dara.Validate(s)
}
